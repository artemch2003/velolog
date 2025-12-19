package analyticsservice

import (
	"context"
	"fmt"
)

func (s *AnalyticsService) RecomputePlan(ctx context.Context, athleteID, weekStart string) error {
	if err := s.Ping(); err != nil {
		return err
	}
	if athleteID == "" {
		return fmt.Errorf("athlete_id is required")
	}

	// TODO: пересчёт плана (следующий шаг по ТЗ).
	return nil
}

func (s *AnalyticsService) InternalRecompute(ctx context.Context, athleteID, from, to string) error {
	if err := s.Ping(); err != nil {
		return err
	}
	if athleteID == "" {
		return fmt.Errorf("athlete_id is required")
	}

	// TODO: массовый пересчёт витрин (следующий шаг по ТЗ).
	return nil
}


