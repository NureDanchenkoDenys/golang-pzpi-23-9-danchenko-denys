package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"

	"github.com/go-sql-driver/mysql"

	"golang_pz3/internal/domain"
)

type StyleRepository struct {
	db *sql.DB
}

func NewStyleRepository(db *sql.DB) *StyleRepository {
	return &StyleRepository{db: db}
}

func (repository *StyleRepository) List(ctx context.Context) ([]domain.Style, error) {
	rows, err := repository.db.QueryContext(ctx, "SELECT id, name, description FROM styles ORDER BY id")
	if err != nil {
		return nil, fmt.Errorf("запит стилів: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			log.Println("Помилка закриття списку стилів:", err)
		}
	}()
	styles := []domain.Style{}
	for rows.Next() {
		var style domain.Style
		var description sql.NullString
		if err := rows.Scan(&style.ID, &style.Name, &description); err != nil {
			return nil, fmt.Errorf("читання стилю: %w", err)
		}
		if description.Valid {
			style.Description = &description.String
		}
		styles = append(styles, style)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("перебір стилів: %w", err)
	}
	return styles, nil
}

func (repository *StyleRepository) GetByID(ctx context.Context, id int) (domain.Style, error) {
	var style domain.Style
	var description sql.NullString
	err := repository.db.QueryRowContext(ctx,
		"SELECT id, name, description FROM styles WHERE id = ?", id).
		Scan(&style.ID, &style.Name, &description)
	if errors.Is(err, sql.ErrNoRows) {
		return style, domain.ErrStyleNotFound
	}
	if err != nil {
		return style, fmt.Errorf("читання стилю за ID: %w", err)
	}
	if description.Valid {
		style.Description = &description.String
	}
	return style, nil
}

func (repository *StyleRepository) Create(ctx context.Context, style domain.Style) error {
	_, err := repository.db.ExecContext(ctx,
		"INSERT INTO styles (name, description) VALUES (?, ?)", style.Name, style.Description)
	if err != nil {
		return styleWriteError(err)
	}
	return nil
}

func (repository *StyleRepository) Update(ctx context.Context, style domain.Style) error {
	result, err := repository.db.ExecContext(ctx,
		"UPDATE styles SET name = ?, description = ? WHERE id = ?",
		style.Name, style.Description, style.ID)
	if err != nil {
		return styleWriteError(err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("кількість змінених стилів: %w", err)
	}
	if count == 0 {
		_, err = repository.GetByID(ctx, style.ID)
		return err
	}
	return nil
}

func (repository *StyleRepository) Delete(ctx context.Context, id int) error {
	result, err := repository.db.ExecContext(ctx, "DELETE FROM styles WHERE id = ?", id)
	if err != nil {
		var mysqlError *mysql.MySQLError
		if errors.As(err, &mysqlError) && mysqlError.Number == 1451 {
			return domain.ErrStyleInUse
		}
		return fmt.Errorf("видалення стилю: %w", err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("кількість видалених стилів: %w", err)
	}
	if count == 0 {
		return domain.ErrStyleNotFound
	}
	return nil
}

func styleWriteError(err error) error {
	var mysqlError *mysql.MySQLError
	if errors.As(err, &mysqlError) && mysqlError.Number == 1062 {
		return domain.ErrStyleNameExists
	}
	return fmt.Errorf("збереження стилю: %w", err)
}
