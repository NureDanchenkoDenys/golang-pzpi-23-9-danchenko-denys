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

type styleForm struct {
	Name        string
	Description string
}

type styleFormData struct {
	ID     int
	Action string
	Form   styleForm
	Error  string
}

type styleDeleteData struct {
	Style domain.Style
	Error string
}

func (handler *Handler) StyleListHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		http.Error(w, "Метод не підтримується", http.StatusMethodNotAllowed)
		return
	}
	styles, err := handler.styles.List(r.Context())
	if err != nil {
		handler.styleError(w, err)
		return
	}
	handler.renderStylePage(w, handler.styleListPage, styles, http.StatusOK)
}

func (handler *Handler) StyleCreateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		w.Header().Set("Allow", "GET, POST")
		http.Error(w, "Метод не підтримується", http.StatusMethodNotAllowed)
		return
	}
	if r.Method == http.MethodGet {
		handler.showStyleForm(w, 0, styleForm{}, "", http.StatusOK)
		return
	}
	form, err := readStyleForm(r)
	if err != nil {
		http.Error(w, "Не вдалося прочитати форму", http.StatusBadRequest)
		return
	}
	if err := handler.styles.Create(r.Context(), form.style(0)); err != nil {
		handler.styleFormError(w, 0, form, err)
		return
	}
	http.Redirect(w, r, "/styles", http.StatusSeeOther)
}

func (handler *Handler) StyleEditHandler(w http.ResponseWriter, r *http.Request) {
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
	style, err := handler.styles.GetByID(r.Context(), id)
	if err != nil {
		handler.styleError(w, err)
		return
	}
	if r.Method == http.MethodGet {
		form := styleForm{Name: style.Name}
		if style.Description != nil {
			form.Description = *style.Description
		}
		handler.showStyleForm(w, id, form, "", http.StatusOK)
		return
	}
	form, err := readStyleForm(r)
	if err != nil {
		http.Error(w, "Не вдалося прочитати форму", http.StatusBadRequest)
		return
	}
	if err := handler.styles.Update(r.Context(), form.style(id)); err != nil {
		handler.styleFormError(w, id, form, err)
		return
	}
	http.Redirect(w, r, "/styles", http.StatusSeeOther)
}

func (handler *Handler) StyleDeleteHandler(w http.ResponseWriter, r *http.Request) {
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
	style, err := handler.styles.GetByID(r.Context(), id)
	if err != nil {
		handler.styleError(w, err)
		return
	}
	if r.Method == http.MethodGet {
		handler.renderStylePage(w, handler.styleDeletePage, styleDeleteData{Style: style}, http.StatusOK)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Не вдалося прочитати підтвердження", http.StatusBadRequest)
		return
	}
	if r.PostForm.Get("confirm") != "yes" {
		handler.renderStylePage(w, handler.styleDeletePage,
			styleDeleteData{Style: style, Error: "Видалення не підтверджено."}, http.StatusBadRequest)
		return
	}
	if err := handler.styles.Delete(r.Context(), id); err != nil {
		if errors.Is(err, domain.ErrStyleInUse) {
			handler.renderStylePage(w, handler.styleDeletePage,
				styleDeleteData{Style: style, Error: "Неможливо видалити стиль: він використовується пам'ятками."},
				http.StatusConflict)
		} else {
			handler.styleError(w, err)
		}
		return
	}
	http.Redirect(w, r, "/styles", http.StatusSeeOther)
}

func readStyleForm(r *http.Request) (styleForm, error) {
	if err := r.ParseForm(); err != nil {
		return styleForm{}, err
	}
	return styleForm{
		Name:        strings.TrimSpace(r.PostForm.Get("name")),
		Description: strings.TrimSpace(r.PostForm.Get("description")),
	}, nil
}

func (form styleForm) style(id int) domain.Style {
	style := domain.Style{ID: id, Name: form.Name}
	if form.Description != "" {
		style.Description = &form.Description
	}
	return style
}

func (handler *Handler) showStyleForm(w http.ResponseWriter, id int, form styleForm, message string, status int) {
	action := "/styles/create"
	if id > 0 {
		action = "/styles/edit?id=" + strconv.Itoa(id)
	}
	data := styleFormData{ID: id, Action: action, Form: form, Error: message}
	handler.renderStylePage(w, handler.styleFormPage, data, status)
}

func (handler *Handler) styleFormError(w http.ResponseWriter, id int, form styleForm, err error) {
	var validation *usecase.ValidationError
	if errors.As(err, &validation) {
		handler.showStyleForm(w, id, form, validation.Error(), http.StatusBadRequest)
	} else if errors.Is(err, domain.ErrStyleNameExists) {
		handler.showStyleForm(w, id, form, "Стиль із такою назвою вже існує.", http.StatusConflict)
	} else {
		handler.styleError(w, err)
	}
}

func (handler *Handler) styleError(w http.ResponseWriter, err error) {
	if errors.Is(err, domain.ErrStyleNotFound) {
		http.Error(w, "Стиль не знайдено", http.StatusNotFound)
		return
	}
	log.Println(err)
	http.Error(w, "Не вдалося виконати операцію з стилем", http.StatusInternalServerError)
}

func (handler *Handler) renderStylePage(w http.ResponseWriter, page *template.Template, data any, status int) {
	var result bytes.Buffer
	if err := page.Execute(&result, data); err != nil {
		handler.styleError(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if _, err := result.WriteTo(w); err != nil {
		log.Println("Помилка надсилання сторінки стилів:", err)
	}
}
