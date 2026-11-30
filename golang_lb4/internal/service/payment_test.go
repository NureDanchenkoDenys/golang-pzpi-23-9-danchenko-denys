package service

import (
	"errors"
	"testing"

	"golang_lb4/internal/model"
)

func TestReconcilePaymentSequence(t *testing.T) {
	base := model.PaymentState{OrderStatus: "pending", OrderTotal: 1234, AttemptAmount: 1234, Currency: "UAH", Latest: true}
	for _, tc := range []struct {
		label, order, attempt, notice, wantOrder, wantAttempt string
		latest                                                bool
	}{
		{"проміжний стан", "pending", "", "processing", "pending", "processing", true},
		{"відхилення", "pending", "processing", "failure", "failed", "failure", true},
		{"спізніле проміжне", "failed", "failure", "processing", "failed", "failure", true},
		{"успіх попередньої спроби", "pending", "failure", "success", "paid", "success", false},
		{"повторний успішний callback", "paid", "success", "success", "paid", "success", true},
		{"відмова після успіху", "paid", "success", "failure", "paid", "success", true},
		{"відмова іншої спроби", "paid", "", "error", "paid", "error", false},
		{"старе повідомлення після повторного старту", "pending", "failure", "failure", "pending", "failure", false},
	} {
		t.Run(tc.label, func(t *testing.T) {
			s := base
			s.OrderStatus, s.AttemptStatus, s.Latest = tc.order, tc.attempt, tc.latest
			n := model.PaymentNotice{PaymentAttempt: model.PaymentAttempt{Amount: 1234}, Currency: "UAH", Status: tc.notice, PaymentID: "77"}
			change, err := reconcilePayment(s, n)
			if err != nil || change.OrderStatus != tc.wantOrder || change.AttemptStatus != tc.wantAttempt {
				t.Fatal(change, err)
			}
			s.OrderStatus, s.AttemptStatus, s.PaymentID = change.OrderStatus, change.AttemptStatus, change.PaymentID
			again, err := reconcilePayment(s, n)
			if err != nil || again != change {
				t.Fatal("повторна доставка змінила стан", again, err)
			}
		})
	}
}

func TestReconcileRejectsMismatch(t *testing.T) {
	n := model.PaymentNotice{PaymentAttempt: model.PaymentAttempt{Amount: 1234}, Currency: "UAH", PaymentID: "123", Status: "success"}
	for _, s := range []model.PaymentState{
		{OrderTotal: 1233, AttemptAmount: 1234, Currency: "UAH"},
		{OrderTotal: 1234, AttemptAmount: 1233, Currency: "UAH"},
		{OrderTotal: 1234, AttemptAmount: 1234, Currency: "USD"},
		{OrderTotal: 1234, AttemptAmount: 1234, Currency: "UAH", PaymentID: "321"},
	} {
		if _, err := reconcilePayment(s, n); !errors.Is(err, ErrPaymentInvalid) {
			t.Fatal(s, err)
		}
	}
}
