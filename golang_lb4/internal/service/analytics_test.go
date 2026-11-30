package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"golang_lb4/internal/model"
)

type purchaseReaderFunc func(context.Context, time.Time, time.Time) ([]model.Purchase, error)

func (f purchaseReaderFunc) PaidPurchases(ctx context.Context, a, b time.Time) ([]model.Purchase, error) {
	return f(ctx, a, b)
}

func TestPurchaseReport(t *testing.T) {
	zone, err := time.LoadLocation("Europe/Kyiv")
	if err != nil {
		t.Fatal(err)
	}
	day := time.Date(2025, 3, 31, 0, 5, 0, 0, zone).UTC()
	a := model.PurchasedBook{ID: 11, Title: "А", Quantity: 2}
	b := model.PurchasedBook{ID: 19, Title: "Б", Quantity: 2}
	c := model.PurchasedBook{ID: 34, Title: "В", Quantity: 1}

	purchases := []model.Purchase{
		{ID: 1, CustomerID: 7, PaidAt: day, Total: 200, Items: []model.PurchasedBook{a, b}},
		{ID: 2, CustomerID: 7, PaidAt: day.Add(time.Hour), Total: 101, Items: []model.PurchasedBook{b, c, a}},
		{ID: 3, CustomerID: 8, PaidAt: day.Add(24 * time.Hour), Total: 601, Items: []model.PurchasedBook{c}},
		{ID: 4, CustomerID: 9, PaidAt: day.Add(25 * time.Hour), Total: 201, Items: []model.PurchasedBook{c}},
	}
	reader := purchaseReaderFunc(func(context.Context, time.Time, time.Time) ([]model.Purchase, error) { return purchases, nil })
	r, err := PurchaseReport(context.Background(), reader, "2025-03-29", "2025-04-01", day)
	if err != nil {
		t.Fatal(err)
	}
	if r.Count != 4 || r.Days[2].Buyers != 1 || r.Days[2].Orders != 2 || r.Days[3].Buyers != 2 {
		t.Fatalf("денний ряд: %+v", r.Days)
	}
	if r.MaxCount != 2 || r.MaxDates != "2025-03-31, 2025-04-01" || r.MinCount != 0 || r.MinDates != "2025-03-29, 2025-03-30" {
		t.Fatalf("екстремуми: %s / %s", r.MinDates, r.MaxDates)
	}
	if r.Average != 276 || r.Median != 201 {
		t.Fatalf("чеки: %v / %v", r.Average, r.Median)
	}
	if len(r.Popular) != 2 || r.Popular[0].ID != 11 || r.Popular[1].ID != 19 || r.Popular[0].Copies != 4 {
		t.Fatalf("лідери: %+v", r.Popular)
	}
	if len(r.Frequent) != 1 || r.Frequent[0].Orders != 2 || len(r.Rare) != 2 || r.Rare[0].Orders != 1 {
		t.Fatalf("пари: %+v / %+v", r.Frequent, r.Rare)
	}
	if len(r.Related) != 2 || len(r.Related[0].Partners) != 1 || r.Related[0].Partners[0].ID != 19 || r.Related[1].Partners[0].ID != 11 {
		t.Fatalf("супутні книги: %+v", r.Related)
	}
}

func TestReportDateBoundariesAndEmpty(t *testing.T) {
	for _, tc := range []struct{ day, from, to string }{
		{"2025-03-30", "2025-03-29T22:00:00Z", "2025-03-30T21:00:00Z"},
		{"2025-10-26", "2025-10-25T21:00:00Z", "2025-10-26T22:00:00Z"},
	} {
		t.Run(tc.day, func(t *testing.T) {
			reader := purchaseReaderFunc(func(_ context.Context, from, to time.Time) ([]model.Purchase, error) {
				if from.Format(time.RFC3339) != tc.from || to.Format(time.RFC3339) != tc.to {
					t.Errorf("межі UTC: %s / %s", from, to)
				}
				return nil, nil
			})
			r, err := PurchaseReport(context.Background(), reader, tc.day, tc.day, time.Now())
			if err != nil {
				t.Fatal(err)
			}
			if len(r.Days) != 1 || r.Days[0].Orders != 0 || r.Count != 0 || r.MinDates != tc.day || r.MaxDates != tc.day || len(r.Popular)+len(r.Rare)+len(r.Frequent) != 0 {
				t.Fatalf("порожня вибірка: %+v", r)
			}
		})
	}
	for _, d := range [][2]string{{"2025-11-20", "2025-11-01"}, {"", "2025-10-26"}, {"2025-02-30", "2025-03-02"}, {"2025-01-01", "2026-01-02"}} {
		if _, err := PurchaseReport(context.Background(), nil, d[0], d[1], time.Now()); !errors.Is(err, ErrDateRange) {
			t.Fatalf("прийнято діапазон %v", d)
		}
	}
}

func TestReportOddMedianAndAllPairsTied(t *testing.T) {
	day := time.Date(2024, 5, 1, 12, 0, 0, 0, time.UTC)
	items := []model.PurchasedBook{{ID: 7, Quantity: 1}, {ID: 5, Quantity: 1}, {ID: 15, Quantity: 1}}
	reader := purchaseReaderFunc(func(context.Context, time.Time, time.Time) ([]model.Purchase, error) {
		return []model.Purchase{
			{ID: 1, PaidAt: day, Items: items, Total: 201}, {ID: 2, PaidAt: day, Items: items[:1], Total: 701}, {ID: 3, PaidAt: day, Items: items[:1], Total: 150},
		}, nil
	})
	r, err := PurchaseReport(context.Background(), reader, "", "", day)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Days) != 30 || r.To != "2024-05-01" || r.Median != 201 || len(r.Rare) != 3 || len(r.Frequent) != 3 || len(r.Related[0].Partners) != 2 {
		t.Fatalf("звіт: %+v", r)
	}
}
