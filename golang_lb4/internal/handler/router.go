package handler

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"
	"time"

	"golang_lb4/internal/config"
	"golang_lb4/internal/model"
	"golang_lb4/internal/service"
	"golang_lb4/internal/session"
)

type ReportFunc func(context.Context, string, string, time.Time) (*service.Report, error)
type App struct {
	cfg       config.Config
	shop      service.Shop
	pay       *service.Payments
	report    ReportFunc
	sessions  *session.Store
	templates map[string]*template.Template
}
type page map[string]any
type request struct {
	w http.ResponseWriter
	r *http.Request
	s *session.State
}
type endpoint func(request) error
type issue struct {
	code int
	msg  string
}

func (e issue) Error() string { return e.msg }
func bad(msg string) error    { return issue{400, msg} }
func missing() error          { return issue{404, "Сторінку не знайдено."} }
func matches(a, b string) bool {
	x := sha256.Sum256([]byte(a))
	y := sha256.Sum256([]byte(b))
	return subtle.ConstantTimeCompare(x[:], y[:]) == 1
}

func New(ctx context.Context, c config.Config, shop service.Shop, pay *service.Payments, report ReportFunc, assets fs.FS) (http.Handler, error) {
	a := &App{cfg: c, shop: shop, pay: pay, report: report, sessions: session.New(ctx, c.Secure), templates: map[string]*template.Template{}}
	pages, err := fs.Glob(assets, "templates/*.html")
	if err != nil {
		return nil, err
	}
	for _, file := range pages {
		name := strings.TrimSuffix(path.Base(file), ".html")
		if name == "layout" {
			continue
		}
		t, err := template.New("layout").Funcs(template.FuncMap{"status": statusLabel}).ParseFS(assets, "templates/layout.html", file)
		if err != nil {
			return nil, err
		}
		a.templates[name] = t
	}
	mux := http.NewServeMux()
	mux.Handle("GET /static/", http.FileServerFS(assets))
	a.route(mux, "/{$}", false, a.catalog, nil)
	a.route(mux, "/admin/login", false, a.loginPage, a.login)
	a.route(mux, "/admin/logout", true, nil, a.logout)
	a.route(mux, "/admin/books/new", true, a.bookForm, a.createBook)
	a.route(mux, "/admin/books/{id}/delete", true, a.deleteForm, a.deleteBook)
	a.route(mux, "/analytics", true, a.analytics, nil)
	a.route(mux, "/cart", false, a.cart, nil)
	a.route(mux, "/cart/{id}/add", false, nil, a.add)
	a.route(mux, "/cart/{id}/update", false, nil, a.update)
	a.route(mux, "/cart/{id}/remove", false, nil, a.remove)
	a.route(mux, "/checkout", false, a.checkoutPage, a.checkout)
	a.route(mux, "/orders/{id}", false, a.order, nil)
	a.route(mux, "/orders/{id}/pay", false, a.handoff, a.startPayment)
	a.route(mux, "/orders/{id}/refresh", false, nil, a.refresh)
	mux.HandleFunc("/payments/callback", a.callback)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { a.failure(w, nil, missing()) })
	origin, _ := url.Parse(c.BaseURL)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "same-origin")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self'; form-action 'self' https://www.liqpay.ua; frame-ancestors 'none'; base-uri 'none'")
		if !strings.EqualFold(r.Host, origin.Host) {
			a.failure(w, nil, bad("Невідома адреса сайту."))
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
		ctx, cancel := context.WithTimeout(r.Context(), 24*time.Second)
		defer cancel()
		mux.ServeHTTP(w, r.WithContext(ctx))
	}), nil
}

func (a *App) route(m *http.ServeMux, pattern string, admin bool, get, post endpoint) {
	m.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
		var fn endpoint
		switch r.Method {
		case "GET", "HEAD":
			fn = get
		case "POST":
			fn = post
		}
		if fn == nil {
			var methods []string
			if get != nil {
				methods = append(methods, "GET", "HEAD")
			}
			if post != nil {
				methods = append(methods, "POST")
			}
			w.Header().Set("Allow", strings.Join(methods, ", "))
			a.failure(w, nil, issue{405, "Цей метод запиту недоступний."})
			return
		}
		st, release := a.sessions.Acquire(w, r)
		defer release()
		if admin && !st.Admin {
			if r.Method == "POST" {
				a.failure(w, st, issue{403, "Увійдіть як адміністратор."})
			} else {
				http.Redirect(w, r, "/admin/login", 303)
			}
			return
		}
		if r.Method == "POST" {
			if err := r.ParseForm(); err != nil {
				a.failure(w, st, bad("Форма завелика або пошкоджена."))
				return
			}
			if origin := r.Header.Get("Origin"); (origin != "" && origin != a.cfg.BaseURL) || r.Header.Get("Sec-Fetch-Site") == "cross-site" || !matches(st.CSRF, r.PostForm.Get("csrf")) {
				a.failure(w, st, issue{403, "Перевірка форми не пройдена. Оновіть сторінку."})
				return
			}
		}
		if err := fn(request{w, r, st}); err != nil {
			a.failure(w, st, err)
		}
	})
}
func (a *App) render(w http.ResponseWriter, st *session.State, name, title string, status int, p page) error {
	if p == nil {
		p = page{}
	}
	p["Title"] = title
	if st != nil {
		p["CSRF"] = st.CSRF
		p["Admin"] = st.Admin
		p["Flash"] = st.Flash
		p["LastOrder"] = st.LastOrder
		count := 0
		for _, q := range st.Cart {
			count += q
		}
		p["Count"] = count
	}
	var buf bytes.Buffer
	if err := a.templates[name].ExecuteTemplate(&buf, "layout", p); err != nil {
		return err
	}
	if st != nil {
		st.Flash = ""
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, err := buf.WriteTo(w)
	return err
}
func (a *App) failure(w http.ResponseWriter, st *session.State, err error) {
	e := issue{500, "Не вдалося виконати дію. Спробуйте пізніше."}
	var user issue
	switch {
	case errors.As(err, &user):
		e = user
	case errors.Is(err, model.ErrNotFound), errors.Is(err, service.ErrPaymentMissing):
		e = issue{404, "Запис не знайдено."}
	case errors.Is(err, model.ErrInvalid):
		e = issue{400, err.Error()}
	case errors.Is(err, service.ErrDateRange):
		e = issue{400, service.ErrDateRange.Error()}
	case errors.Is(err, service.ErrPaymentInvalid):
		e = issue{400, "Дані платежу не пройшли перевірку."}
	case errors.Is(err, service.ErrPaymentPaid):
		e = issue{409, "Замовлення вже оплачено."}
	case errors.Is(err, service.ErrPaymentUnavailable):
		e = issue{503, "Тестова оплата ще не налаштована."}
	case errors.Is(err, service.ErrPaymentGateway):
		e = issue{502, "Платіжний сервіс тимчасово недоступний."}
	default:
		log.Printf("помилка обробки запиту (%T)", err)
	}
	if err := a.render(w, st, "error", fmt.Sprintf("Помилка %d", e.code), e.code, page{"Message": e.msg}); err != nil {
		http.Error(w, e.msg, e.code)
	}
}
func idOf(q request) (uint64, error) {
	id, e := strconv.ParseUint(q.r.PathValue("id"), 10, 64)
	if e != nil || id == 0 {
		return 0, missing()
	}
	return id, nil
}
func goTo(q request, location string) error {
	http.Redirect(q.w, q.r, location, http.StatusSeeOther)
	return nil
}
func statusLabel(s string) string {
	switch s {
	case "paid":
		return "Оплачено"
	case "failed":
		return "Оплата не вдалася"
	default:
		return "Очікує оплати"
	}
}
