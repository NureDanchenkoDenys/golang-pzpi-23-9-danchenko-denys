package model

import (
	"errors"
	"fmt"
	"time"
)

var (
	ErrInvalid  = errors.New("некоректні дані")
	ErrNotFound = errors.New("запис не знайдено")
)

func Invalid(message string) error {
	return fmt.Errorf("%w: %s", ErrInvalid, message)
}

type Category struct {
	ID   uint64
	Name string
}

type Book struct {
	ID, CategoryID                       uint64
	Title, Author, Category, Description string
	Price                                Money
}

type Customer struct {
	Name, Email string
}

type Item struct {
	BookID              uint64
	Title               string
	Quantity            int
	UnitPrice, Subtotal Money
	Unavailable         bool
}

type Basket struct {
	Items []Item
	Total Money
}

func (b Basket) CanCheckout() bool {
	if b.Total <= 0 || b.Total > MaxMoney {
		return false
	}
	for _, item := range b.Items {
		if item.Unavailable {
			return false
		}
	}
	return len(b.Items) > 0
}

type Order struct {
	ID         uint64
	Status     string
	Total      Money
	Items      []Item
	CreatedAt  time.Time
	PaidAt     *time.Time
	HasAttempt bool
}
