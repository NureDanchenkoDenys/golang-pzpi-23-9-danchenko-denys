package mysql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math/rand"
	"time"

	"golang_lb4/internal/model"
)

type seedBook struct {
	id    uint64
	title string
	price model.Money
}

func (s *Store) GenerateOrders(ctx context.Context, end time.Time) (int, error) {
	conn, err := s.DB.Conn(ctx)
	if err != nil {
		return 0, err
	}
	defer conn.Close()
	const lockName = "bookstore_lab4.generate_orders"
	var locked int
	if err := conn.QueryRowContext(ctx, "SELECT GET_LOCK(?, 5)", lockName).Scan(&locked); err != nil {
		return 0, err
	}
	if locked != 1 {
		return 0, errors.New("Генератор уже працює в іншому процесі.")
	}
	defer func() {
		release, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		conn.ExecContext(release, "DO RELEASE_LOCK(?)", lockName)
	}()
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	var present bool
	if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM orders WHERE source='generated')").Scan(&present); err != nil {
		return 0, err
	}
	if present {
		return 0, errors.New("У базі вже є демонстраційні замовлення. Другий набір не додано.")
	}
	books, err := seedCatalog(ctx, tx)
	if err != nil {
		return 0, err
	}
	if len(books) < 3 {
		return 0, errors.New("Для демонстрації пар додайте щонайменше три активні книги.")
	}
	start := end.AddDate(0, 0, -27)
	customers := make([]int64, 18)
	for i := range customers {
		res, err := tx.ExecContext(ctx, `INSERT INTO customers(name,email,created_at) VALUES (?,?,?)
			ON DUPLICATE KEY UPDATE id=LAST_INSERT_ID(id)`,
			fmt.Sprintf("Демо-покупець %02d", i+1), fmt.Sprintf("bookstore-lab4-%02d@example.invalid", i+1), start.UTC())
		if err != nil {
			return 0, err
		}
		customers[i], err = res.LastInsertId()
		if err != nil {
			return 0, err
		}
	}
	rng := rand.New(rand.NewSource(41028))
	const count = 120
	for i := 0; i < count; i++ {
		day := rng.Intn(24)
		paid := start.AddDate(0, 0, day+day/6).Add(time.Duration(8*60+rng.Intn(12*60)) * time.Minute).UTC()
		selected := sampleItems(i, books, rng)
		if err := insertGenerated(ctx, tx, customers[i%len(customers)], paid, books, selected); err != nil {
			return 0, err
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return count, nil
}

func seedCatalog(ctx context.Context, tx *sql.Tx) ([]seedBook, error) {
	rows, err := tx.QueryContext(ctx, "SELECT id,title,price FROM books WHERE is_active=TRUE ORDER BY id FOR SHARE")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var books []seedBook
	for rows.Next() {
		var b seedBook
		if err := rows.Scan(&b.id, &b.title, &b.price); err != nil {
			return nil, err
		}
		books = append(books, b)
	}
	return books, rows.Err()
}

type seedItem struct{ index, quantity int }

func sampleItems(i int, books []seedBook, rng *rand.Rand) []seedItem {
	indices := []int{0, 1}
	switch {
	case i%5 == 0:
		indices = []int{rng.Intn(len(books))}
	case i%5 == 1:
		indices = rng.Perm(len(books))[:3]
	case i%5 == 2:
		indices = []int{0, 2 + rng.Intn(len(books)-2)}
	}
	items := make([]seedItem, len(indices))
	for j, idx := range indices {
		items[j] = seedItem{idx, 1 + rng.Intn(3)}
	}
	return items
}

func insertGenerated(ctx context.Context, tx *sql.Tx, customer int64, paid time.Time, books []seedBook, items []seedItem) error {
	var total model.Money
	for _, item := range items {
		total += books[item.index].price * model.Money(item.quantity)
	}
	if total > model.MaxMoney {
		return errors.New("Вартість демонстраційного замовлення перевищує межу DECIMAL(10,2).")
	}
	res, err := tx.ExecContext(ctx, `INSERT INTO orders(customer_id,status,total_amount,source,created_at,paid_at)
		VALUES (?,'paid',?,'generated',?,?)`, customer, total.String(), paid.Add(-10*time.Minute), paid)
	if err != nil {
		return err
	}
	order, err := res.LastInsertId()
	if err != nil {
		return err
	}
	for _, item := range items {
		b := books[item.index]
		_, err := tx.ExecContext(ctx, `INSERT INTO order_items(order_id,book_id,book_title,quantity,unit_price)
			VALUES (?,?,?,?,?)`, order, b.id, b.title, item.quantity, b.price.String())
		if err != nil {
			return err
		}
	}
	return nil
}
