package bootstrap

import (
	"github.com/artemch2003/analytics-service/config"
	"github.com/artemch2003/analytics-service/internal/redisstore"
	"github.com/artemch2003/analytics-service/internal/services/analyticsservice"
	processor "github.com/artemch2003/analytics-service/internal/services/processors/activity_upsert_processor"
)

func InitActivityUpsertProcessor(svc *analyticsservice.AnalyticsService, redis *redisstore.Store, cfg *config.Config) *processor.ActivityUpsertProcessor {
	return processor.NewActivityUpsertProcessor(svc, redis, cfg.AnalyticsSettings.IdemEventTTLHours)
}
