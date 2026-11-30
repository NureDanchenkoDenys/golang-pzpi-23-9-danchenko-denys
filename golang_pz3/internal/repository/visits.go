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

type VisitRepository struct {
	db *sql.DB
}

func NewVisitRepository(db *sql.DB) *VisitRepository {
	return &VisitRepository{db: db}
}

func (repository *VisitRepository) List(ctx context.Context) ([]domain.VisitDetails, error) {
	rows, err := repository.db.QueryContext(ctx, `
        SELECT v.id, v.monument_id, v.visit_date, v.notes, m.name
        FROM visits AS v JOIN monuments AS m ON m.id = v.monument_id
        ORDER BY v.visit_date DESC, v.id DESC`)
	if err != nil {
		return nil, fmt.Errorf("запит відвідувань: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			log.Println("Помилка закриття списку відвідувань:", err)
		}
	}()
	visits := []domain.VisitDetails{}
	for rows.Next() {
		var visit domain.VisitDetails
		var notes sql.NullString
		if err := rows.Scan(&visit.ID, &visit.MonumentID, &visit.VisitDate, &notes, &visit.MonumentName); err != nil {
			return nil, fmt.Errorf("читання відвідування: %w", err)
		}
		if notes.Valid {
			visit.Notes = &notes.String
		}
		visits = append(visits, visit)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("перебір відвідувань: %w", err)
	}
	return visits, nil
}

func (repository *VisitRepository) GetByID(ctx context.Context, id int) (domain.Visit, error) {
	var visit domain.Visit
	var notes sql.NullString
	err := repository.db.QueryRowContext(ctx,
		"SELECT id, monument_id, visit_date, notes FROM visits WHERE id = ?", id).
		Scan(&visit.ID, &visit.MonumentID, &visit.VisitDate, &notes)
	if errors.Is(err, sql.ErrNoRows) {
		return visit, domain.ErrVisitNotFound
	}
	if err != nil {
		return visit, fmt.Errorf("читання відвідування за ID: %w", err)
	}
	if notes.Valid {
		visit.Notes = &notes.String
	}
	return visit, nil
}

func (repository *VisitRepository) Monuments(ctx context.Context) ([]domain.Lookup, error) {
	rows, err := repository.db.QueryContext(ctx, "SELECT id, name FROM monuments ORDER BY name")
	if err != nil {
		return nil, fmt.Errorf("запит пам'яток для форми: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			log.Println("Помилка закриття списку пам'яток:", err)
		}
	}()
	monuments := []domain.Lookup{}
	for rows.Next() {
		var item domain.Lookup
		if err := rows.Scan(&item.ID, &item.Name); err != nil {
			return nil, fmt.Errorf("читання пам'ятки для форми: %w", err)
		}
		monuments = append(monuments, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("перебір пам'яток для форми: %w", err)
	}
	return monuments, nil
}

func (repository *VisitRepository) Create(ctx context.Context, visit domain.Visit) error {
	_, err := repository.db.ExecContext(ctx,
		"INSERT INTO visits (monument_id, visit_date, notes) VALUES (?, ?, ?)",
		visit.MonumentID, visit.VisitDate.Format("2006-01-02"), visit.Notes)
	if err != nil {
		return visitWriteError(err)
	}
	return nil
}

func (repository *VisitRepository) Update(ctx context.Context, visit domain.Visit) error {
	result, err := repository.db.ExecContext(ctx,
		"UPDATE visits SET monument_id = ?, visit_date = ?, notes = ? WHERE id = ?",
		visit.MonumentID, visit.VisitDate.Format("2006-01-02"), visit.Notes, visit.ID)
	if err != nil {
		return visitWriteError(err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("кількість змінених відвідувань: %w", err)
	}
	if count == 0 {
		_, err = repository.GetByID(ctx, visit.ID)
		return err
	}
	return nil
}

func (repository *VisitRepository) Delete(ctx context.Context, id int) error {
	result, err := repository.db.ExecContext(ctx, "DELETE FROM visits WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("видалення відвідування: %w", err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("кількість видалених відвідувань: %w", err)
	}
	if count == 0 {
		return domain.ErrVisitNotFound
	}
	return nil
}

func visitWriteError(err error) error {
	var mysqlError *mysql.MySQLError
	if errors.As(err, &mysqlError) && mysqlError.Number == 1452 {
		return domain.ErrVisitMonument
	}
	return fmt.Errorf("збереження відвідування: %w", err)
}
