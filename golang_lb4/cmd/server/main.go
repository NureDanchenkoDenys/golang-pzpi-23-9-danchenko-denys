package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	bookstore "golang_lb4"
	"golang_lb4/internal/config"
	"golang_lb4/internal/handler"
	"golang_lb4/internal/liqpay"
	"golang_lb4/internal/repository/mysql"
	"golang_lb4/internal/service"
)

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	c, e := config.Load()
	if e != nil {
		return e
	}
	store, e := mysql.Open(ctx, c)
	if e != nil {
		return e
	}
	defer store.DB.Close()
	payments := service.NewPayments(store, liqpay.NewClient(c.PublicKey, c.PrivateKey, c.BaseURL))
	report := func(ctx context.Context, from, to string, now time.Time) (*service.Report, error) {
		return service.PurchaseReport(ctx, store, from, to, now)
	}
	h, e := handler.New(ctx, c, service.Shop{Repo: store}, payments, report, bookstore.Assets)
	if e != nil {
		return e
	}
	srv := http.Server{Addr: c.Addr, Handler: h, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 12 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 32 << 10}
	done := make(chan error, 1)
	go func() { done <- srv.ListenAndServe() }()
	log.Printf("Адреса %s. MySQL підключено. Sandbox увімкнено: %t. Адміністратора налаштовано: %t.", c.BaseURL, payments.Ready(), c.AdminUser != "" && c.AdminPassword != "")
	select {
	case e = <-done:
		if errors.Is(e, http.ErrServerClosed) {
			return nil
		}
		return e
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if e = srv.Shutdown(shutdown); e != nil {
			srv.Close()
			return e
		}
		return nil
	}
}
func main() {
	if e := run(); e != nil {
		log.Fatal(e)
	}
}
