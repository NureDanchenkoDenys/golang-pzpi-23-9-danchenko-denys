package usecase

import (
	"context"
	"strings"

	"golang_pz3/internal/domain"
)

type VisitService struct {
	repository VisitRepository
}

func NewVisitService(repository VisitRepository) *VisitService {
	return &VisitService{repository: repository}
}

func (service *VisitService) List(ctx context.Context) ([]domain.VisitDetails, error) {
	return service.repository.List(ctx)
}

func (service *VisitService) GetByID(ctx context.Context, id int) (domain.Visit, error) {
	if id < 1 {
		return domain.Visit{}, domain.ErrVisitNotFound
	}
	return service.repository.GetByID(ctx, id)
}

func (service *VisitService) Monuments(ctx context.Context) ([]domain.Lookup, error) {
	return service.repository.Monuments(ctx)
}

func (service *VisitService) Create(ctx context.Context, visit domain.Visit) error {
	if err := service.validate(ctx, &visit); err != nil {
		return err
	}
	return service.repository.Create(ctx, visit)
}

func (service *VisitService) Update(ctx context.Context, visit domain.Visit) error {
	if visit.ID < 1 {
		return domain.ErrVisitNotFound
	}
	if err := service.validate(ctx, &visit); err != nil {
		return err
	}
	return service.repository.Update(ctx, visit)
}

func (service *VisitService) Delete(ctx context.Context, id int) error {
	if id < 1 {
		return domain.ErrVisitNotFound
	}
	return service.repository.Delete(ctx, id)
}

func (service *VisitService) validate(ctx context.Context, visit *domain.Visit) error {
	if visit.VisitDate.IsZero() || visit.VisitDate.Year() < 1000 || visit.VisitDate.Year() > 9999 {
		return &ValidationError{"Потрібна дата з роком від 1000 до 9999."}
	}
	if visit.Notes != nil {
		text := strings.TrimSpace(*visit.Notes)
		if len(text) > 65535 {
			return &ValidationError{"Примітка перевищує місткість поля TEXT: 65535 байтів."}
		}
		visit.Notes = nil
		if text != "" {
			visit.Notes = &text
		}
	}
	monuments, err := service.repository.Monuments(ctx)
	if err != nil {
		return err
	}
	if !containsID(monuments, visit.MonumentID) {
		return &ValidationError{"Виберіть наявну пам'ятку."}
	}
	return nil
}
