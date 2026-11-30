package usecase

import (
	"context"
	"golang_pz3/internal/domain"
)

type MonumentRepository interface {
	List(ctx context.Context) ([]domain.MonumentDetails, error)
	Options(ctx context.Context) (domain.MonumentOptions, error)
	Create(ctx context.Context, monument domain.Monument) error
	GetByID(ctx context.Context, id int) (domain.Monument, error)
	Update(ctx context.Context, monument domain.Monument) error
	Delete(ctx context.Context, id int) error
}

type DistrictRepository interface {
	List(ctx context.Context) ([]domain.District, error)
	GetByID(ctx context.Context, id int) (domain.District, error)
	Create(ctx context.Context, district domain.District) error
	Update(ctx context.Context, district domain.District) error
	Delete(ctx context.Context, id int) error
}

type StyleRepository interface {
	List(ctx context.Context) ([]domain.Style, error)
	GetByID(ctx context.Context, id int) (domain.Style, error)
	Create(ctx context.Context, style domain.Style) error
	Update(ctx context.Context, style domain.Style) error
	Delete(ctx context.Context, id int) error
}

type ArchitectRepository interface {
	List(ctx context.Context) ([]domain.Architect, error)
	GetByID(ctx context.Context, id int) (domain.Architect, error)
	Create(ctx context.Context, architect domain.Architect) error
	Update(ctx context.Context, architect domain.Architect) error
	Delete(ctx context.Context, id int) error
}

type VisitRepository interface {
	List(ctx context.Context) ([]domain.VisitDetails, error)
	GetByID(ctx context.Context, id int) (domain.Visit, error)
	Monuments(ctx context.Context) ([]domain.Lookup, error)
	Create(ctx context.Context, visit domain.Visit) error
	Update(ctx context.Context, visit domain.Visit) error
	Delete(ctx context.Context, id int) error
}

type AnalyticsRepository interface {
	Load(ctx context.Context) (domain.Analytics, error)
}
