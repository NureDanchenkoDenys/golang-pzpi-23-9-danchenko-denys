package mysql

import (
	"context"
	"database/sql"
	"errors"

	"golang_lb4/internal/model"
	"golang_lb4/internal/repository"
)

type checkoutTx struct{ tx *sql.Tx }

func (s *Store) WithCheckout(ctx context.Context, work func(repository.CheckoutTx) error) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := work(checkoutTx{tx}); err != nil {
		return err
	}
	return tx.Commit()
}

func (c checkoutTx) LockBooks(ctx context.Context, ids []uint64) ([]model.Book, error) {
	return fetchCartBooks(ctx, c.tx, ids, true)
}

func (c checkoutTx) InsertOrder(ctx context.Context, customer model.Customer, basket model.Basket) (uint64, error) {
	result, err := c.tx.ExecContext(ctx, `INSERT INTO customers(name,email) VALUES (?,?)
		ON DUPLICATE KEY UPDATE id=LAST_INSERT_ID(id)`, customer.Name, customer.Email)
	if err != nil {
		return 0, err
	}
	customerID, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}
	result, err = c.tx.ExecContext(ctx, `INSERT INTO orders(customer_id,status,total_amount,source)
		VALUES (?,'pending',?,'checkout')`, customerID, basket.Total.String())
	if err != nil {
		return 0, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}
	for _, i := range basket.Items {
		_, err := c.tx.ExecContext(ctx, `INSERT INTO order_items(order_id,book_id,book_title,quantity,unit_price)
			VALUES (?,?,?,?,?)`, id, i.BookID, i.Title, i.Quantity, i.UnitPrice.String())
		if err != nil {
			return 0, err
		}
	}
	return uint64(id), nil
}

func (s *Store) Order(ctx context.Context, id uint64) (model.Order, error) {
	var order model.Order
	err := s.DB.QueryRowContext(ctx, `SELECT o.id,o.status,o.total_amount,o.created_at,o.paid_at,
		EXISTS(SELECT 1 FROM payments p WHERE p.order_id=o.id)
		FROM orders o WHERE o.id=?`, id).
		Scan(&order.ID, &order.Status, &order.Total, &order.CreatedAt, &order.PaidAt, &order.HasAttempt)
	if errors.Is(err, sql.ErrNoRows) {
		return order, model.ErrNotFound
	}
	if err != nil {
		return order, err
	}
	rows, err := s.DB.QueryContext(ctx, `SELECT book_id,book_title,quantity,unit_price FROM order_items WHERE order_id=? ORDER BY id`, id)
	if err != nil {
		return order, err
	}
	defer rows.Close()
	for rows.Next() {
		var item model.Item
		if err := rows.Scan(&item.BookID, &item.Title, &item.Quantity, &item.UnitPrice); err != nil {
			return order, err
		}
		item.Subtotal = item.UnitPrice * model.Money(item.Quantity)
		order.Items = append(order.Items, item)
	}
	return order, rows.Err()
}
