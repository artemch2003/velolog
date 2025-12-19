package analyticsservice

import (
	"context"
	"testing"

	"github.com/artemch2003/analytics-service/internal/services/analyticsservice/mocks"
	"github.com/stretchr/testify/require"
)

func TestRecomputePlan_RequiresAthleteID(t *testing.T) {
	st := mocks.NewStorage(t)
	rd := mocks.NewCache(t)
	svc := NewAnalyticsService(context.Background(), st, rd, 10, 60)

	require.Error(t, svc.RecomputePlan(context.Background(), "", "2025-01-06"))
}

func TestRecomputePlan_OK(t *testing.T) {
	st := mocks.NewStorage(t)
	rd := mocks.NewCache(t)
	svc := NewAnalyticsService(context.Background(), st, rd, 10, 60)

	require.NoError(t, svc.RecomputePlan(context.Background(), "ath_1", "2025-01-06"))
}

func TestInternalRecompute_RequiresAthleteID(t *testing.T) {
	st := mocks.NewStorage(t)
	rd := mocks.NewCache(t)
	svc := NewAnalyticsService(context.Background(), st, rd, 10, 60)

	require.Error(t, svc.InternalRecompute(context.Background(), "", "2025-01-01", "2025-01-07"))
}

func TestInternalRecompute_OK(t *testing.T) {
	st := mocks.NewStorage(t)
	rd := mocks.NewCache(t)
	svc := NewAnalyticsService(context.Background(), st, rd, 10, 60)

	require.NoError(t, svc.InternalRecompute(context.Background(), "ath_1", "2025-01-01", "2025-01-07"))
}
