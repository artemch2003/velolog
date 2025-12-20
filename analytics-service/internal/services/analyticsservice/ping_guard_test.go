package analyticsservice

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMethods_ReturnPingErrorWhenDepsNil(t *testing.T) {
	ctx := context.Background()
	svc := NewAnalyticsService(ctx, nil, nil, 1, 1)

	t.Run("GetDashboard", func(t *testing.T) {
		_, err := svc.GetDashboard(ctx, "ath_1", "week", "2025-01-01", "2025-01-07")
		require.ErrorContains(t, err, "dependencies are nil")
	})

	t.Run("GetMetrics", func(t *testing.T) {
		_, err := svc.GetMetrics(ctx, "ath_1", "2025-01-01", "2025-01-07")
		require.ErrorContains(t, err, "dependencies are nil")
	})

	t.Run("GetPlan", func(t *testing.T) {
		_, err := svc.GetPlan(ctx, "ath_1", "2025-01-06")
		require.ErrorContains(t, err, "dependencies are nil")
	})

	t.Run("RecomputePlan", func(t *testing.T) {
		err := svc.RecomputePlan(ctx, "ath_1", "2025-01-06")
		require.ErrorContains(t, err, "dependencies are nil")
	})

	t.Run("InternalRecompute", func(t *testing.T) {
		err := svc.InternalRecompute(ctx, "ath_1", "2025-01-01", "2025-01-07")
		require.ErrorContains(t, err, "dependencies are nil")
	})
}



