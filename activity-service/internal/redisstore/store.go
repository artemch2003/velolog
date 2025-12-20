package redisstore

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)

type Store struct {
	client *redis.Client
}

func New(addr string, db int) (*Store, error) {
	c := redis.NewClient(&redis.Options{
		Addr: addr,
		DB:   db,
	})
	if err := c.Ping(context.Background()).Err(); err != nil {
		return nil, fmt.Errorf("redis ping failed: %w", err)
	}
	return &Store{client: c}, nil
}

// NewWithClient позволяет создавать Store с уже готовым redis client.
// Удобно для unit-тестов и DI (без обязательного Ping в конструкторе).
func NewWithClient(client *redis.Client) *Store {
	return &Store{client: client}
}

func (s *Store) Close() error {
	return s.client.Close()
}

func (s *Store) Client() *redis.Client {
	return s.client
}


