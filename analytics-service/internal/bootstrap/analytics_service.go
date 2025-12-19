package bootstrap

import (
	"context"

	"github.com/artemch2003/analytics-service/config"
	"github.com/artemch2003/analytics-service/internal/redisstore"
	"github.com/artemch2003/analytics-service/internal/services/analyticsservice"
	"github.com/artemch2003/analytics-service/internal/storage/pgstorage"
)

func InitAnalyticsService(storage *pgstorage.PGStorage, redis *redisstore.Store, cfg *config.Config) *analyticsservice.AnalyticsService {
	return analyticsservice.NewAnalyticsService(context.Background(), storage, redis, cfg.AnalyticsSettings.DashboardCacheTTLMin, cfg.AnalyticsSettings.PlanCacheTTLMin)
}
