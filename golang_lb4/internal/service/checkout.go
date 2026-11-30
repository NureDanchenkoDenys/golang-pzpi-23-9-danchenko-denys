package service

import (
	"context"
	"net/mail"
	"strings"

	"golang_lb4/internal/model"
	"golang_lb4/internal/repository"
)

func (s Shop) Checkout(ctx context.Context, cart map[uint64]int, name, email string) (uint64, error) {
	customer := model.Customer{Name: strings.TrimSpace(name), Email: strings.ToLower(strings.TrimSpace(email))}
	if !validText(customer.Name, 150) {
		return 0, model.Invalid("введіть ім’я довжиною до 150 символів")
	}
	address, err := mail.ParseAddress(customer.Email)
	if err != nil || address.Address != customer.Email || !validText(customer.Email, 254) {
		return 0, model.Invalid("введіть коректну адресу електронної пошти")
	}
	ids, err := cartIDs(cart)
	if err != nil {
		return 0, err
	}
	if len(ids) == 0 {
		return 0, model.Invalid("кошик порожній")
	}
	var id uint64
	err = s.Repo.WithCheckout(ctx, func(tx repository.CheckoutTx) error {
		books, err := tx.LockBooks(ctx, ids)
		if err != nil {
			return err
		}
		basket := priceCart(ids, cart, books)
		if len(books) != len(ids) {
			return model.Invalid("деякі книги вже недоступні. Оновіть кошик")
		}
		if !basket.CanCheckout() {
			return model.Invalid("сума замовлення виходить за допустимі межі")
		}
		id, err = tx.InsertOrder(ctx, customer, basket)
		return err
	})
	if err != nil {
		return 0, err
	}
	return id, nil
}

func (s Shop) Order(ctx context.Context, id uint64) (model.Order, error) {
	return s.Repo.Order(ctx, id)
}
