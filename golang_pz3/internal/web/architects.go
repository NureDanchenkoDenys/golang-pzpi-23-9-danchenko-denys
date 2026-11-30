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

type architectForm struct {
	FullName  string
	BirthYear string
	Biography string
}

type architectFormData struct {
	ID     int
	Action string
	Form   architectForm
	Error  string
}

type architectDeleteData struct {
	Architect domain.Architect
	Error     string
}

func (handler *Handler) ArchitectListHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		http.Error(w, "Метод не підтримується", http.StatusMethodNotAllowed)
		return
	}
	architects, err := handler.architects.List(r.Context())
	if err != nil {
		handler.architectError(w, err)
		return
	}
	handler.renderArchitectPage(w, handler.architectListPage, architects, http.StatusOK)
}

func (handler *Handler) ArchitectCreateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		w.Header().Set("Allow", "GET, POST")
		http.Error(w, "Метод не підтримується", http.StatusMethodNotAllowed)
		return
	}
	if r.Method == http.MethodGet {
		handler.showArchitectForm(w, 0, architectForm{}, "", http.StatusOK)
		return
	}
	form, err := readArchitectForm(r)
	if err != nil {
		http.Error(w, "Не вдалося прочитати форму", http.StatusBadRequest)
		return
	}
	architect, err := form.architect(0)
	if err == nil {
		err = handler.architects.Create(r.Context(), architect)
	}
	if err != nil {
		handler.architectFormError(w, 0, form, err)
		return
	}
	http.Redirect(w, r, "/architects", http.StatusSeeOther)
}

func (handler *Handler) ArchitectEditHandler(w http.ResponseWriter, r *http.Request) {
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
	architect, err := handler.architects.GetByID(r.Context(), id)
	if err != nil {
		handler.architectError(w, err)
		return
	}
	if r.Method == http.MethodGet {
		form := architectForm{FullName: architect.FullName}
		if architect.BirthYear != nil {
			form.BirthYear = strconv.Itoa(*architect.BirthYear)
		}
		if architect.Biography != nil {
			form.Biography = *architect.Biography
		}
		handler.showArchitectForm(w, id, form, "", http.StatusOK)
		return
	}
	form, err := readArchitectForm(r)
	if err != nil {
		http.Error(w, "Не вдалося прочитати форму", http.StatusBadRequest)
		return
	}
	architect, err = form.architect(id)
	if err == nil {
		err = handler.architects.Update(r.Context(), architect)
	}
	if err != nil {
		handler.architectFormError(w, id, form, err)
		return
	}
	http.Redirect(w, r, "/architects", http.StatusSeeOther)
}

func (handler *Handler) ArchitectDeleteHandler(w http.ResponseWriter, r *http.Request) {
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
	architect, err := handler.architects.GetByID(r.Context(), id)
	if err != nil {
		handler.architectError(w, err)
		return
	}
	if r.Method == http.MethodGet {
		handler.renderArchitectPage(w, handler.architectDeletePage, architectDeleteData{Architect: architect}, http.StatusOK)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Не вдалося прочитати підтвердження", http.StatusBadRequest)
		return
	}
	if r.PostForm.Get("confirm") != "yes" {
		handler.renderArchitectPage(w, handler.architectDeletePage,
			architectDeleteData{Architect: architect, Error: "Видалення не підтверджено."}, http.StatusBadRequest)
		return
	}
	if err := handler.architects.Delete(r.Context(), id); err != nil {
		if errors.Is(err, domain.ErrArchitectInUse) {
			handler.renderArchitectPage(w, handler.architectDeletePage,
				architectDeleteData{Architect: architect, Error: "Неможливо видалити архітектор: він використовується пам'ятками."},
				http.StatusConflict)
		} else {
			handler.architectError(w, err)
		}
		return
	}
	http.Redirect(w, r, "/architects", http.StatusSeeOther)
}

func readArchitectForm(r *http.Request) (architectForm, error) {
	if err := r.ParseForm(); err != nil {
		return architectForm{}, err
	}
	return architectForm{
		FullName:  strings.TrimSpace(r.PostForm.Get("full_name")),
		BirthYear: strings.TrimSpace(r.PostForm.Get("birth_year")),
		Biography: strings.TrimSpace(r.PostForm.Get("biography")),
	}, nil
}

func (form architectForm) architect(id int) (domain.Architect, error) {
	architect := domain.Architect{ID: id, FullName: form.FullName}
	if form.BirthYear != "" {
		year, err := strconv.Atoi(form.BirthYear)
		if err != nil {
			return architect, &usecase.ValidationError{Message: "Рік народження має бути цілим числом."}
		}
		architect.BirthYear = &year
	}
	if form.Biography != "" {
		architect.Biography = &form.Biography
	}
	return architect, nil
}

func (handler *Handler) showArchitectForm(w http.ResponseWriter, id int, form architectForm, message string, status int) {
	action := "/architects/create"
	if id > 0 {
		action = "/architects/edit?id=" + strconv.Itoa(id)
	}
	data := architectFormData{ID: id, Action: action, Form: form, Error: message}
	handler.renderArchitectPage(w, handler.architectFormPage, data, status)
}

func (handler *Handler) architectFormError(w http.ResponseWriter, id int, form architectForm, err error) {
	var validation *usecase.ValidationError
	if errors.As(err, &validation) {
		handler.showArchitectForm(w, id, form, validation.Error(), http.StatusBadRequest)
	} else {
		handler.architectError(w, err)
	}
}

func (handler *Handler) architectError(w http.ResponseWriter, err error) {
	if errors.Is(err, domain.ErrArchitectNotFound) {
		http.Error(w, "Архітектора не знайдено", http.StatusNotFound)
		return
	}
	log.Println(err)
	http.Error(w, "Не вдалося виконати операцію з архітектором", http.StatusInternalServerError)
}

func (handler *Handler) renderArchitectPage(w http.ResponseWriter, page *template.Template, data any, status int) {
	var result bytes.Buffer
	if err := page.Execute(&result, data); err != nil {
		handler.architectError(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if _, err := result.WriteTo(w); err != nil {
		log.Println("Помилка надсилання сторінки архітекторів:", err)
	}
}
