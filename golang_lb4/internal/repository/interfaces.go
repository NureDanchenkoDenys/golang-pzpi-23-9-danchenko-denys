package repository

import (
	"context"

	"golang_lb4/internal/model"
)

type CheckoutTx interface {
	LockBooks(context.Context, []uint64) ([]model.Book, error)
	InsertOrder(context.Context, model.Customer, model.Basket) (uint64, error)
}

type Shop interface {
	ActiveBooks(context.Context) ([]model.Book, error)
	ActiveBook(context.Context, uint64) (model.Book, error)
	Categories(context.Context) ([]model.Category, error)
	InsertBook(context.Context, model.Book) error
	DeleteBook(context.Context, uint64) (bool, error)
	CartBooks(context.Context, []uint64) ([]model.Book, error)
	WithCheckout(context.Context, func(CheckoutTx) error) error
	Order(context.Context, uint64) (model.Order, error)
}
