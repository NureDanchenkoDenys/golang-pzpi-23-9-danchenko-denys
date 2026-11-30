package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"

	"golang_lb4/internal/liqpay"
	"golang_lb4/internal/model"
	"golang_lb4/internal/repository"
)

var (
	ErrPaymentUnavailable = liqpay.ErrUnavailable
	ErrPaymentGateway     = liqpay.ErrGateway
	ErrPaymentInvalid     = model.ErrPaymentInvalid
	ErrPaymentMissing     = model.ErrPaymentMissing
	ErrPaymentPaid        = model.ErrPaymentPaid
)

type Payments struct {
	store  repository.PaymentStore
	client *liqpay.Client
}

func NewPayments(store repository.PaymentStore, client *liqpay.Client) *Payments {
	return &Payments{store, client}
}

func (p *Payments) Ready() bool { return p.client.Ready() }

func (p *Payments) Start(ctx context.Context, order uint64) (liqpay.Form, error) {
	if !p.Ready() {
		return liqpay.Form{}, ErrPaymentUnavailable
	}
	var nonce [16]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return liqpay.Form{}, err
	}
	attempt, err := p.store.OpenAttempt(ctx, order, "book-"+hex.EncodeToString(nonce[:]))
	if err != nil {
		return liqpay.Form{}, err
	}
	return p.client.Checkout(order, attempt)
}

func (p *Payments) Callback(ctx context.Context, data, signature string) error {
	notice, err := p.client.Verify(data, signature)
	if err != nil {
		return err
	}
	return p.store.ApplyNotice(ctx, notice, reconcilePayment)
}

func (p *Payments) Refresh(ctx context.Context, order uint64) error {
	if !p.Ready() {
		return ErrPaymentUnavailable
	}
	ref, err := p.store.LatestReference(ctx, order)
	if err != nil {
		return err
	}
	notice, err := p.client.Status(ctx, ref)
	if err != nil {
		return err
	}
	return p.store.ApplyNotice(ctx, notice, reconcilePayment)
}

func failedAttempt(status string) bool {
	return status == "failure" || status == "error" || status == "reversed"
}

func reconcilePayment(s model.PaymentState, n model.PaymentNotice) (model.PaymentChange, error) {
	if n.Amount != s.OrderTotal || n.Amount != s.AttemptAmount || n.Currency != s.Currency ||
		(s.PaymentID != "" && n.PaymentID != "" && s.PaymentID != n.PaymentID) {
		return model.PaymentChange{}, ErrPaymentInvalid
	}
	change := model.PaymentChange{OrderStatus: s.OrderStatus, AttemptStatus: s.AttemptStatus, PaymentID: s.PaymentID}
	if n.PaymentID != "" {
		change.PaymentID = n.PaymentID
	}

	if s.AttemptStatus == "success" || (failedAttempt(s.AttemptStatus) && n.Status != "success") {
		return change, nil
	}
	change.AttemptStatus = n.Status
	switch {
	case n.Status == "success":
		change.OrderStatus = "paid"
	case s.Latest && s.OrderStatus != "paid" && failedAttempt(n.Status):
		change.OrderStatus = "failed"
	}
	return change, nil
}
