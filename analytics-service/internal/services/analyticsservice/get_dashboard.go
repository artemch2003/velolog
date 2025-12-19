package analyticsservice

import (
	"context"
	"fmt"

	"github.com/artemch2003/analytics-service/internal/models"
)

func (s *AnalyticsService) GetDashboard(ctx context.Context, athleteID, rng, from, to string) (*models.Dashboard, error) {
	if err := s.Ping(); err != nil {
		return nil, err
	}
	if athleteID == "" {
		return nil, fmt.Errorf("athlete_id is required")
	}

	// TODO: чтение из кеша/БД + пересчёт (следующий шаг по ТЗ).
	return &models.Dashboard{
		AthleteID: athleteID,
		Range:     rng,
		From:      from,
		To:        to,
		Totals:    models.DashboardTotals{},
	}, nil
}
