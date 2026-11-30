package web

import (
	"bytes"
	"log"
	"net/http"
)

func (handler *Handler) AnalyticsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		http.Error(w, "Метод не підтримується", http.StatusMethodNotAllowed)
		return
	}
	report, err := handler.analytics.Report(r.Context())
	if err != nil {
		log.Println(err)
		http.Error(w, "Не вдалося отримати аналітику", http.StatusInternalServerError)
		return
	}
	var result bytes.Buffer
	if err := handler.analyticsPage.Execute(&result, report); err != nil {
		log.Println("Помилка шаблону аналітики:", err)
		http.Error(w, "Не вдалося сформувати аналітику", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if _, err := result.WriteTo(w); err != nil {
		log.Println("Помилка надсилання аналітики:", err)
	}
}
