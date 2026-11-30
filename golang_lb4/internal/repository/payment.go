package repository

import (
	"context"

	"golang_lb4/internal/model"
)

type PaymentStore interface {
	OpenAttempt(context.Context, uint64, string) (model.PaymentAttempt, error)
	LatestReference(context.Context, uint64) (string, error)
	ApplyNotice(context.Context, model.PaymentNotice, model.PaymentDecision) error
}
