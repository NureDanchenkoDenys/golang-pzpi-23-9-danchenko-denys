package handler

import (
	"golang_lb4/internal/model"
	"strconv"
)

func (a *App) catalog(q request) error {
	books, e := a.shop.Catalog(q.r.Context())
	if e != nil {
		return e
	}
	return a.render(q.w, q.s, "catalog", "Каталог книг", 200, page{"Books": books})
}
func (a *App) loginPage(q request) error {
	return a.render(q.w, q.s, "login", "Вхід адміністратора", 200, nil)
}
func (a *App) login(q request) error {
	if a.cfg.AdminUser == "" || a.cfg.AdminPassword == "" {
		return issue{503, "Вхід адміністратора ще не налаштовано."}
	}
	userOK := matches(a.cfg.AdminUser, q.r.PostForm.Get("user"))
	passOK := matches(a.cfg.AdminPassword, q.r.PostForm.Get("password"))
	if !userOK || !passOK {
		return issue{403, "Перевірте ім’я користувача та пароль."}
	}
	a.sessions.Rotate(q.w, q.s)
	q.s.Admin = true
	return goTo(q, "/")
}
func (a *App) logout(q request) error {
	a.sessions.Rotate(q.w, q.s)
	q.s.Admin = false
	return goTo(q, "/")
}
func (a *App) bookForm(q request) error {
	cats, e := a.shop.Categories(q.r.Context())
	if e != nil {
		return e
	}
	return a.render(q.w, q.s, "book_form", "Додати книгу", 200, page{"Categories": cats})
}
func (a *App) createBook(q request) error {
	f := q.r.PostForm
	id, e := strconv.ParseUint(f.Get("category"), 10, 64)
	if e != nil {
		return bad("Оберіть категорію.")
	}
	if e = a.shop.AddBook(q.r.Context(), id, f.Get("title"), f.Get("author"), f.Get("description"), f.Get("price")); e != nil {
		return e
	}
	q.s.Flash = "Книгу додано до каталогу."
	return goTo(q, "/")
}
func (a *App) deleteForm(q request) error {
	id, e := idOf(q)
	if e != nil {
		return e
	}
	var b model.Book
	b, e = a.shop.Book(q.r.Context(), id)
	if e != nil {
		return e
	}
	return a.render(q.w, q.s, "book_delete", "Вилучити книгу", 200, page{"Book": b})
}
func (a *App) deleteBook(q request) error {
	id, e := idOf(q)
	if e != nil {
		return e
	}
	hidden, e := a.shop.DeleteBook(q.r.Context(), id)
	if e != nil {
		return e
	}
	q.s.Flash = "Книгу видалено."
	if hidden {
		q.s.Flash = "Книгу приховано з каталогу. Її позиції в замовленнях збережено."
	}
	return goTo(q, "/")
}
