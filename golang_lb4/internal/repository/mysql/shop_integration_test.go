package mysql

import (
	"context"
	"crypto/rand"
	"errors"
	"testing"
	"time"

	"golang_lb4/internal/config"
	"golang_lb4/internal/model"
	"golang_lb4/internal/service"

	driver "github.com/go-sql-driver/mysql"
)

func TestMySQLShop(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	t.Cleanup(cancel)
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	store, err := Open(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.DB.Close() })
	shop := service.Shop{Repo: store}
	categories, err := shop.Categories(ctx)
	if err != nil || len(categories) == 0 {
		t.Fatalf("категорії початкового каталогу: %v", err)
	}
	cleanup := func(query string, args ...any) {
		deadline, stop := context.WithTimeout(context.Background(), 5*time.Second)
		defer stop()
		if _, err := store.DB.ExecContext(deadline, query, args...); err != nil {
			t.Errorf("очищення тестового запису: %v", err)
		}
	}
	marker := rand.Text()
	newBook := func(title string) uint64 {
		t.Helper()
		title += " " + marker
		if err := shop.AddBook(ctx, categories[0].ID, title, "Тест", "Окремий тестовий запис", "0.10"); err != nil {
			t.Fatal(err)
		}
		var id uint64
		if err := store.DB.QueryRowContext(ctx, "SELECT id FROM books WHERE title=? AND author='Тест'", title).Scan(&id); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { cleanup("DELETE FROM books WHERE id=? AND title=?", id, title) })
		return id
	}
	unused := newBook("Тест без замовлень")
	purchased := newBook("Тест з історією")
	catalog, err := shop.Catalog(ctx)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, book := range catalog {
		if book.ID == purchased && book.Price == 10 {
			found = true
		}
	}
	if !found {
		t.Fatal("у каталозі відсутня додана книга з ціною 0.10")
	}
	if hidden, err := shop.DeleteBook(ctx, unused); err != nil || hidden {
		t.Fatalf("фізичне видалення: %v, %v", hidden, err)
	}
	var count int
	if err := store.DB.QueryRowContext(ctx, "SELECT COUNT(*) FROM books WHERE id=?", unused).Scan(&count); err != nil || count != 0 {
		t.Fatalf("кількість після видалення: %d, %v", count, err)
	}
	email := "lab4-" + marker + "@example.invalid"
	orderID, err := shop.Checkout(ctx, map[uint64]int{purchased: 3}, "Тестовий покупець", email)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cleanup("DELETE FROM order_items WHERE order_id=?", orderID)
		cleanup("DELETE FROM orders WHERE id=?", orderID)
		cleanup("DELETE FROM customers WHERE email=?", email)
	})
	var itemsTotal model.Money
	if err := store.DB.QueryRowContext(ctx, "SELECT SUM(unit_price * quantity) FROM order_items WHERE order_id=?", orderID).Scan(&itemsTotal); err != nil || itemsTotal != 30 {
		t.Fatalf("сума позицій: %s, %v", itemsTotal, err)
	}
	_, err = store.DB.ExecContext(ctx, "UPDATE orders SET status='paid', paid_at=NULL WHERE id=?", orderID)
	var checkErr *driver.MySQLError
	if !errors.As(err, &checkErr) || checkErr.Number != 3819 {
		t.Fatalf("очікувалося порушення CHECK paid_at, отримано %v", err)
	}
	_, err = store.DB.ExecContext(ctx, "DELETE FROM books WHERE id=?", purchased)
	var foreignKeyErr *driver.MySQLError
	if !errors.As(err, &foreignKeyErr) || foreignKeyErr.Number != 1451 {
		t.Fatalf("очікувалося ON DELETE RESTRICT для позиції замовлення, отримано %v", err)
	}
	if hidden, err := shop.DeleteBook(ctx, purchased); err != nil || !hidden {
		t.Fatalf("приховування: %v, %v", hidden, err)
	}
	if _, err := shop.Book(ctx, purchased); !errors.Is(err, model.ErrNotFound) {
		t.Fatalf("прихована книга доступна: %v", err)
	}
	order, err := shop.Order(ctx, orderID)
	if err != nil || order.Status != "pending" || order.PaidAt != nil || order.Total != itemsTotal || len(order.Items) != 1 || order.Items[0].BookID != purchased || order.Items[0].Quantity != 3 {
		t.Fatalf("історія замовлення: %+v, %v", order, err)
	}
}
