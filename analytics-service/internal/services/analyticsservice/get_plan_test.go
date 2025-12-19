package analyticsservice

import (
	"context"
	"testing"
	"time"

	"github.com/artemch2003/analytics-service/internal/services/analyticsservice/mocks"
	"github.com/stretchr/testify/require"
)

func TestGetPlan_RequiresAthleteID(t *testing.T) {
	st := mocks.NewStorage(t)
	rd := mocks.NewCache(t)
	svc := NewAnalyticsService(context.Background(), st, rd, 10, 60)

	_, err := svc.GetPlan(context.Background(), "", "2025-01-06")
	require.Error(t, err)
}

func TestGetPlan_DefaultWeekStart(t *testing.T) {
	st := mocks.NewStorage(t)
	rd := mocks.NewCache(t)
	svc := NewAnalyticsService(context.Background(), st, rd, 10, 60)

	now := time.Now().UTC().Format("2006-01-02")

	plan, err := svc.GetPlan(context.Background(), "ath_1", "")
	require.NoError(t, err)
	require.Equal(t, "ath_1", plan.AthleteID)
	require.Equal(t, now, plan.WeekStart)
}
