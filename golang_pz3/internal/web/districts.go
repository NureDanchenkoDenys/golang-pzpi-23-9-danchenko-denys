package web

import (
	"bytes"
	"errors"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"

	"golang_pz3/internal/domain"
	"golang_pz3/internal/usecase"
)

type districtForm struct {
	Name        string
	Description string
}

type districtFormData struct {
	ID     int
	Action string
	Form   districtForm
	Error  string
}

type districtDeleteData struct {
	District domain.District
	Error    string
}

func (handler *Handler) DistrictListHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		http.Error(w, "Метод не підтримується", http.StatusMethodNotAllowed)
		return
	}
	districts, err := handler.districts.List(r.Context())
	if err != nil {
		handler.districtError(w, err)
		return
	}
	handler.renderDistrictPage(w, handler.districtListPage, districts, http.StatusOK)
}

func (handler *Handler) DistrictCreateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		w.Header().Set("Allow", "GET, POST")
		http.Error(w, "Метод не підтримується", http.StatusMethodNotAllowed)
		return
	}
	if r.Method == http.MethodGet {
		handler.showDistrictForm(w, 0, districtForm{}, "", http.StatusOK)
		return
	}
	form, err := readDistrictForm(r)
	if err != nil {
		http.Error(w, "Не вдалося прочитати форму", http.StatusBadRequest)
		return
	}
	if err := handler.districts.Create(r.Context(), form.district(0)); err != nil {
		handler.districtFormError(w, 0, form, err)
		return
	}
	http.Redirect(w, r, "/districts", http.StatusSeeOther)
}

func (handler *Handler) DistrictEditHandler(w http.ResponseWriter, r *http.Request) {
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
	district, err := handler.districts.GetByID(r.Context(), id)
	if err != nil {
		handler.districtError(w, err)
		return
	}
	if r.Method == http.MethodGet {
		form := districtForm{Name: district.Name}
		if district.Description != nil {
			form.Description = *district.Description
		}
		handler.showDistrictForm(w, id, form, "", http.StatusOK)
		return
	}
	form, err := readDistrictForm(r)
	if err != nil {
		http.Error(w, "Не вдалося прочитати форму", http.StatusBadRequest)
		return
	}
	if err := handler.districts.Update(r.Context(), form.district(id)); err != nil {
		handler.districtFormError(w, id, form, err)
		return
	}
	http.Redirect(w, r, "/districts", http.StatusSeeOther)
}

func (handler *Handler) DistrictDeleteHandler(w http.ResponseWriter, r *http.Request) {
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
	district, err := handler.districts.GetByID(r.Context(), id)
	if err != nil {
		handler.districtError(w, err)
		return
	}
	if r.Method == http.MethodGet {
		handler.renderDistrictPage(w, handler.districtDeletePage, districtDeleteData{District: district}, http.StatusOK)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Не вдалося прочитати підтвердження", http.StatusBadRequest)
		return
	}
	if r.PostForm.Get("confirm") != "yes" {
		handler.renderDistrictPage(w, handler.districtDeletePage,
			districtDeleteData{District: district, Error: "Видалення не підтверджено."}, http.StatusBadRequest)
		return
	}
	if err := handler.districts.Delete(r.Context(), id); err != nil {
		if errors.Is(err, domain.ErrDistrictInUse) {
			handler.renderDistrictPage(w, handler.districtDeletePage,
				districtDeleteData{District: district, Error: "Неможливо видалити район: він використовується пам'ятками."},
				http.StatusConflict)
		} else {
			handler.districtError(w, err)
		}
		return
	}
	http.Redirect(w, r, "/districts", http.StatusSeeOther)
}

func readDistrictForm(r *http.Request) (districtForm, error) {
	if err := r.ParseForm(); err != nil {
		return districtForm{}, err
	}
	return districtForm{
		Name:        strings.TrimSpace(r.PostForm.Get("name")),
		Description: strings.TrimSpace(r.PostForm.Get("description")),
	}, nil
}

func (form districtForm) district(id int) domain.District {
	district := domain.District{ID: id, Name: form.Name}
	if form.Description != "" {
		district.Description = &form.Description
	}
	return district
}

func (handler *Handler) showDistrictForm(w http.ResponseWriter, id int, form districtForm, message string, status int) {
	action := "/districts/create"
	if id > 0 {
		action = "/districts/edit?id=" + strconv.Itoa(id)
	}
	data := districtFormData{ID: id, Action: action, Form: form, Error: message}
	handler.renderDistrictPage(w, handler.districtFormPage, data, status)
}

func (handler *Handler) districtFormError(w http.ResponseWriter, id int, form districtForm, err error) {
	var validation *usecase.ValidationError
	if errors.As(err, &validation) {
		handler.showDistrictForm(w, id, form, validation.Error(), http.StatusBadRequest)
	} else if errors.Is(err, domain.ErrDistrictNameExists) {
		handler.showDistrictForm(w, id, form, "Район із такою назвою вже існує.", http.StatusConflict)
	} else {
		handler.districtError(w, err)
	}
}

func (handler *Handler) districtError(w http.ResponseWriter, err error) {
	if errors.Is(err, domain.ErrDistrictNotFound) {
		http.Error(w, "Район не знайдено", http.StatusNotFound)
		return
	}
	log.Println(err)
	http.Error(w, "Не вдалося виконати операцію з районом", http.StatusInternalServerError)
}

func (handler *Handler) renderDistrictPage(w http.ResponseWriter, page *template.Template, data any, status int) {
	var result bytes.Buffer
	if err := page.Execute(&result, data); err != nil {
		handler.districtError(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if _, err := result.WriteTo(w); err != nil {
		log.Println("Помилка надсилання сторінки районів:", err)
	}
}
