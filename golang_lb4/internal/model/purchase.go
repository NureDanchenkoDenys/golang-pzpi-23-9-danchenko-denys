package model

import "time"

type Purchase struct {
	ID, CustomerID uint64
	PaidAt         time.Time
	Total          Money
	Items          []PurchasedBook
}

type PurchasedBook struct {
	ID       uint64
	Title    string
	Quantity int64
}
