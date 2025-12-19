package analyticsservice

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type AnalyticsService struct {
	ctx               context.Context
	storage           Storage
	redis             Cache
	dashboardCacheTTL time.Duration
	planCacheTTL      time.Duration
}

// Storage — интерфейс слоя хранения (для mockery).
// Пока используется только для проверки зависимостей, реализацию витрин добьём по ТЗ.
type Storage interface {
	Close()
}

// Cache — интерфейс Redis-кеша (для mockery).
type Cache interface {
	Close() error
	Client() *redis.Client
}

func NewAnalyticsService(ctx context.Context, storage Storage, redis Cache, dashboardTTLMin int, planTTLMin int) *AnalyticsService {
	dTTL := time.Duration(dashboardTTLMin) * time.Minute
	if dTTL <= 0 {
		dTTL = 10 * time.Minute
	}
	pTTL := time.Duration(planTTLMin) * time.Minute
	if pTTL <= 0 {
		pTTL = 60 * time.Minute
	}
	return &AnalyticsService{
		ctx:               ctx,
		storage:           storage,
		redis:             redis,
		dashboardCacheTTL: dTTL,
		planCacheTTL:      pTTL,
	}
}

func (s *AnalyticsService) Ping() error {
	if s.storage == nil || s.redis == nil {
		return fmt.Errorf("dependencies are nil")
	}
	return nil
}

// NOTE: бизнес-методы разнесены по отдельным файлам (как в students).
