package usecase

import (
	"context"

	"golang_pz3/internal/domain"
)

type AnalyticsService struct {
	repository AnalyticsRepository
}

func NewAnalyticsService(repository AnalyticsRepository) *AnalyticsService {
	return &AnalyticsService{repository: repository}
}

func (service *AnalyticsService) Report(ctx context.Context) (domain.Analytics, error) {
	report, err := service.repository.Load(ctx)
	if err != nil {
		return domain.Analytics{}, err
	}
	if len(report.Ranking) == 0 {
		return report, nil
	}
	maximum := report.Ranking[0].Count
	minimum := maximum
	for _, item := range report.Ranking {
		if item.Count > maximum {
			maximum = item.Count
		}
		if item.Count < minimum {
			minimum = item.Count
		}
	}
	for _, item := range report.Ranking {
		if item.Count == maximum {
			report.MostVisited = append(report.MostVisited, item)
		}
		if item.Count == minimum {
			report.LeastVisited = append(report.LeastVisited, item)
		}
	}
	return report, nil
}
