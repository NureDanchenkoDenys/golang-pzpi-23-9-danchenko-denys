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

type DistrictRepository struct {
	db *sql.DB
}

func NewDistrictRepository(db *sql.DB) *DistrictRepository {
	return &DistrictRepository{db: db}
}

func (repository *DistrictRepository) List(ctx context.Context) ([]domain.District, error) {
	rows, err := repository.db.QueryContext(ctx, "SELECT id, name, description FROM districts ORDER BY id")
	if err != nil {
		return nil, fmt.Errorf("запит районів: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			log.Println("Помилка закриття списку районів:", err)
		}
	}()
	districts := []domain.District{}
	for rows.Next() {
		var district domain.District
		var description sql.NullString
		if err := rows.Scan(&district.ID, &district.Name, &description); err != nil {
			return nil, fmt.Errorf("читання району: %w", err)
		}
		if description.Valid {
			district.Description = &description.String
		}
		districts = append(districts, district)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("перебір районів: %w", err)
	}
	return districts, nil
}

func (repository *DistrictRepository) GetByID(ctx context.Context, id int) (domain.District, error) {
	var district domain.District
	var description sql.NullString
	err := repository.db.QueryRowContext(ctx,
		"SELECT id, name, description FROM districts WHERE id = ?", id).
		Scan(&district.ID, &district.Name, &description)
	if errors.Is(err, sql.ErrNoRows) {
		return district, domain.ErrDistrictNotFound
	}
	if err != nil {
		return district, fmt.Errorf("читання району за ID: %w", err)
	}
	if description.Valid {
		district.Description = &description.String
	}
	return district, nil
}

func (repository *DistrictRepository) Create(ctx context.Context, district domain.District) error {
	_, err := repository.db.ExecContext(ctx,
		"INSERT INTO districts (name, description) VALUES (?, ?)", district.Name, district.Description)
	if err != nil {
		return districtWriteError(err)
	}
	return nil
}

func (repository *DistrictRepository) Update(ctx context.Context, district domain.District) error {
	result, err := repository.db.ExecContext(ctx,
		"UPDATE districts SET name = ?, description = ? WHERE id = ?",
		district.Name, district.Description, district.ID)
	if err != nil {
		return districtWriteError(err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("кількість змінених районів: %w", err)
	}
	if count == 0 {
		_, err = repository.GetByID(ctx, district.ID)
		return err
	}
	return nil
}

func (repository *DistrictRepository) Delete(ctx context.Context, id int) error {
	result, err := repository.db.ExecContext(ctx, "DELETE FROM districts WHERE id = ?", id)
	if err != nil {
		var mysqlError *mysql.MySQLError
		if errors.As(err, &mysqlError) && mysqlError.Number == 1451 {
			return domain.ErrDistrictInUse
		}
		return fmt.Errorf("видалення району: %w", err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("кількість видалених районів: %w", err)
	}
	if count == 0 {
		return domain.ErrDistrictNotFound
	}
	return nil
}

func districtWriteError(err error) error {
	var mysqlError *mysql.MySQLError
	if errors.As(err, &mysqlError) && mysqlError.Number == 1062 {
		return domain.ErrDistrictNameExists
	}
	return fmt.Errorf("збереження району: %w", err)
}
