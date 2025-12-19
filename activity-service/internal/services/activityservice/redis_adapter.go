package activityservice

import (
	"context"
	"time"

	"github.com/artemch2003/activity-service/internal/redisstore"
	"github.com/redis/go-redis/v9"
)

type RedisIdempotencyStore struct {
	r *redisstore.Store
}

func NewRedisIdempotencyStore(r *redisstore.Store) *RedisIdempotencyStore {
	return &RedisIdempotencyStore{r: r}
}

func (s *RedisIdempotencyStore) Get(ctx context.Context, key string) (string, error) {
	return s.r.Client().Get(ctx, key).Result()
}

func (s *RedisIdempotencyStore) Set(ctx context.Context, key string, val string, ttl time.Duration) error {
	return s.r.Client().Set(ctx, key, val, ttl).Err()
}

func (s *RedisIdempotencyStore) SetNX(ctx context.Context, key string, val string, ttl time.Duration) (bool, error) {
	return s.r.Client().SetNX(ctx, key, val, ttl).Result()
}

var _ IdempotencyStore = (*RedisIdempotencyStore)(nil)
var _ = redis.Nil
