package service

import (
	"context"
	"errors"
	"slices"
	"testing"

	"golang_lb4/internal/model"
	"golang_lb4/internal/repository"
)

type shopFixture struct {
	repository.Shop
	books     []model.Book
	locked    []uint64
	customer  model.Customer
	basket    model.Basket
	commitErr error
}

func (f *shopFixture) WithCheckout(_ context.Context, work func(repository.CheckoutTx) error) error {
	if err := work(f); err != nil {
		return err
	}
	return f.commitErr
}
func (f *shopFixture) LockBooks(_ context.Context, ids []uint64) ([]model.Book, error) {
	f.locked = slices.Clone(ids)
	return f.books, nil
}
func (f *shopFixture) CartBooks(_ context.Context, _ []uint64) ([]model.Book, error) {
	return f.books, nil
}
func (f *shopFixture) InsertOrder(_ context.Context, customer model.Customer, basket model.Basket) (uint64, error) {
	f.customer = customer
	f.basket = basket
	return 10, nil
}

func TestCheckoutUsesCurrentSnapshot(t *testing.T) {
	f := &shopFixture{books: []model.Book{{ID: 24, Title: "Книга Б", Price: 19999}, {ID: 8, Title: "Книга А", Price: 1}}}
	s := Shop{f}
	cart := map[uint64]int{24: 3, 8: 2}
	id, err := s.Checkout(context.Background(), cart, "  Марія  ", "  Buyer@Example.com  ")
	if err != nil || id != 10 || !slices.Equal(f.locked, []uint64{8, 24}) {
		t.Fatalf("замовлення %d, блокування %v, %v", id, f.locked, err)
	}
	if f.customer.Name != "Марія" || f.customer.Email != "buyer@example.com" {
		t.Fatalf("покупець %+v", f.customer)
	}
	if f.basket.Total != 59999 || len(f.basket.Items) != 2 || f.basket.Items[1].Title != "Книга Б" || f.basket.Items[1].Subtotal != 59997 {
		t.Fatalf("неправильний знімок %+v", f.basket)
	}
	f.commitErr = errors.New("commit failed")
	if id, err := s.Checkout(context.Background(), cart, "Марія", "buyer@example.com"); id != 0 || !errors.Is(err, f.commitErr) {
		t.Fatalf("помилкове підтвердження після commit: %d, %v", id, err)
	}
}

func TestUnavailableAndOutOfBounds(t *testing.T) {
	f := &shopFixture{books: []model.Book{{ID: 3, Price: model.MaxMoney, Title: "Книга"}}}
	s := Shop{f}
	ctx := context.Background()
	cart := map[uint64]int{3: 1, 17: 1}
	basket, err := s.Cart(ctx, cart)
	if err != nil || len(basket.Items) != 2 || !basket.Items[1].Unavailable || basket.CanCheckout() {
		t.Fatalf("недоступна книга: %+v, %v", basket, err)
	}
	for _, badCart := range []map[uint64]int{nil, cart, {3: 2}, {0: 1}, {3: 0}, {3: 100}} {
		if _, err := s.Checkout(ctx, badCart, "Марія", "buyer@example.com"); !errors.Is(err, model.ErrInvalid) {
			t.Errorf("кошик %v, помилка %v", badCart, err)
		}
	}
	for _, email := range []string{"missing-at", "Марія <buyer@example.com>", "a@b,c@d"} {
		if _, err := s.Checkout(ctx, map[uint64]int{3: 1}, "Марія", email); !errors.Is(err, model.ErrInvalid) {
			t.Errorf("email %q, помилка %v", email, err)
		}
	}
	if len(f.basket.Items) != 0 {
		t.Fatal("некоректне замовлення дійшло до збереження")
	}
}
