package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"

	"golang_pz3/internal/domain"
)

type AnalyticsRepository struct {
	db *sql.DB
}

func NewAnalyticsRepository(db *sql.DB) *AnalyticsRepository {
	return &AnalyticsRepository{db: db}
}

const totalsQuery = `
    SELECT (SELECT COUNT(*) FROM districts),
           (SELECT COUNT(*) FROM styles),
           (SELECT COUNT(*) FROM architects),
           (SELECT COUNT(*) FROM monuments),
           (SELECT COUNT(*) FROM visits)`

const districtCountsQuery = `
    SELECT d.id, d.name, COUNT(m.id) AS monument_count
    FROM districts AS d LEFT JOIN monuments AS m ON m.district_id = d.id
    GROUP BY d.id, d.name
    ORDER BY monument_count DESC, d.id`

const styleCountsQuery = `
    SELECT s.id, s.name, COUNT(m.id) AS monument_count
    FROM styles AS s LEFT JOIN monuments AS m ON m.style_id = s.id
    GROUP BY s.id, s.name
    ORDER BY monument_count DESC, s.id`

const rankingQuery = `
    SELECT m.id, m.name, COUNT(v.id) AS visit_count
    FROM monuments AS m LEFT JOIN visits AS v ON v.monument_id = m.id
    GROUP BY m.id, m.name
    ORDER BY visit_count DESC, m.id`

func (repository *AnalyticsRepository) Load(ctx context.Context) (domain.Analytics, error) {
	// Усі показники читаються з одного узгодженого стану БД.
	tx, err := repository.db.BeginTx(ctx, &sql.TxOptions{
		Isolation: sql.LevelRepeatableRead,
		ReadOnly:  true,
	})
	if err != nil {
		return domain.Analytics{}, fmt.Errorf("початок читання аналітики: %w", err)
	}
	defer func() {
		if err := tx.Rollback(); err != nil && !errors.Is(err, sql.ErrTxDone) {
			log.Println("Помилка завершення читання аналітики:", err)
		}
	}()

	var report domain.Analytics
	err = tx.QueryRowContext(ctx, totalsQuery).Scan(
		&report.Totals.Districts, &report.Totals.Styles, &report.Totals.Architects,
		&report.Totals.Monuments, &report.Totals.Visits)
	if err != nil {
		return domain.Analytics{}, fmt.Errorf("загальні кількості: %w", err)
	}
	report.ByDistrict, err = analyticsCounts(ctx, tx, districtCountsQuery)
	if err != nil {
		return domain.Analytics{}, fmt.Errorf("аналіз районів: %w", err)
	}
	report.ByStyle, err = analyticsCounts(ctx, tx, styleCountsQuery)
	if err != nil {
		return domain.Analytics{}, fmt.Errorf("аналіз стилів: %w", err)
	}
	report.Ranking, err = analyticsCounts(ctx, tx, rankingQuery)
	if err != nil {
		return domain.Analytics{}, fmt.Errorf("рейтинг відвідувань: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return domain.Analytics{}, fmt.Errorf("завершення читання аналітики: %w", err)
	}
	return report, nil
}

func analyticsCounts(ctx context.Context, tx *sql.Tx, query string) ([]domain.CountItem, error) {
	rows, err := tx.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err := rows.Close(); err != nil {
			log.Println("Помилка закриття аналітики:", err)
		}
	}()
	items := []domain.CountItem{}
	for rows.Next() {
		var item domain.CountItem
		if err := rows.Scan(&item.ID, &item.Name, &item.Count); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}
