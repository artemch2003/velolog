package analyticsservice

import (
	"context"
	"testing"
	"time"

	"github.com/artemch2003/analytics-service/internal/services/analyticsservice/mocks"
	"github.com/stretchr/testify/require"
)

func TestNewAnalyticsService_DefaultTTLs(t *testing.T) {
	st := mocks.NewStorage(t)
	rd := mocks.NewCache(t)

	svc := NewAnalyticsService(context.Background(), st, rd, 0, -1)

	require.Equal(t, 10*time.Minute, svc.dashboardCacheTTL)
	require.Equal(t, 60*time.Minute, svc.planCacheTTL)
	require.NoError(t, svc.Ping())
}

func TestPing_NilDeps(t *testing.T) {
	svc := NewAnalyticsService(context.Background(), nil, nil, 1, 1)
	require.Error(t, svc.Ping())
}
