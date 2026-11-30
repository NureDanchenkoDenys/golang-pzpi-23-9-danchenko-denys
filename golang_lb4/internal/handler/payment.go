package handler

import (
	"net/http"
	"time"
)

func owned(q request) (uint64, error) {
	id, e := idOf(q)
	if e != nil || !q.s.Orders[id] {
		return 0, missing()
	}
	return id, nil
}
func (a *App) order(q request) error {
	id, e := owned(q)
	if e != nil {
		return e
	}
	o, e := a.shop.Order(q.r.Context(), id)
	if e != nil {
		return e
	}
	return a.render(q.w, q.s, "order", "Замовлення", 200, page{"Order": o, "Ready": a.pay.Ready()})
}
func (a *App) startPayment(q request) error {
	id, e := owned(q)
	if e != nil {
		return e
	}
	f, e := a.pay.Start(q.r.Context(), id)
	if e != nil {
		return e
	}
	q.s.PaymentOrder = id
	q.s.PaymentData = f.Data
	q.s.PaymentSignature = f.Signature
	return goTo(q, orderPath(id)+"/pay")
}
func (a *App) handoff(q request) error {
	id, e := owned(q)
	if e != nil {
		return e
	}
	if q.s.PaymentOrder != id {
		return goTo(q, orderPath(id))
	}
	o, e := a.shop.Order(q.r.Context(), id)
	if e != nil {
		return e
	}
	if o.Status == "paid" || o.Status == "failed" {
		return goTo(q, orderPath(id))
	}
	return a.render(q.w, q.s, "pay", "Оплата замовлення", 200, page{"Order": o, "Data": q.s.PaymentData, "Signature": q.s.PaymentSignature})
}
func (a *App) refresh(q request) error {
	id, e := owned(q)
	if e != nil {
		return e
	}
	if e = a.pay.Refresh(q.r.Context(), id); e != nil {
		return e
	}
	q.s.Flash = "Статус замовлення оновлено."
	return goTo(q, orderPath(id))
}
func (a *App) callback(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		w.Header().Set("Allow", "POST")
		http.Error(w, "Потрібен POST.", 405)
		return
	}
	if e := r.ParseForm(); e != nil {
		http.Error(w, "Некоректна форма.", 400)
		return
	}
	if e := a.pay.Callback(r.Context(), r.PostForm.Get("data"), r.PostForm.Get("signature")); e != nil {
		a.failure(w, nil, e)
		return
	}
	w.WriteHeader(http.StatusOK)
}
func (a *App) analytics(q request) error {
	f := q.r.URL.Query()
	report, e := a.report(q.r.Context(), f.Get("from"), f.Get("to"), time.Now())
	if e != nil {
		return e
	}
	return a.render(q.w, q.s, "analytics", "Аналітика покупок", 200, page{"Report": report})
}
