package model

import (
	"errors"
	"time"
)

var (
	ErrPaymentPaid    = errors.New("замовлення вже оплачено")
	ErrPaymentMissing = errors.New("спробу оплати або замовлення не знайдено")
	ErrPaymentInvalid = errors.New("дані платежу не пройшли перевірку")
)

type PaymentAttempt struct {
	Reference string
	Amount    Money
}

type PaymentNotice struct {
	PaymentAttempt
	PaymentID   string
	Currency    string
	Status      string
	CompletedAt time.Time
}

type PaymentState struct {
	OrderStatus, AttemptStatus, PaymentID string
	OrderTotal, AttemptAmount             Money
	Currency                              string
	Latest                                bool
}

type PaymentChange struct {
	OrderStatus, AttemptStatus, PaymentID string
}

type PaymentDecision func(PaymentState, PaymentNotice) (PaymentChange, error)
