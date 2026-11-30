package config

import (
	"errors"
	"net"
	"net/url"
	"os"
	"strings"
)

type Config struct {
	Addr, BaseURL, DBAddr, DBName, DBUser, DBPassword string
	AdminUser, AdminPassword, PublicKey, PrivateKey   string
	Secure                                            bool
}

func value(key, fallback string) string {
	if s := os.Getenv(key); s != "" {
		return s
	}
	return fallback
}

func Load() (Config, error) {
	c := Config{
		Addr: value("HTTP_ADDR", "127.0.0.1:8182"), BaseURL: strings.TrimRight(value("PUBLIC_BASE_URL", "http://127.0.0.1:8182"), "/"),
		DBAddr: value("DB_ADDR", "127.0.0.1:3306"), DBName: value("DB_NAME", "bookstore_lab4"), DBUser: os.Getenv("DB_USER"), DBPassword: os.Getenv("DB_PASSWORD"),
		AdminUser: os.Getenv("ADMIN_USER"), AdminPassword: os.Getenv("ADMIN_PASSWORD"), PublicKey: os.Getenv("LIQPAY_PUBLIC_KEY"), PrivateKey: os.Getenv("LIQPAY_PRIVATE_KEY"),
	}
	if c.DBUser == "" {
		return c, errors.New("задайте DB_USER та локальні параметри доступу до MySQL")
	}
	u, err := url.Parse(c.BaseURL)
	if err != nil || u.Hostname() == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || (u.Scheme != "https" && u.Scheme != "http") {
		return c, errors.New("PUBLIC_BASE_URL має містити схему та адресу сайту")
	}
	c.Secure = u.Scheme == "https"
	if !c.Secure && !(net.ParseIP(u.Hostname()).IsLoopback() || u.Hostname() == "localhost") {
		return c, errors.New("для зовнішнього домену потрібен HTTPS")
	}
	host, _, err := net.SplitHostPort(c.Addr)
	if err != nil || !net.ParseIP(host).IsLoopback() {
		return c, errors.New("HTTP_ADDR має вказувати на локальну loopback IP-адресу та порт")
	}
	return c, nil
}
