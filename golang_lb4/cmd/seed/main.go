package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"time"
	_ "time/tzdata"

	"golang_lb4/internal/config"
	"golang_lb4/internal/repository/mysql"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	zone, err := time.LoadLocation("Europe/Kyiv")
	if err != nil {
		return err
	}
	today := time.Now().In(zone)
	endDate := flag.String("end", today.AddDate(0, 0, -1).Format(time.DateOnly), "останній день 28-денного періоду, РРРР-ММ-ДД")
	flag.Parse()
	end, err := time.ParseInLocation(time.DateOnly, *endDate, zone)
	if err != nil || end.Year() < 1001 || !end.Before(time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, zone)) {
		return errors.New("Для -end вкажіть минулу дату у форматі РРРР-ММ-ДД.")
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	parent, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	ctx, cancel := context.WithTimeout(parent, 2*time.Minute)
	defer cancel()
	store, err := mysql.Open(ctx, cfg)
	if err != nil {
		return err
	}
	defer store.DB.Close()
	count, err := store.GenerateOrders(ctx, end)
	if err != nil {
		return err
	}
	fmt.Printf("Додано %d оплачених замовлень за період %s — %s.\n", count, end.AddDate(0, 0, -27).Format(time.DateOnly), *endDate)
	return nil
}
