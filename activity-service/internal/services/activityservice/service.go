package activityservice

import (
	"context"
	"fmt"
	"time"

	"github.com/artemch2003/activity-service/internal/kafka/producer"
	"github.com/artemch2003/activity-service/internal/storage/pgstorage"
)

type ActivityService struct {
	ctx           context.Context
	storage       Storage
	redis         IdempotencyStore
	producer      Producer
	idemIngestTTL time.Duration
}

// Storage — интерфейс слоя хранения (для mockery).
type Storage interface {
	GetActivityByID(ctx context.Context, activityID string) (*pgstorage.ActivityRow, error)
	ListActivities(ctx context.Context, athleteID string, from *time.Time, to *time.Time, typ *string, limit, offset int64) ([]pgstorage.ActivityRow, error)
	UpsertActivityAndStreams(ctx context.Context, row pgstorage.ActivityRow, streams *pgstorage.StreamsRow) error
	GetStreams(ctx context.Context, activityID string) (*pgstorage.StreamsRow, error)
	GetIngestionKey(ctx context.Context, athleteID, idempotencyKey string) (string, bool, error)
	PutIngestionKey(ctx context.Context, athleteID, idempotencyKey, activityID string) error
}

// IdempotencyStore — интерфейс идемпотентности (Redis).
type IdempotencyStore interface {
	Get(ctx context.Context, key string) (string, error)
	Set(ctx context.Context, key string, val string, ttl time.Duration) error
	SetNX(ctx context.Context, key string, val string, ttl time.Duration) (bool, error)
}

// Producer — интерфейс Kafka producer (публикация activity.upsert).
type Producer interface {
	PublishActivityUpsert(ctx context.Context, e producer.ActivityUpsertEvent) error
}

func NewActivityService(ctx context.Context, storage Storage, redis IdempotencyStore, prod Producer, idemIngestTTLHours int) *ActivityService {
	ttl := time.Duration(idemIngestTTLHours) * time.Hour
	if ttl <= 0 {
		ttl = 7 * 24 * time.Hour
	}
	return &ActivityService{
		ctx:           ctx,
		storage:       storage,
		redis:         redis,
		producer:      prod,
		idemIngestTTL: ttl,
	}
}

func (s *ActivityService) Ping() error {
	if s.storage == nil || s.redis == nil || s.producer == nil {
		return fmt.Errorf("dependencies are nil")
	}
	return nil
}
