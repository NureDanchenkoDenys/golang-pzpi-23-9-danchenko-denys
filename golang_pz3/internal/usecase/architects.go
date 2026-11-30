package usecase

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"golang_pz3/internal/domain"
)

type ArchitectService struct {
	repository ArchitectRepository
}

func NewArchitectService(repository ArchitectRepository) *ArchitectService {
	return &ArchitectService{repository: repository}
}

func (service *ArchitectService) List(ctx context.Context) ([]domain.Architect, error) {
	return service.repository.List(ctx)
}

func (service *ArchitectService) GetByID(ctx context.Context, id int) (domain.Architect, error) {
	if id < 1 {
		return domain.Architect{}, domain.ErrArchitectNotFound
	}
	return service.repository.GetByID(ctx, id)
}

func (service *ArchitectService) Create(ctx context.Context, architect domain.Architect) error {
	if err := validateArchitect(&architect); err != nil {
		return err
	}
	return service.repository.Create(ctx, architect)
}

func (service *ArchitectService) Update(ctx context.Context, architect domain.Architect) error {
	if architect.ID < 1 {
		return domain.ErrArchitectNotFound
	}
	if err := validateArchitect(&architect); err != nil {
		return err
	}
	return service.repository.Update(ctx, architect)
}

func (service *ArchitectService) Delete(ctx context.Context, id int) error {
	if id < 1 {
		return domain.ErrArchitectNotFound
	}
	return service.repository.Delete(ctx, id)
}

func validateArchitect(architect *domain.Architect) error {
	architect.FullName = strings.TrimSpace(architect.FullName)
	if architect.FullName == "" {
		return &ValidationError{"ПІБ архітектора обов'язковий."}
	}
	if utf8.RuneCountInString(architect.FullName) > 150 {
		return &ValidationError{"ПІБ архітектора має містити до 150 символів."}
	}
	if architect.BirthYear != nil && (*architect.BirthYear < 1 || *architect.BirthYear > time.Now().Year()) {
		return &ValidationError{"Рік народження має бути від 1 до поточного року або залишатися порожнім."}
	}
	if architect.Biography != nil {
		text := strings.TrimSpace(*architect.Biography)
		if len(text) > 65535 {
			return &ValidationError{"Біографія перевищує місткість поля TEXT: 65535 байтів."}
		}
		architect.Biography = nil
		if text != "" {
			architect.Biography = &text
		}
	}
	return nil
}
