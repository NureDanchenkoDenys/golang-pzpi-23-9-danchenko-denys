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

type ArchitectRepository struct {
	db *sql.DB
}

func NewArchitectRepository(db *sql.DB) *ArchitectRepository {
	return &ArchitectRepository{db: db}
}

func (repository *ArchitectRepository) List(ctx context.Context) ([]domain.Architect, error) {
	rows, err := repository.db.QueryContext(ctx, "SELECT id, full_name, birth_year, biography FROM architects ORDER BY id")
	if err != nil {
		return nil, fmt.Errorf("запит архітекторів: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			log.Println("Помилка закриття списку архітекторів:", err)
		}
	}()
	architects := []domain.Architect{}
	for rows.Next() {
		var architect domain.Architect
		var biography sql.NullString
		var year sql.NullInt64
		if err := rows.Scan(&architect.ID, &architect.FullName, &year, &biography); err != nil {
			return nil, fmt.Errorf("читання архітектора: %w", err)
		}
		if year.Valid {
			value := int(year.Int64)
			architect.BirthYear = &value
		}
		if biography.Valid {
			architect.Biography = &biography.String
		}
		architects = append(architects, architect)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("перебір архітекторів: %w", err)
	}
	return architects, nil
}

func (repository *ArchitectRepository) GetByID(ctx context.Context, id int) (domain.Architect, error) {
	var architect domain.Architect
	var biography sql.NullString
	var year sql.NullInt64
	err := repository.db.QueryRowContext(ctx,
		"SELECT id, full_name, birth_year, biography FROM architects WHERE id = ?", id).
		Scan(&architect.ID, &architect.FullName, &year, &biography)
	if errors.Is(err, sql.ErrNoRows) {
		return architect, domain.ErrArchitectNotFound
	}
	if err != nil {
		return architect, fmt.Errorf("читання архітектора за ID: %w", err)
	}
	if year.Valid {
		value := int(year.Int64)
		architect.BirthYear = &value
	}
	if biography.Valid {
		architect.Biography = &biography.String
	}
	return architect, nil
}

func (repository *ArchitectRepository) Create(ctx context.Context, architect domain.Architect) error {
	_, err := repository.db.ExecContext(ctx,
		"INSERT INTO architects (full_name, birth_year, biography) VALUES (?, ?, ?)", architect.FullName, architect.BirthYear, architect.Biography)
	if err != nil {
		return fmt.Errorf("збереження архітектора: %w", err)
	}
	return nil
}

func (repository *ArchitectRepository) Update(ctx context.Context, architect domain.Architect) error {
	result, err := repository.db.ExecContext(ctx,
		"UPDATE architects SET full_name = ?, birth_year = ?, biography = ? WHERE id = ?",
		architect.FullName, architect.BirthYear, architect.Biography, architect.ID)
	if err != nil {
		return fmt.Errorf("збереження архітектора: %w", err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("кількість змінених архітекторів: %w", err)
	}
	if count == 0 {
		_, err = repository.GetByID(ctx, architect.ID)
		return err
	}
	return nil
}

func (repository *ArchitectRepository) Delete(ctx context.Context, id int) error {
	result, err := repository.db.ExecContext(ctx, "DELETE FROM architects WHERE id = ?", id)
	if err != nil {
		var mysqlError *mysql.MySQLError
		if errors.As(err, &mysqlError) && mysqlError.Number == 1451 {
			return domain.ErrArchitectInUse
		}
		return fmt.Errorf("видалення архітектора: %w", err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("кількість видалених архітекторів: %w", err)
	}
	if count == 0 {
		return domain.ErrArchitectNotFound
	}
	return nil
}
