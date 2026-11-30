package handler_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	bookstore "golang_lb4"
	"golang_lb4/internal/config"
	"golang_lb4/internal/handler"
	"golang_lb4/internal/liqpay"
	"golang_lb4/internal/model"
	"golang_lb4/internal/repository"
	"golang_lb4/internal/service"
)

type testShop struct {
	repository.Shop
	book   model.Book
	order  model.Order
	writes int
}

func (s *testShop) ActiveBooks(context.Context) ([]model.Book, error) {
	return []model.Book{s.book}, nil
}
func (s *testShop) ActiveBook(context.Context, uint64) (model.Book, error) { return s.book, nil }
func (s *testShop) CartBooks(context.Context, []uint64) ([]model.Book, error) {
	return []model.Book{s.book}, nil
}
func (s *testShop) LockBooks(ctx context.Context, ids []uint64) ([]model.Book, error) {
	return s.CartBooks(ctx, ids)
}
func (s *testShop) WithCheckout(ctx context.Context, work func(repository.CheckoutTx) error) error {
	return work(s)
}
func (s *testShop) InsertOrder(_ context.Context, _ model.Customer, b model.Basket) (uint64, error) {
	s.writes++
	s.order = model.Order{ID: 82, Status: "pending", Items: b.Items, Total: b.Total}
	return s.order.ID, nil
}
func (s *testShop) Order(context.Context, uint64) (model.Order, error) { return s.order, nil }
func field(t *testing.T, html, name string) string {
	t.Helper()
	m := regexp.MustCompile(`name="` + name + `" value="([^"]+)"`).FindStringSubmatch(html)
	if len(m) != 2 {
		t.Fatalf("missing %s form field", name)
	}
	return m[1]
}
func TestCheckoutAndAdminHTTP(t *testing.T) {
	c := config.Config{BaseURL: "https://example.test", Secure: true, AdminUser: "operator", AdminPassword: "test-only"}
	shop := &testShop{book: model.Book{ID: 34, Title: "Місто <ніч>", Price: 1999}}
	pay := service.NewPayments(nil, liqpay.NewClient("", "", c.BaseURL))
	report := func(context.Context, string, string, time.Time) (*service.Report, error) {
		return &service.Report{}, nil
	}
	h, err := handler.New(t.Context(), c, service.Shop{Repo: shop}, pay, report, bookstore.Assets)
	if err != nil {
		t.Fatal(err)
	}
	send := func(method, path string, cookie *http.Cookie, f url.Values, origin string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, c.BaseURL+path, strings.NewReader(f.Encode()))
		if cookie != nil {
			r.AddCookie(cookie)
		}
		if method == "POST" {
			r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			r.Header.Set("Origin", origin)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	check := func(w *httptest.ResponseRecorder, status int) {
		t.Helper()
		if w.Code != status {
			t.Fatalf("status=%d, want %d: %s", w.Code, status, w.Body.String())
		}
	}
	first := send("GET", "/", nil, nil, "")
	check(first, 200)
	if !strings.Contains(first.Body.String(), "Місто &lt;ніч&gt;") {
		t.Fatal("book not escaped")
	}
	cookie := first.Result().Cookies()[0]
	if !cookie.Secure || !cookie.HttpOnly || cookie.SameSite != http.SameSiteLaxMode {
		t.Fatal("session cookie attributes")
	}
	csrf := field(t, first.Body.String(), "csrf")
	item := url.Values{"quantity": {"2"}, "csrf": {csrf}}
	check(send("POST", "/cart/34/add", cookie, item, "https://foreign.test"), 403)
	check(send("POST", "/cart/34/add", cookie, url.Values{"quantity": {"2"}}, c.BaseURL), 403)
	check(send("GET", "/cart/34/add", cookie, nil, ""), 405)
	check(send("POST", "/cart/34/add", cookie, item, c.BaseURL), 303)
	view := send("GET", "/cart", cookie, nil, "")
	check(view, 200)
	if !strings.Contains(view.Body.String(), "39.98") {
		t.Fatal("wrong cart total")
	}
	checkout := send("GET", "/checkout", cookie, nil, "")
	check(checkout, 200)
	f := url.Values{"csrf": {csrf}, "token": {field(t, checkout.Body.String(), "token")}, "name": {"Ірина"}, "email": {"reader@example.test"}}
	var wg sync.WaitGroup
	results := make(chan *httptest.ResponseRecorder, 2)
	for range 2 {
		wg.Add(1)
		go func() { defer wg.Done(); results <- send("POST", "/checkout", cookie, f, c.BaseURL) }()
	}
	wg.Wait()
	close(results)
	for w := range results {
		check(w, 303)
		if w.Header().Get("Location") != "/orders/82" {
			t.Fatal("replay lost order")
		}
	}
	if shop.writes != 1 || shop.order.Total != 3998 {
		t.Fatal("duplicate or wrong order")
	}
	order := send("GET", "/orders/82", cookie, nil, "")
	check(order, 200)
	if !strings.Contains(order.Body.String(), "Тестову оплату LiqPay ще не налаштовано") {
		t.Fatal("missing payment message")
	}
	check(send("GET", "/orders/82", nil, nil, ""), 404)
	check(send("GET", "/analytics", cookie, nil, ""), 303)
	login := send("POST", "/admin/login", cookie, url.Values{"csrf": {csrf}, "user": {"operator"}, "password": {"test-only"}}, c.BaseURL)
	check(login, 303)
	rotated := login.Result().Cookies()[0]
	if cookie.Value == rotated.Value {
		t.Fatal("login reused session ID")
	}
	check(send("GET", "/analytics", cookie, nil, ""), 303)
	check(send("GET", "/analytics", rotated, nil, ""), 200)
	check(send("GET", "/orders/82", rotated, nil, ""), 200)
	check(send("GET", "/static/css/style.css", rotated, nil, ""), 200)
}
