package analyticsservice

import (
	"context"
	"testing"

	"github.com/artemch2003/analytics-service/internal/services/analyticsservice/mocks"
	"github.com/stretchr/testify/require"
)

func TestGetMetrics_RequiresAthleteID(t *testing.T) {
	st := mocks.NewStorage(t)
	rd := mocks.NewCache(t)
	svc := NewAnalyticsService(context.Background(), st, rd, 10, 60)

	_, err := svc.GetMetrics(context.Background(), "", "2025-01-01", "2025-01-07")
	require.Error(t, err)
}

func TestGetMetrics_OK(t *testing.T) {
	st := mocks.NewStorage(t)
	rd := mocks.NewCache(t)
	svc := NewAnalyticsService(context.Background(), st, rd, 10, 60)

	items, err := svc.GetMetrics(context.Background(), "ath_1", "2025-01-01", "2025-01-07")
	require.NoError(t, err)
	require.Len(t, items, 0)
}
