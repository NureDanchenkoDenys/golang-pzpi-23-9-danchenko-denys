package service

import (
	"context"
	"strings"
	"unicode/utf8"

	"golang_lb4/internal/model"
	"golang_lb4/internal/repository"
)

type Shop struct {
	Repo repository.Shop
}

func (s Shop) Catalog(ctx context.Context) ([]model.Book, error) {
	return s.Repo.ActiveBooks(ctx)
}

func (s Shop) Book(ctx context.Context, id uint64) (model.Book, error) {
	return s.Repo.ActiveBook(ctx, id)
}

func (s Shop) Categories(ctx context.Context) ([]model.Category, error) {
	return s.Repo.Categories(ctx)
}

func (s Shop) AddBook(ctx context.Context, categoryID uint64, title, author, description, price string) error {
	book := model.Book{CategoryID: categoryID, Title: strings.TrimSpace(title), Author: strings.TrimSpace(author), Description: strings.TrimSpace(description)}
	if book.CategoryID == 0 {
		return model.Invalid("оберіть категорію")
	}
	if !validText(book.Title, 200) || !validText(book.Author, 150) {
		return model.Invalid("введіть назву до 200 символів та автора до 150 символів")
	}
	if !utf8.ValidString(book.Description) || len(book.Description) > 65535 {
		return model.Invalid("опис перевищує допустимий розмір або містить некоректний текст")
	}
	var err error
	book.Price, err = model.ParseMoney(strings.ReplaceAll(strings.TrimSpace(price), ",", "."))
	if err != nil || book.Price <= 0 {
		return model.Invalid("введіть додатну ціну до 99 999 999,99 грн із точністю до копійки")
	}
	return s.Repo.InsertBook(ctx, book)
}

func validText(text string, limit int) bool {
	return text != "" && utf8.ValidString(text) && utf8.RuneCountInString(text) <= limit
}

func (s Shop) DeleteBook(ctx context.Context, id uint64) (bool, error) {
	return s.Repo.DeleteBook(ctx, id)
}
