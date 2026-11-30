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

type MonumentRepository struct {
	db *sql.DB
}

func NewMonumentRepository(db *sql.DB) *MonumentRepository {
	return &MonumentRepository{db: db}
}

func (repository *MonumentRepository) List(ctx context.Context) ([]domain.MonumentDetails, error) {
	rows, err := repository.db.QueryContext(ctx, `
        SELECT m.id, m.name, m.address, m.built_year, m.description,
               m.district_id, m.style_id, m.architect_id,
               d.name, s.name, a.full_name
        FROM monuments AS m
        JOIN districts AS d ON d.id = m.district_id
        JOIN styles AS s ON s.id = m.style_id
        JOIN architects AS a ON a.id = m.architect_id
        ORDER BY m.id`)
	if err != nil {
		return nil, fmt.Errorf("запит пам'яток: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			log.Println("Помилка закриття результатів:", err)
		}
	}()

	monuments := []domain.MonumentDetails{}
	for rows.Next() {
		var monument domain.MonumentDetails
		var year sql.NullInt64
		var description sql.NullString
		err := rows.Scan(
			&monument.ID, &monument.Name, &monument.Address,
			&year, &description,
			&monument.DistrictID, &monument.StyleID, &monument.ArchitectID,
			&monument.DistrictName, &monument.StyleName, &monument.ArchitectName,
		)
		if err != nil {
			return nil, fmt.Errorf("читання пам'ятки: %w", err)
		}
		if year.Valid {
			value := int(year.Int64)
			monument.BuiltYear = &value
		}
		if description.Valid {
			value := description.String
			monument.Description = &value
		}
		monuments = append(monuments, monument)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("перебір пам'яток: %w", err)
	}
	return monuments, nil
}

func (repository *MonumentRepository) Options(ctx context.Context) (domain.MonumentOptions, error) {
	var options domain.MonumentOptions
	var err error
	options.Districts, err = repository.lookup(ctx, "SELECT id, name FROM districts ORDER BY name")
	if err != nil {
		return options, err
	}
	options.Styles, err = repository.lookup(ctx, "SELECT id, name FROM styles ORDER BY name")
	if err != nil {
		return options, err
	}
	options.Architects, err = repository.lookup(ctx, "SELECT id, full_name FROM architects ORDER BY full_name")
	return options, err
}

func (repository *MonumentRepository) lookup(ctx context.Context, query string) ([]domain.Lookup, error) {
	rows, err := repository.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("запит довідника: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			log.Println("Помилка закриття довідника:", err)
		}
	}()
	items := []domain.Lookup{}
	for rows.Next() {
		var item domain.Lookup
		if err := rows.Scan(&item.ID, &item.Name); err != nil {
			return nil, fmt.Errorf("читання довідника: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("перебір довідника: %w", err)
	}
	return items, nil
}

func (repository *MonumentRepository) Create(ctx context.Context, monument domain.Monument) error {
	_, err := repository.db.ExecContext(ctx, `
        INSERT INTO monuments
            (name, address, built_year, description, district_id, style_id, architect_id)
        VALUES (?, ?, ?, ?, ?, ?, ?)`,
		monument.Name, monument.Address, monument.BuiltYear, monument.Description,
		monument.DistrictID, monument.StyleID, monument.ArchitectID)
	if err != nil {
		return fmt.Errorf("додавання пам'ятки: %w", err)
	}
	return nil
}

func (repository *MonumentRepository) GetByID(ctx context.Context, id int) (domain.Monument, error) {
	var monument domain.Monument
	var year sql.NullInt64
	var description sql.NullString
	err := repository.db.QueryRowContext(ctx, `
        SELECT id, name, address, built_year, description, district_id, style_id, architect_id
        FROM monuments WHERE id = ?`, id).Scan(
		&monument.ID, &monument.Name, &monument.Address, &year, &description,
		&monument.DistrictID, &monument.StyleID, &monument.ArchitectID)
	if errors.Is(err, sql.ErrNoRows) {
		return monument, domain.ErrMonumentNotFound
	}
	if err != nil {
		return monument, fmt.Errorf("читання пам'ятки за ID: %w", err)
	}
	if year.Valid {
		value := int(year.Int64)
		monument.BuiltYear = &value
	}
	if description.Valid {
		monument.Description = &description.String
	}
	return monument, nil
}

func (repository *MonumentRepository) Update(ctx context.Context, monument domain.Monument) error {
	result, err := repository.db.ExecContext(ctx, `
        UPDATE monuments
        SET name = ?, address = ?, built_year = ?, description = ?,
            district_id = ?, style_id = ?, architect_id = ?
        WHERE id = ?`,
		monument.Name, monument.Address, monument.BuiltYear, monument.Description,
		monument.DistrictID, monument.StyleID, monument.ArchitectID, monument.ID)
	if err != nil {
		return fmt.Errorf("редагування пам'ятки: %w", err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("кількість змінених рядків: %w", err)
	}
	if count == 0 {
		_, err = repository.GetByID(ctx, monument.ID)
		return err
	}
	return nil
}

func (repository *MonumentRepository) Delete(ctx context.Context, id int) error {
	result, err := repository.db.ExecContext(ctx, "DELETE FROM monuments WHERE id = ?", id)
	if err != nil {
		var mysqlError *mysql.MySQLError
		if errors.As(err, &mysqlError) && mysqlError.Number == 1451 {
			return domain.ErrMonumentHasVisits
		}
		return fmt.Errorf("видалення пам'ятки: %w", err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("кількість видалених рядків: %w", err)
	}
	if count == 0 {
		return domain.ErrMonumentNotFound
	}
	return nil
}
