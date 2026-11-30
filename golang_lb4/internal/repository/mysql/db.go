package mysql

import (
	"context"
	"database/sql"
	"errors"
	"time"

	driver "github.com/go-sql-driver/mysql"
	"golang_lb4/internal/config"
)

type Store struct{ DB *sql.DB }

func Open(ctx context.Context, c config.Config) (*Store, error) {
	cfg := driver.NewConfig()
	cfg.User = c.DBUser
	cfg.Passwd = c.DBPassword
	cfg.Net = "tcp"
	cfg.Addr = c.DBAddr
	cfg.DBName = c.DBName
	cfg.ParseTime = true
	cfg.Loc = time.UTC
	cfg.Params = map[string]string{"time_zone": "'+00:00'"}
	if err := cfg.Apply(driver.Charset("utf8mb4", "")); err != nil {
		return nil, err
	}
	cfg.Timeout = 4 * time.Second
	cfg.ReadTimeout = 12 * time.Second
	cfg.WriteTimeout = 12 * time.Second
	conn, err := driver.NewConnector(cfg)
	if err != nil {
		return nil, errors.New("перевірте параметри MySQL")
	}
	db := sql.OpenDB(conn)
	db.SetMaxOpenConns(16)
	db.SetMaxIdleConns(8)
	db.SetConnMaxLifetime(5 * time.Minute)
	ping, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err = db.PingContext(ping); err != nil {
		db.Close()
		return nil, errors.New("MySQL недоступний або доступ відхилено. Перевірте DB_ADDR, DB_NAME, DB_USER і DB_PASSWORD")
	}
	return &Store{DB: db}, nil
}
