package mysql

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"golang_lb4/internal/model"
)

const catalogQuery = `SELECT b.id,b.category_id,b.title,b.author,c.name,b.description,b.price
FROM books b JOIN categories c ON c.id=b.category_id WHERE b.is_active=TRUE`

type scanner interface{ Scan(...any) error }

func scanBook(row scanner) (model.Book, error) {
	var b model.Book
	err := row.Scan(&b.ID, &b.CategoryID, &b.Title, &b.Author, &b.Category, &b.Description, &b.Price)
	return b, err
}

func (s *Store) ActiveBooks(ctx context.Context) ([]model.Book, error) {
	rows, err := s.DB.QueryContext(ctx, catalogQuery+" ORDER BY b.id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var books []model.Book
	for rows.Next() {
		b, err := scanBook(rows)
		if err != nil {
			return nil, err
		}
		books = append(books, b)
	}
	return books, rows.Err()
}

func (s *Store) ActiveBook(ctx context.Context, id uint64) (model.Book, error) {
	b, err := scanBook(s.DB.QueryRowContext(ctx, catalogQuery+" AND b.id=?", id))
	if errors.Is(err, sql.ErrNoRows) {
		return b, model.ErrNotFound
	}
	return b, err
}

func (s *Store) Categories(ctx context.Context) ([]model.Category, error) {
	rows, err := s.DB.QueryContext(ctx, "SELECT id,name FROM categories ORDER BY name,id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var categories []model.Category
	for rows.Next() {
		var c model.Category
		if err := rows.Scan(&c.ID, &c.Name); err != nil {
			return nil, err
		}
		categories = append(categories, c)
	}
	return categories, rows.Err()
}

func (s *Store) InsertBook(ctx context.Context, b model.Book) error {
	result, err := s.DB.ExecContext(ctx, `INSERT INTO books(category_id,title,author,description,price)
		SELECT id,?,?,?,? FROM categories WHERE id=?`, b.Title, b.Author, b.Description, b.Price.String(), b.CategoryID)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err == nil && n == 0 {
		return model.Invalid("обрана категорія відсутня")
	}
	return err
}

func (s *Store) DeleteBook(ctx context.Context, id uint64) (bool, error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	var lockedID uint64
	err = tx.QueryRowContext(ctx, "SELECT id FROM books WHERE id=? AND is_active=TRUE FOR UPDATE", id).Scan(&lockedID)
	if errors.Is(err, sql.ErrNoRows) {
		return false, model.ErrNotFound
	}
	if err != nil {
		return false, err
	}
	var hasHistory bool
	if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM order_items WHERE book_id=?)", id).Scan(&hasHistory); err != nil {
		return false, err
	}
	query := "DELETE FROM books WHERE id=?"
	if hasHistory {
		query = "UPDATE books SET is_active=FALSE WHERE id=?"
	}
	if _, err := tx.ExecContext(ctx, query, id); err != nil {
		return false, err
	}
	return hasHistory, tx.Commit()
}

type bookQuerier interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

func (s *Store) CartBooks(ctx context.Context, ids []uint64) ([]model.Book, error) {
	return fetchCartBooks(ctx, s.DB, ids, false)
}

func fetchCartBooks(ctx context.Context, q bookQuerier, ids []uint64, lock bool) ([]model.Book, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",")
	query := "SELECT id,title,price FROM books WHERE is_active=TRUE AND id IN (" + placeholders + ") ORDER BY id"
	if lock {
		query += " FOR SHARE"
	}
	rows, err := q.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var books []model.Book
	for rows.Next() {
		var b model.Book
		if err := rows.Scan(&b.ID, &b.Title, &b.Price); err != nil {
			return nil, err
		}
		books = append(books, b)
	}
	return books, rows.Err()
}
