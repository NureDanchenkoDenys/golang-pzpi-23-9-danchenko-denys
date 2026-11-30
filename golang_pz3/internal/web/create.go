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

type monumentForm struct {
	Name        string
	Address     string
	BuiltYear   string
	Description string
	DistrictID  string
	StyleID     string
	ArchitectID string
}

type createPageData struct {
	Form    monumentForm
	Options domain.MonumentOptions
	Error   string
}

func (handler *Handler) CreateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		w.Header().Set("Allow", "GET, POST")
		http.Error(w, "Метод не підтримується", http.StatusMethodNotAllowed)
		return
	}
	var form monumentForm
	if r.Method == http.MethodGet {
		handler.showCreateForm(w, r, form, "", http.StatusOK)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Не вдалося прочитати форму", http.StatusBadRequest)
		return
	}
	form = monumentForm{
		Name:        strings.TrimSpace(r.PostForm.Get("name")),
		Address:     strings.TrimSpace(r.PostForm.Get("address")),
		BuiltYear:   strings.TrimSpace(r.PostForm.Get("built_year")),
		Description: strings.TrimSpace(r.PostForm.Get("description")),
		DistrictID:  r.PostForm.Get("district_id"),
		StyleID:     r.PostForm.Get("style_id"),
		ArchitectID: r.PostForm.Get("architect_id"),
	}
	monument, err := form.monument()
	if err == nil {
		err = handler.monuments.Create(r.Context(), monument)
	}
	if err != nil {
		var validation *usecase.ValidationError
		if errors.As(err, &validation) {
			handler.showCreateForm(w, r, form, validation.Error(), http.StatusBadRequest)
		} else {
			log.Println(err)
			http.Error(w, "Не вдалося зберегти пам'ятку", http.StatusInternalServerError)
		}
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (form monumentForm) monument() (domain.Monument, error) {
	monument := domain.Monument{Name: form.Name, Address: form.Address}
	if form.BuiltYear != "" {
		year, err := strconv.Atoi(form.BuiltYear)
		if err != nil {
			return monument, &usecase.ValidationError{Message: "Рік має бути цілим числом."}
		}
		monument.BuiltYear = &year
	}
	if form.Description != "" {
		monument.Description = &form.Description
	}
	districtID, districtErr := strconv.Atoi(form.DistrictID)
	styleID, styleErr := strconv.Atoi(form.StyleID)
	architectID, architectErr := strconv.Atoi(form.ArchitectID)
	if districtErr != nil || styleErr != nil || architectErr != nil {
		return monument, &usecase.ValidationError{Message: "Виберіть район, стиль та архітектора зі списків."}
	}
	monument.DistrictID = districtID
	monument.StyleID = styleID
	monument.ArchitectID = architectID
	return monument, nil
}

func (handler *Handler) showCreateForm(w http.ResponseWriter, r *http.Request, form monumentForm, message string, status int) {
	options, err := handler.monuments.Options(r.Context())
	if err != nil {
		log.Println(err)
		http.Error(w, "Не вдалося завантажити довідники", http.StatusInternalServerError)
		return
	}
	data := createPageData{Form: form, Options: options, Error: message}
	var result bytes.Buffer
	if err := handler.createPage.Execute(&result, data); err != nil {
		log.Println("Помилка форми:", err)
		http.Error(w, "Не вдалося сформувати форму", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if _, err := result.WriteTo(w); err != nil {
		log.Println("Помилка надсилання форми:", err)
	}
}
