package web

import (
	"bytes"
	"log"
	"net/http"
)

func (handler *Handler) IndexHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "Метод не підтримується", http.StatusMethodNotAllowed)
		return
	}

	monuments, err := handler.monuments.List(r.Context())
	if err != nil {
		log.Println(err)
		http.Error(w, "Не вдалося отримати дані", http.StatusInternalServerError)
		return
	}

	var result bytes.Buffer
	if err := handler.page.Execute(&result, monuments); err != nil {
		log.Println("Помилка шаблону:", err)
		http.Error(w, "Не вдалося сформувати сторінку", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if _, err := result.WriteTo(w); err != nil {
		log.Println("Помилка надсилання сторінки:", err)
	}
}
