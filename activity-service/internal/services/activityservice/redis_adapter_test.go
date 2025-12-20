package activityservice

import (
	"context"
	"testing"
	"time"

	"github.com/artemch2003/activity-service/internal/redisstore"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

func TestRedisIdempotencyStore_MethodsCovered(t *testing.T) {
	// Нам не нужен настоящий Redis: для покрытия достаточно вызвать методы
	// и убедиться, что они возвращают ошибку при недоступном адресе быстро.
	client := redis.NewClient(&redis.Options{
		Addr:         "127.0.0.1:1", // гарантированно не слушается
		DB:           0,
		DialTimeout:  10 * time.Millisecond,
		ReadTimeout:  10 * time.Millisecond,
		WriteTimeout: 10 * time.Millisecond,
	})
	t.Cleanup(func() { _ = client.Close() })

	st := redisstore.NewWithClient(client)
	s := NewRedisIdempotencyStore(st)
	require.NotNil(t, s)

	ctx := context.Background()

	_, err := s.Get(ctx, "k")
	require.Error(t, err)

	err = s.Set(ctx, "k", "v", time.Second)
	require.Error(t, err)

	_, err = s.SetNX(ctx, "k", "v", time.Second)
	require.Error(t, err)
}


