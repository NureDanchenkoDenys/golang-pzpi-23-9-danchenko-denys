package mysql

import (
	"context"
	"golang_lb4/internal/model"
	"time"
)

func (s *Store) PaidPurchases(ctx context.Context, fromUTC, toUTC time.Time) ([]model.Purchase, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT o.id,o.customer_id,o.paid_at,
		o.total_amount,COALESCE(i.book_id,0),COALESCE(i.book_title,''),COALESCE(i.quantity,0)
		FROM orders o LEFT JOIN order_items i ON i.order_id=o.id
		WHERE o.status='paid' AND o.paid_at>=? AND o.paid_at<?
		ORDER BY o.paid_at,o.id,i.book_id`, fromUTC, toUTC)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []model.Purchase
	for rows.Next() {
		var p model.Purchase
		var b model.PurchasedBook
		if err := rows.Scan(&p.ID, &p.CustomerID, &p.PaidAt, &p.Total, &b.ID, &b.Title, &b.Quantity); err != nil {
			return nil, err
		}
		if len(result) == 0 || result[len(result)-1].ID != p.ID {
			result = append(result, p)
		}
		if b.ID != 0 {
			purchase := &result[len(result)-1]
			purchase.Items = append(purchase.Items, b)
		}
	}
	return result, rows.Err()
}
