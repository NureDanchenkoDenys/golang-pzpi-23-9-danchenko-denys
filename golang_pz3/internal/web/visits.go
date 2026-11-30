package web

import (
	"bytes"
	"errors"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"golang_pz3/internal/domain"
	"golang_pz3/internal/usecase"
)

type visitForm struct {
	MonumentID string
	VisitDate  string
	Notes      string
}

type visitFormData struct {
	ID        int
	Action    string
	Form      visitForm
	Monuments []domain.Lookup
	Error     string
}

type visitDeleteData struct {
	Visit domain.Visit
	Error string
}

func (handler *Handler) VisitListHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		http.Error(w, "Метод не підтримується", http.StatusMethodNotAllowed)
		return
	}
	visits, err := handler.visits.List(r.Context())
	if err != nil {
		handler.visitError(w, err)
		return
	}
	handler.renderVisitPage(w, handler.visitListPage, visits, http.StatusOK)
}

func (handler *Handler) VisitCreateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		w.Header().Set("Allow", "GET, POST")
		http.Error(w, "Метод не підтримується", http.StatusMethodNotAllowed)
		return
	}
	if r.Method == http.MethodGet {
		handler.showVisitForm(w, r, 0, visitForm{}, "", http.StatusOK)
		return
	}
	form, err := readVisitForm(r)
	if err != nil {
		http.Error(w, "Не вдалося прочитати форму", http.StatusBadRequest)
		return
	}
	visit, err := form.visit(0)
	if err == nil {
		err = handler.visits.Create(r.Context(), visit)
	}
	if err != nil {
		handler.visitFormError(w, r, 0, form, err)
		return
	}
	http.Redirect(w, r, "/visits", http.StatusSeeOther)
}

func (handler *Handler) VisitEditHandler(w http.ResponseWriter, r *http.Request) {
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
	visit, err := handler.visits.GetByID(r.Context(), id)
	if err != nil {
		handler.visitError(w, err)
		return
	}
	if r.Method == http.MethodGet {
		form := visitForm{MonumentID: strconv.Itoa(visit.MonumentID), VisitDate: visit.VisitDate.Format("2006-01-02")}
		if visit.Notes != nil {
			form.Notes = *visit.Notes
		}
		handler.showVisitForm(w, r, id, form, "", http.StatusOK)
		return
	}
	form, err := readVisitForm(r)
	if err != nil {
		http.Error(w, "Не вдалося прочитати форму", http.StatusBadRequest)
		return
	}
	visit, err = form.visit(id)
	if err == nil {
		err = handler.visits.Update(r.Context(), visit)
	}
	if err != nil {
		handler.visitFormError(w, r, id, form, err)
		return
	}
	http.Redirect(w, r, "/visits", http.StatusSeeOther)
}

func (handler *Handler) VisitDeleteHandler(w http.ResponseWriter, r *http.Request) {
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
	visit, err := handler.visits.GetByID(r.Context(), id)
	if err != nil {
		handler.visitError(w, err)
		return
	}
	if r.Method == http.MethodGet {
		handler.renderVisitPage(w, handler.visitDeletePage, visitDeleteData{Visit: visit}, http.StatusOK)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Не вдалося прочитати підтвердження", http.StatusBadRequest)
		return
	}
	if r.PostForm.Get("confirm") != "yes" {
		handler.renderVisitPage(w, handler.visitDeletePage,
			visitDeleteData{Visit: visit, Error: "Видалення не підтверджено."}, http.StatusBadRequest)
		return
	}
	if err := handler.visits.Delete(r.Context(), id); err != nil {
		handler.visitError(w, err)
		return
	}

	http.Redirect(w, r, "/visits", http.StatusSeeOther)
}

func readVisitForm(r *http.Request) (visitForm, error) {
	if err := r.ParseForm(); err != nil {
		return visitForm{}, err
	}
	return visitForm{
		MonumentID: strings.TrimSpace(r.PostForm.Get("monument_id")),
		VisitDate:  strings.TrimSpace(r.PostForm.Get("visit_date")),
		Notes:      strings.TrimSpace(r.PostForm.Get("notes")),
	}, nil
}

func (form visitForm) visit(id int) (domain.Visit, error) {
	visit := domain.Visit{ID: id}
	monumentID, err := strconv.Atoi(form.MonumentID)
	if err != nil {
		return visit, &usecase.ValidationError{Message: "Виберіть пам'ятку зі списку."}
	}
	date, err := time.Parse("2006-01-02", form.VisitDate)
	if err != nil || date.Format("2006-01-02") != form.VisitDate {
		return visit, &usecase.ValidationError{Message: "Укажіть коректну дату у форматі РРРР-ММ-ДД."}
	}
	visit.MonumentID = monumentID
	visit.VisitDate = date
	if form.Notes != "" {
		visit.Notes = &form.Notes
	}
	return visit, nil
}

func (handler *Handler) showVisitForm(w http.ResponseWriter, r *http.Request, id int, form visitForm, message string, status int) {
	action := "/visits/create"
	if id > 0 {
		action = "/visits/edit?id=" + strconv.Itoa(id)
	}
	monuments, err := handler.visits.Monuments(r.Context())
	if err != nil {
		handler.visitError(w, err)
		return
	}
	data := visitFormData{ID: id, Action: action, Form: form, Monuments: monuments, Error: message}
	handler.renderVisitPage(w, handler.visitFormPage, data, status)
}

func (handler *Handler) visitFormError(w http.ResponseWriter, r *http.Request, id int, form visitForm, err error) {
	var validation *usecase.ValidationError
	if errors.As(err, &validation) {
		handler.showVisitForm(w, r, id, form, validation.Error(), http.StatusBadRequest)
	} else if errors.Is(err, domain.ErrVisitMonument) {
		handler.showVisitForm(w, r, id, form, "Вибрана пам'ятка не існує.", http.StatusBadRequest)
	} else {
		handler.visitError(w, err)
	}
}

func (handler *Handler) visitError(w http.ResponseWriter, err error) {
	if errors.Is(err, domain.ErrVisitNotFound) {
		http.Error(w, "Відвідування не знайдено", http.StatusNotFound)
		return
	}
	log.Println(err)
	http.Error(w, "Не вдалося виконати операцію з відвідуванням", http.StatusInternalServerError)
}

func (handler *Handler) renderVisitPage(w http.ResponseWriter, page *template.Template, data any, status int) {
	var result bytes.Buffer
	if err := page.Execute(&result, data); err != nil {
		handler.visitError(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if _, err := result.WriteTo(w); err != nil {
		log.Println("Помилка надсилання сторінки відвідувань:", err)
	}
}
