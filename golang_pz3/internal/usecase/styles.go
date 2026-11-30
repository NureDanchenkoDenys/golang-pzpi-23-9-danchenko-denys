package usecase

import (
	"context"
	"strings"
	"unicode/utf8"

	"golang_pz3/internal/domain"
)

type StyleService struct {
	repository StyleRepository
}

func NewStyleService(repository StyleRepository) *StyleService {
	return &StyleService{repository: repository}
}

func (service *StyleService) List(ctx context.Context) ([]domain.Style, error) {
	return service.repository.List(ctx)
}

func (service *StyleService) GetByID(ctx context.Context, id int) (domain.Style, error) {
	if id < 1 {
		return domain.Style{}, domain.ErrStyleNotFound
	}
	return service.repository.GetByID(ctx, id)
}

func (service *StyleService) Create(ctx context.Context, style domain.Style) error {
	if err := validateStyle(&style); err != nil {
		return err
	}
	return service.repository.Create(ctx, style)
}

func (service *StyleService) Update(ctx context.Context, style domain.Style) error {
	if style.ID < 1 {
		return domain.ErrStyleNotFound
	}
	if err := validateStyle(&style); err != nil {
		return err
	}
	return service.repository.Update(ctx, style)
}

func (service *StyleService) Delete(ctx context.Context, id int) error {
	if id < 1 {
		return domain.ErrStyleNotFound
	}
	return service.repository.Delete(ctx, id)
}

func validateStyle(style *domain.Style) error {
	style.Name = strings.TrimSpace(style.Name)
	if style.Name == "" {
		return &ValidationError{"Назва стилю обов'язкова."}
	}
	if utf8.RuneCountInString(style.Name) > 100 {
		return &ValidationError{"Назва стилю має містити до 100 символів."}
	}
	if style.Description != nil {
		text := strings.TrimSpace(*style.Description)
		if len(text) > 65535 {
			return &ValidationError{"Опис перевищує місткість поля TEXT: 65535 байтів."}
		}
		style.Description = nil
		if text != "" {
			style.Description = &text
		}
	}
	return nil
}
