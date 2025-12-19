package analyticsservice

import (
	"context"
	"fmt"
	"time"

	"github.com/artemch2003/analytics-service/internal/models"
)

func (s *AnalyticsService) GetPlan(ctx context.Context, athleteID, weekStart string) (*models.Plan, error) {
	if err := s.Ping(); err != nil {
		return nil, err
	}
	if athleteID == "" {
		return nil, fmt.Errorf("athlete_id is required")
	}

	if weekStart == "" {
		weekStart = time.Now().UTC().Format("2006-01-02")
	}

	// TODO: чтение/генерация плана (следующий шаг по ТЗ).
	return &models.Plan{
		AthleteID: athleteID,
		WeekStart: weekStart,
		Items:     []models.PlanItem{},
	}, nil
}
