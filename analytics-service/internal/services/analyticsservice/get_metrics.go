package analyticsservice

import (
	"context"
	"fmt"

	"github.com/artemch2003/analytics-service/internal/models"
)

func (s *AnalyticsService) GetMetrics(ctx context.Context, athleteID, from, to string) ([]models.Metric, error) {
	if err := s.Ping(); err != nil {
		return nil, err
	}
	if athleteID == "" {
		return nil, fmt.Errorf("athlete_id is required")
	}

	// TODO: чтение витрины метрик (следующий шаг по ТЗ).
	return []models.Metric{}, nil
}
