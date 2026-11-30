package mysql

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"golang_lb4/internal/model"

	driver "github.com/go-sql-driver/mysql"
)

func paymentRowError(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return model.ErrPaymentMissing
	}
	return err
}

func (s *Store) OpenAttempt(ctx context.Context, order uint64, newRef string) (model.PaymentAttempt, error) {
	tx, err := s.DB.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return model.PaymentAttempt{}, err
	}
	defer tx.Rollback()
	var status string
	var a model.PaymentAttempt
	err = tx.QueryRowContext(ctx, `SELECT total_amount,status FROM orders
		WHERE id=? AND source='checkout' FOR UPDATE`, order).Scan(&a.Amount, &status)
	if err != nil {
		return model.PaymentAttempt{}, paymentRowError(err)
	}
	if status == "paid" {
		return model.PaymentAttempt{}, model.ErrPaymentPaid
	}
	if status == "pending" {
		err = tx.QueryRowContext(ctx, `SELECT provider_order_id FROM payments WHERE order_id=? ORDER BY id DESC LIMIT 1`, order).Scan(&a.Reference)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return model.PaymentAttempt{}, err
		}
	}
	if a.Reference == "" {
		a.Reference = newRef
		_, err = tx.ExecContext(ctx, `INSERT INTO payments(order_id,provider_order_id,amount,currency) VALUES(?,?,?,'UAH')`, order, a.Reference, a.Amount.String())
		if err != nil {
			return model.PaymentAttempt{}, err
		}
		if status == "failed" {
			if _, err = tx.ExecContext(ctx, `UPDATE orders SET status='pending' WHERE id=?`, order); err != nil {
				return model.PaymentAttempt{}, err
			}
		}
	}
	return a, tx.Commit()
}

func (s *Store) LatestReference(ctx context.Context, order uint64) (string, error) {
	var ref string
	err := s.DB.QueryRowContext(ctx, `SELECT provider_order_id FROM payments WHERE order_id=? ORDER BY id DESC LIMIT 1`, order).Scan(&ref)
	return ref, paymentRowError(err)
}

func (s *Store) ApplyNotice(ctx context.Context, n model.PaymentNotice, decide model.PaymentDecision) error {
	tx, err := s.DB.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var order uint64
	err = tx.QueryRowContext(ctx, `SELECT order_id FROM payments WHERE provider_order_id=?`, n.Reference).Scan(&order)
	if err != nil {
		return paymentRowError(err)
	}
	var state model.PaymentState
	err = tx.QueryRowContext(ctx, `SELECT status,total_amount FROM orders WHERE id=? AND source='checkout' FOR UPDATE`, order).Scan(&state.OrderStatus, &state.OrderTotal)
	if err != nil {
		return paymentRowError(err)
	}
	var attempt, latest uint64
	err = tx.QueryRowContext(ctx, `SELECT id,COALESCE(provider_status,''),COALESCE(provider_payment_id,''),currency,amount
		FROM payments WHERE provider_order_id=? AND order_id=? FOR UPDATE`, n.Reference, order).
		Scan(&attempt, &state.AttemptStatus, &state.PaymentID, &state.Currency, &state.AttemptAmount)
	if err != nil {
		return paymentRowError(err)
	}
	err = tx.QueryRowContext(ctx, `SELECT MAX(id) FROM payments WHERE order_id=?`, order).Scan(&latest)
	if err != nil {
		return err
	}
	state.Latest = attempt == latest
	change, err := decide(state, n)
	if err != nil {
		return err
	}
	if change.AttemptStatus != state.AttemptStatus || change.PaymentID != state.PaymentID {
		_, err = tx.ExecContext(ctx, `UPDATE payments SET provider_status=?,provider_payment_id=NULLIF(?,'') WHERE id=?`, change.AttemptStatus, change.PaymentID, attempt)
		if err != nil {
			var me *driver.MySQLError
			if errors.As(err, &me) && me.Number == 1062 {
				return model.ErrPaymentInvalid
			}
			return err
		}
	}
	if change.OrderStatus != state.OrderStatus {
		var paidAt any
		if change.OrderStatus == "paid" {
			at := n.CompletedAt
			if at.IsZero() {
				at = time.Now().UTC()
			}
			paidAt = at.UTC().Truncate(time.Second)
		}
		if _, err = tx.ExecContext(ctx, `UPDATE orders SET status=?,paid_at=? WHERE id=?`, change.OrderStatus, paidAt, order); err != nil {
			return err
		}
	}
	return tx.Commit()
}
