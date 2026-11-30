package web

import (
	"bytes"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"golang_pz3/internal/domain"
	"golang_pz3/internal/usecase"
)

type editPageData struct {
	ID      int
	Form    monumentForm
	Options domain.MonumentOptions
	Error   string
}

func (handler *Handler) EditHandler(w http.ResponseWriter, r *http.Request) {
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
		handler.editError(w, err)
		return
	}
	if r.Method == http.MethodGet {
		form := monumentForm{
			Name:        monument.Name,
			Address:     monument.Address,
			DistrictID:  strconv.Itoa(monument.DistrictID),
			StyleID:     strconv.Itoa(monument.StyleID),
			ArchitectID: strconv.Itoa(monument.ArchitectID),
		}
		if monument.BuiltYear != nil {
			form.BuiltYear = strconv.Itoa(*monument.BuiltYear)
		}
		if monument.Description != nil {
			form.Description = *monument.Description
		}
		handler.showEditForm(w, r, id, form, "", http.StatusOK)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Не вдалося прочитати форму", http.StatusBadRequest)
		return
	}
	form := monumentForm{
		Name:        strings.TrimSpace(r.PostForm.Get("name")),
		Address:     strings.TrimSpace(r.PostForm.Get("address")),
		BuiltYear:   strings.TrimSpace(r.PostForm.Get("built_year")),
		Description: strings.TrimSpace(r.PostForm.Get("description")),
		DistrictID:  r.PostForm.Get("district_id"),
		StyleID:     r.PostForm.Get("style_id"),
		ArchitectID: r.PostForm.Get("architect_id"),
	}
	monument, err = form.monument()
	monument.ID = id
	if err == nil {
		err = handler.monuments.Update(r.Context(), monument)
	}
	if err != nil {
		var validation *usecase.ValidationError
		if errors.As(err, &validation) {
			handler.showEditForm(w, r, id, form, validation.Error(), http.StatusBadRequest)
		} else {
			handler.editError(w, err)
		}
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (handler *Handler) editError(w http.ResponseWriter, err error) {
	if errors.Is(err, domain.ErrMonumentNotFound) {
		http.Error(w, "Пам'ятку не знайдено", http.StatusNotFound)
		return
	}
	log.Println(err)
	http.Error(w, "Не вдалося виконати редагування", http.StatusInternalServerError)
}

func (handler *Handler) showEditForm(w http.ResponseWriter, r *http.Request, id int, form monumentForm, message string, status int) {
	options, err := handler.monuments.Options(r.Context())
	if err != nil {
		handler.editError(w, err)
		return
	}
	data := editPageData{ID: id, Form: form, Options: options, Error: message}
	var result bytes.Buffer
	if err := handler.editPage.Execute(&result, data); err != nil {
		handler.editError(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if _, err := result.WriteTo(w); err != nil {
		log.Println("Помилка надсилання форми редагування:", err)
	}
}
