package usecase

import (
	"context"
	"golang_pz3/internal/domain"
	"strings"
	"time"
	"unicode/utf8"
)

type MonumentService struct {
	repository MonumentRepository
}

func NewMonumentService(repository MonumentRepository) *MonumentService {
	return &MonumentService{repository: repository}
}

func (service *MonumentService) List(ctx context.Context) ([]domain.MonumentDetails, error) {
	return service.repository.List(ctx)
}

type ValidationError struct {
	Message string
}

func (err *ValidationError) Error() string {
	return err.Message
}

func (service *MonumentService) Options(ctx context.Context) (domain.MonumentOptions, error) {
	return service.repository.Options(ctx)
}

func (service *MonumentService) Create(ctx context.Context, monument domain.Monument) error {
	if err := service.validate(ctx, &monument); err != nil {
		return err
	}
	return service.repository.Create(ctx, monument)
}

func (service *MonumentService) GetByID(ctx context.Context, id int) (domain.Monument, error) {
	if id < 1 {
		return domain.Monument{}, domain.ErrMonumentNotFound
	}
	return service.repository.GetByID(ctx, id)
}

func (service *MonumentService) Update(ctx context.Context, monument domain.Monument) error {
	if monument.ID < 1 {
		return domain.ErrMonumentNotFound
	}
	if err := service.validate(ctx, &monument); err != nil {
		return err
	}
	return service.repository.Update(ctx, monument)
}

func (service *MonumentService) validate(ctx context.Context, monument *domain.Monument) error {
	monument.Name = strings.TrimSpace(monument.Name)
	monument.Address = strings.TrimSpace(monument.Address)
	if monument.Name == "" || monument.Address == "" {
		return &ValidationError{"Назва та адреса обов'язкові."}
	}
	if utf8.RuneCountInString(monument.Name) > 150 || utf8.RuneCountInString(monument.Address) > 200 {
		return &ValidationError{"Назва має містити до 150 символів, адреса – до 200."}
	}
	if monument.BuiltYear != nil && (*monument.BuiltYear < 1 || *monument.BuiltYear > time.Now().Year()) {
		return &ValidationError{"Рік має бути від 1 до поточного року або залишатися порожнім."}
	}
	if monument.Description != nil {
		text := strings.TrimSpace(*monument.Description)
		if len(text) > 65535 {
			return &ValidationError{"Опис перевищує місткість поля TEXT: 65535 байтів."}
		}
		monument.Description = nil
		if text != "" {
			monument.Description = &text
		}
	}
	options, err := service.repository.Options(ctx)
	if err != nil {
		return err
	}
	if !containsID(options.Districts, monument.DistrictID) ||
		!containsID(options.Styles, monument.StyleID) ||
		!containsID(options.Architects, monument.ArchitectID) {
		return &ValidationError{"Виберіть наявні район, стиль та архітектора."}
	}
	return nil
}

func containsID(items []domain.Lookup, id int) bool {
	for _, item := range items {
		if item.ID == id && id > 0 {
			return true
		}
	}
	return false
}

func (service *MonumentService) Delete(ctx context.Context, id int) error {
	if id < 1 {
		return domain.ErrMonumentNotFound
	}
	return service.repository.Delete(ctx, id)
}
