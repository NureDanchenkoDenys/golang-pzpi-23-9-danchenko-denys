package service

import (
	"context"
	"maps"
	"slices"

	"golang_lb4/internal/model"
)

const (
	MaxQuantity  = 99
	MaxCartBooks = 100
)

func cartIDs(cart map[uint64]int) ([]uint64, error) {
	if len(cart) > MaxCartBooks {
		return nil, model.Invalid("у кошику може бути до 100 різних книг")
	}
	for id, qty := range cart {
		if id == 0 || qty < 1 || qty > MaxQuantity {
			return nil, model.Invalid("кількість примірників має бути від 1 до 99")
		}
	}
	return slices.Sorted(maps.Keys(cart)), nil
}

func (s Shop) Cart(ctx context.Context, cart map[uint64]int) (model.Basket, error) {
	ids, err := cartIDs(cart)
	if err != nil || len(ids) == 0 {
		return model.Basket{}, err
	}
	books, err := s.Repo.CartBooks(ctx, ids)
	if err != nil {
		return model.Basket{}, err
	}
	return priceCart(ids, cart, books), nil
}

func priceCart(ids []uint64, cart map[uint64]int, books []model.Book) model.Basket {
	active := make(map[uint64]model.Book, len(books))
	for _, book := range books {
		active[book.ID] = book
	}
	var basket model.Basket
	for _, id := range ids {
		book, ok := active[id]
		item := model.Item{BookID: id, Quantity: cart[id], Title: book.Title, UnitPrice: book.Price, Unavailable: !ok}
		if !ok {
			item.Title = "Недоступна книга"
		}
		item.Subtotal = item.UnitPrice * model.Money(item.Quantity)
		basket.Total += item.Subtotal
		basket.Items = append(basket.Items, item)
	}
	return basket
}
