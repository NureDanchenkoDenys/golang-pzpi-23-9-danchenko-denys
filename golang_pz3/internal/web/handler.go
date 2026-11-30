package web

import (
	"fmt"
	"golang_pz3/internal/usecase"
	"html/template"
	"path/filepath"
)

type Handler struct {
	monuments           *usecase.MonumentService
	districts           *usecase.DistrictService
	styles              *usecase.StyleService
	architects          *usecase.ArchitectService
	visits              *usecase.VisitService
	analytics           *usecase.AnalyticsService
	page                *template.Template
	createPage          *template.Template
	editPage            *template.Template
	deletePage          *template.Template
	districtListPage    *template.Template
	districtFormPage    *template.Template
	districtDeletePage  *template.Template
	styleListPage       *template.Template
	styleFormPage       *template.Template
	styleDeletePage     *template.Template
	architectListPage   *template.Template
	architectFormPage   *template.Template
	architectDeletePage *template.Template
	visitListPage       *template.Template
	visitFormPage       *template.Template
	visitDeletePage     *template.Template
	analyticsPage       *template.Template
}

func NewHandler(monuments *usecase.MonumentService, districts *usecase.DistrictService, styles *usecase.StyleService, architects *usecase.ArchitectService, visits *usecase.VisitService, analytics *usecase.AnalyticsService, templatePath string) (*Handler, error) {
	page, err := template.ParseFiles(templatePath)
	if err != nil {
		return nil, fmt.Errorf("завантаження шаблону: %w", err)
	}
	createPage, err := template.ParseFiles(filepath.Join(filepath.Dir(templatePath), "create.html"))
	if err != nil {
		return nil, fmt.Errorf("завантаження форми: %w", err)
	}
	editPage, err := template.ParseFiles(filepath.Join(filepath.Dir(templatePath), "edit.html"))
	if err != nil {
		return nil, fmt.Errorf("завантаження форми редагування: %w", err)
	}
	deletePage, err := template.ParseFiles(filepath.Join(filepath.Dir(templatePath), "delete.html"))
	if err != nil {
		return nil, fmt.Errorf("завантаження підтвердження видалення: %w", err)
	}
	districtListPage, err := template.ParseFiles(filepath.Join(filepath.Dir(templatePath), "district_list.html"))
	if err != nil {
		return nil, fmt.Errorf("завантаження списку районів: %w", err)
	}
	districtFormPage, err := template.ParseFiles(filepath.Join(filepath.Dir(templatePath), "district_form.html"))
	if err != nil {
		return nil, fmt.Errorf("завантаження форми району: %w", err)
	}
	districtDeletePage, err := template.ParseFiles(filepath.Join(filepath.Dir(templatePath), "district_delete.html"))
	if err != nil {
		return nil, fmt.Errorf("завантаження підтвердження видалення району: %w", err)
	}
	styleListPage, err := template.ParseFiles(filepath.Join(filepath.Dir(templatePath), "style_list.html"))
	if err != nil {
		return nil, fmt.Errorf("завантаження списку стилів: %w", err)
	}
	styleFormPage, err := template.ParseFiles(filepath.Join(filepath.Dir(templatePath), "style_form.html"))
	if err != nil {
		return nil, fmt.Errorf("завантаження форми стилю: %w", err)
	}
	styleDeletePage, err := template.ParseFiles(filepath.Join(filepath.Dir(templatePath), "style_delete.html"))
	if err != nil {
		return nil, fmt.Errorf("завантаження підтвердження видалення стилю: %w", err)
	}
	architectListPage, err := template.ParseFiles(filepath.Join(filepath.Dir(templatePath), "architect_list.html"))
	if err != nil {
		return nil, fmt.Errorf("завантаження списку архітекторів: %w", err)
	}
	architectFormPage, err := template.ParseFiles(filepath.Join(filepath.Dir(templatePath), "architect_form.html"))
	if err != nil {
		return nil, fmt.Errorf("завантаження форми архітектора: %w", err)
	}
	architectDeletePage, err := template.ParseFiles(filepath.Join(filepath.Dir(templatePath), "architect_delete.html"))
	if err != nil {
		return nil, fmt.Errorf("завантаження підтвердження видалення архітектора: %w", err)
	}
	visitListPage, err := template.ParseFiles(filepath.Join(filepath.Dir(templatePath), "visit_list.html"))
	if err != nil {
		return nil, fmt.Errorf("завантаження списку відвідувань: %w", err)
	}
	visitFormPage, err := template.ParseFiles(filepath.Join(filepath.Dir(templatePath), "visit_form.html"))
	if err != nil {
		return nil, fmt.Errorf("завантаження форми відвідування: %w", err)
	}
	visitDeletePage, err := template.ParseFiles(filepath.Join(filepath.Dir(templatePath), "visit_delete.html"))
	if err != nil {
		return nil, fmt.Errorf("завантаження підтвердження видалення відвідування: %w", err)
	}

	analyticsPage, err := template.ParseFiles(filepath.Join(filepath.Dir(templatePath), "analytics.html"))
	if err != nil {
		return nil, fmt.Errorf("завантаження аналітики: %w", err)
	}
	return &Handler{
		monuments: monuments, districts: districts, styles: styles, architects: architects, visits: visits, analytics: analytics,
		page: page, createPage: createPage, editPage: editPage, deletePage: deletePage,
		districtListPage: districtListPage, districtFormPage: districtFormPage,
		districtDeletePage: districtDeletePage,
		styleListPage:      styleListPage, styleFormPage: styleFormPage, styleDeletePage: styleDeletePage,
		architectListPage: architectListPage, architectFormPage: architectFormPage, architectDeletePage: architectDeletePage,
		visitListPage: visitListPage, visitFormPage: visitFormPage, visitDeletePage: visitDeletePage,
		analyticsPage: analyticsPage,
	}, nil
}
