package handler

import (
	"crypto/rand"
	"fmt"
	"golang_lb4/internal/service"
	"strconv"
)

func (a *App) cart(q request) error {
	b, e := a.shop.Cart(q.r.Context(), q.s.Cart)
	if e != nil {
		return e
	}
	return a.render(q.w, q.s, "cart", "Кошик", 200, page{"Basket": b})
}
func quantity(q request) (int, error) {
	n, err := strconv.Atoi(q.r.PostForm.Get("quantity"))
	if err != nil || n < 1 || n > service.MaxQuantity {
		return 0, bad(fmt.Sprintf("Кількість має бути від 1 до %d.", service.MaxQuantity))
	}
	return n, nil
}
func (a *App) add(q request) error {
	id, e := idOf(q)
	if e != nil {
		return e
	}
	n, e := quantity(q)
	if e != nil {
		return e
	}
	if _, e = a.shop.Book(q.r.Context(), id); e != nil {
		return e
	}
	if q.s.Cart[id]+n > service.MaxQuantity {
		return bad("У кошику може бути до 99 примірників однієї книги.")
	}
	if q.s.Cart[id] == 0 && len(q.s.Cart) >= service.MaxCartBooks {
		return bad("Кошик досяг ліміту різних книг.")
	}
	q.s.Cart[id] += n
	q.s.CheckoutToken = rand.Text()
	q.s.Flash = "Книгу додано до кошика."
	return goTo(q, "/")
}
func (a *App) update(q request) error {
	id, e := idOf(q)
	if e != nil {
		return e
	}
	n, e := quantity(q)
	if e != nil {
		return e
	}
	if q.s.Cart[id] == 0 {
		return missing()
	}
	q.s.Cart[id] = n
	q.s.CheckoutToken = rand.Text()
	return goTo(q, "/cart")
}
func (a *App) remove(q request) error {
	id, e := idOf(q)
	if e != nil {
		return e
	}
	delete(q.s.Cart, id)
	q.s.CheckoutToken = rand.Text()
	return goTo(q, "/cart")
}
func (a *App) checkoutPage(q request) error {
	b, e := a.shop.Cart(q.r.Context(), q.s.Cart)
	if e != nil {
		return e
	}
	if !b.CanCheckout() {
		return goTo(q, "/cart")
	}
	return a.render(q.w, q.s, "checkout", "Оформлення замовлення", 200, page{"Basket": b, "Token": q.s.CheckoutToken})
}
func orderPath(id uint64) string { return fmt.Sprintf("/orders/%d", id) }
func (a *App) checkout(q request) error {
	f := q.r.PostForm
	token := f.Get("token")
	if token != "" && matches(token, q.s.CompletedToken) {
		return goTo(q, orderPath(q.s.LastOrder))
	}
	if !matches(token, q.s.CheckoutToken) {
		return bad("Кошик змінився. Поверніться до оформлення.")
	}
	id, e := a.shop.Checkout(q.r.Context(), q.s.Cart, f.Get("name"), f.Get("email"))
	if e != nil {
		return e
	}
	q.s.Orders[id] = true
	q.s.LastOrder = id
	q.s.CompletedToken = token
	clear(q.s.Cart)
	q.s.CheckoutToken = rand.Text()
	return goTo(q, orderPath(id))
}
