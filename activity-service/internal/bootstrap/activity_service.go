package bootstrap

import (
	"context"

	"github.com/artemch2003/activity-service/config"
	"github.com/artemch2003/activity-service/internal/kafka/producer"
	"github.com/artemch2003/activity-service/internal/redisstore"
	"github.com/artemch2003/activity-service/internal/services/activityservice"
	"github.com/artemch2003/activity-service/internal/storage/pgstorage"
)

func InitActivityService(storage *pgstorage.PGStorage, redis *redisstore.Store, prod *producer.Producer, cfg *config.Config) *activityservice.ActivityService {
	return activityservice.NewActivityService(context.Background(), storage, activityservice.NewRedisIdempotencyStore(redis), prod, cfg.ActivitySettings.IdemIngestTTLHours)
}
