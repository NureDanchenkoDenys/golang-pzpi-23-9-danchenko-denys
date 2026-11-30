package web

import (
	"bytes"
	"errors"
	"log"
	"net/http"
	"strconv"

	"golang_pz3/internal/domain"
)

type deletePageData struct {
	Monument domain.Monument
	Error    string
}

func (handler *Handler) DeleteHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		w.Header().Set("Allow", "GET, POST")
		http.Error(w, "Метод не підтримується", http.StatusMethodNotAllowed)
		return
	}
	id, err := strconv.Atoi(r.URL.Query().Get("id"))
	if err != nil || id < 1 {
		http.Error(w, "ID має бути додатним цілим числом", http.StatusBadRequest)
		return
	}
	monument, err := handler.monuments.GetByID(r.Context(), id)
	if err != nil {
		handler.deleteError(w, err)
		return
	}
	if r.Method == http.MethodGet {
		handler.showDeletePage(w, monument, "", http.StatusOK)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Не вдалося прочитати підтвердження", http.StatusBadRequest)
		return
	}
	if r.PostForm.Get("confirm") != "yes" {
		handler.showDeletePage(w, monument, "Видалення не підтверджено.", http.StatusBadRequest)
		return
	}
	if err := handler.monuments.Delete(r.Context(), id); err != nil {
		if errors.Is(err, domain.ErrMonumentHasVisits) {
			handler.showDeletePage(w, monument,
				"Неможливо видалити пам'ятку: для неї зареєстровано відвідування. Спочатку потрібно видалити пов'язані відвідування.",
				http.StatusConflict)
		} else {
			handler.deleteError(w, err)
		}
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (handler *Handler) deleteError(w http.ResponseWriter, err error) {
	if errors.Is(err, domain.ErrMonumentNotFound) {
		http.Error(w, "Пам'ятку не знайдено", http.StatusNotFound)
		return
	}
	log.Println(err)
	http.Error(w, "Не вдалося видалити пам'ятку", http.StatusInternalServerError)
}

func (handler *Handler) showDeletePage(w http.ResponseWriter, monument domain.Monument, message string, status int) {
	data := deletePageData{Monument: monument, Error: message}
	var result bytes.Buffer
	if err := handler.deletePage.Execute(&result, data); err != nil {
		handler.deleteError(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if _, err := result.WriteTo(w); err != nil {
		log.Println("Помилка надсилання підтвердження видалення:", err)
	}
}
