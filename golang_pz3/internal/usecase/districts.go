package usecase

import (
	"context"
	"strings"
	"unicode/utf8"

	"golang_pz3/internal/domain"
)

type DistrictService struct {
	repository DistrictRepository
}

func NewDistrictService(repository DistrictRepository) *DistrictService {
	return &DistrictService{repository: repository}
}

func (service *DistrictService) List(ctx context.Context) ([]domain.District, error) {
	return service.repository.List(ctx)
}

func (service *DistrictService) GetByID(ctx context.Context, id int) (domain.District, error) {
	if id < 1 {
		return domain.District{}, domain.ErrDistrictNotFound
	}
	return service.repository.GetByID(ctx, id)
}

func (service *DistrictService) Create(ctx context.Context, district domain.District) error {
	if err := validateDistrict(&district); err != nil {
		return err
	}
	return service.repository.Create(ctx, district)
}

func (service *DistrictService) Update(ctx context.Context, district domain.District) error {
	if district.ID < 1 {
		return domain.ErrDistrictNotFound
	}
	if err := validateDistrict(&district); err != nil {
		return err
	}
	return service.repository.Update(ctx, district)
}

func (service *DistrictService) Delete(ctx context.Context, id int) error {
	if id < 1 {
		return domain.ErrDistrictNotFound
	}
	return service.repository.Delete(ctx, id)
}

func validateDistrict(district *domain.District) error {
	district.Name = strings.TrimSpace(district.Name)
	if district.Name == "" {
		return &ValidationError{"Назва району обов'язкова."}
	}
	if utf8.RuneCountInString(district.Name) > 100 {
		return &ValidationError{"Назва району має містити до 100 символів."}
	}
	if district.Description != nil {
		text := strings.TrimSpace(*district.Description)
		if len(text) > 65535 {
			return &ValidationError{"Опис перевищує місткість поля TEXT: 65535 байтів."}
		}
		district.Description = nil
		if text != "" {
			district.Description = &text
		}
	}
	return nil
}
