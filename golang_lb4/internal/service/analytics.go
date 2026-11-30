package service

import (
	"context"
	"errors"
	"sort"
	"strings"
	"time"
	_ "time/tzdata"

	"golang_lb4/internal/model"
)

var ErrDateRange = errors.New("Оберіть обидві дати й діапазон від 1 до 366 календарних днів.")

type PurchaseReader interface {
	PaidPurchases(context.Context, time.Time, time.Time) ([]model.Purchase, error)
}

type DaySales struct {
	Date           string
	Buyers, Orders int
}

type BookSales struct {
	ID     uint64
	Title  string
	Copies int64
}

type PairSales struct {
	First, Second BookSales
	Orders        int
}

type RelatedSales struct {
	Book     BookSales
	Partners []BookSales
	Orders   int
}

type Report struct {
	From, To                  string
	Days                      []DaySales
	MinDates, MaxDates        string
	MinCount, MaxCount, Count int
	Average, Median           model.Money
	Popular                   []BookSales
	Related                   []RelatedSales
	Frequent, Rare            []PairSales
}

func PurchaseReport(ctx context.Context, reader PurchaseReader, from, to string, now time.Time) (*Report, error) {
	zone, err := time.LoadLocation("Europe/Kyiv")
	if err != nil {
		return nil, err
	}
	if from == "" && to == "" {
		today := now.In(zone)
		to = today.Format(time.DateOnly)
		from = today.AddDate(0, 0, -29).Format(time.DateOnly)
	}
	start, err := time.ParseInLocation(time.DateOnly, from, zone)
	if err != nil {
		return nil, ErrDateRange
	}
	last, err := time.ParseInLocation(time.DateOnly, to, zone)
	if err != nil || last.Before(start) || last.After(start.AddDate(0, 0, 365)) || start.Year() < 1000 || last.Year() > 9998 {
		return nil, ErrDateRange
	}

	stop := last.AddDate(0, 0, 1)
	purchases, err := reader.PaidPurchases(ctx, start.UTC(), stop.UTC())
	if err != nil {
		return nil, err
	}
	report := &Report{From: from, To: to}
	dayIndex := make(map[string]int)
	for d := start; d.Before(stop); d = d.AddDate(0, 0, 1) {
		date := d.Format(time.DateOnly)
		dayIndex[date] = len(report.Days)
		report.Days = append(report.Days, DaySales{Date: date})
	}
	buyers := make([]map[uint64]bool, len(report.Days))
	totals := make([]model.Money, 0, len(purchases))
	books := make(map[uint64]BookSales)
	pairs := make(map[[2]uint64]int)
	var sum model.Money
	for _, p := range purchases {
		i, ok := dayIndex[p.PaidAt.In(zone).Format(time.DateOnly)]
		if !ok {
			continue
		}
		if buyers[i] == nil {
			buyers[i] = make(map[uint64]bool)
		}
		buyers[i][p.CustomerID] = true
		report.Days[i].Orders++
		report.Days[i].Buyers = len(buyers[i])
		sum += p.Total
		totals = append(totals, p.Total)
		for j, b := range p.Items {
			sales := books[b.ID]
			sales.ID, sales.Title = b.ID, b.Title
			sales.Copies += b.Quantity
			books[b.ID] = sales

			for _, other := range p.Items[:j] {
				key := [2]uint64{min(b.ID, other.ID), max(b.ID, other.ID)}
				pairs[key]++
			}
		}
	}
	report.Count = len(totals)
	if report.Count > 0 {
		n := model.Money(report.Count)
		report.Average = (sum + n/2) / n
		sort.Slice(totals, func(i, j int) bool { return totals[i] < totals[j] })
		report.Median = (totals[(len(totals)-1)/2] + totals[len(totals)/2] + 1) / 2
	}
	report.dayExtremes()
	report.bookMetrics(books, pairs)
	return report, nil
}

func (r *Report) dayExtremes() {
	r.MinCount = r.Days[0].Orders
	for _, d := range r.Days {
		r.MinCount = min(r.MinCount, d.Orders)
		r.MaxCount = max(r.MaxCount, d.Orders)
	}
	var minima, maxima []string
	for _, d := range r.Days {
		if d.Orders == r.MinCount {
			minima = append(minima, d.Date)
		}
		if d.Orders == r.MaxCount {
			maxima = append(maxima, d.Date)
		}
	}
	r.MinDates = strings.Join(minima, ", ")
	r.MaxDates = strings.Join(maxima, ", ")
}

func (r *Report) bookMetrics(books map[uint64]BookSales, counts map[[2]uint64]int) {
	var top int64
	for _, b := range books {
		top = max(top, b.Copies)
	}
	for _, b := range books {
		if b.Copies == top {
			r.Popular = append(r.Popular, b)
		}
	}
	sort.Slice(r.Popular, func(i, j int) bool { return r.Popular[i].ID < r.Popular[j].ID })

	pairs := make([]PairSales, 0, len(counts))
	for k, count := range counts {
		pairs = append(pairs, PairSales{books[k[0]], books[k[1]], count})
	}
	sort.Slice(pairs, func(i, j int) bool {
		a, b := pairs[i], pairs[j]
		if a.Orders != b.Orders {
			return a.Orders > b.Orders
		}
		if a.First.ID != b.First.ID {
			return a.First.ID < b.First.ID
		}
		return a.Second.ID < b.Second.ID
	})
	for _, p := range pairs {
		if p.Orders == pairs[0].Orders {
			r.Frequent = append(r.Frequent, p)
		}
		if p.Orders == pairs[len(pairs)-1].Orders {
			r.Rare = append(r.Rare, p)
		}
	}
	for _, b := range r.Popular {
		group := RelatedSales{Book: b}
		for _, p := range pairs {
			if p.Orders < group.Orders {
				break
			}
			var partner BookSales
			switch b.ID {
			case p.First.ID:
				partner = p.Second
			case p.Second.ID:
				partner = p.First
			default:
				continue
			}
			group.Orders = p.Orders
			group.Partners = append(group.Partners, partner)
		}
		r.Related = append(r.Related, group)
	}
}
