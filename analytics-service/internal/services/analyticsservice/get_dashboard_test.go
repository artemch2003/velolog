package analyticsservice

import (
	"context"
	"testing"

	"github.com/artemch2003/analytics-service/internal/services/analyticsservice/mocks"
	"github.com/stretchr/testify/require"
)

func TestGetDashboard_RequiresAthleteID(t *testing.T) {
	st := mocks.NewStorage(t)
	rd := mocks.NewCache(t)
	svc := NewAnalyticsService(context.Background(), st, rd, 10, 60)

	_, err := svc.GetDashboard(context.Background(), "", "week", "", "")
	require.Error(t, err)
}

func TestGetDashboard_OK(t *testing.T) {
	st := mocks.NewStorage(t)
	rd := mocks.NewCache(t)
	svc := NewAnalyticsService(context.Background(), st, rd, 10, 60)

	out, err := svc.GetDashboard(context.Background(), "ath_1", "week", "2025-01-01", "2025-01-07")
	require.NoError(t, err)
	require.Equal(t, "ath_1", out.AthleteID)
	require.Equal(t, "week", out.Range)
	require.Equal(t, "2025-01-01", out.From)
	require.Equal(t, "2025-01-07", out.To)
}
