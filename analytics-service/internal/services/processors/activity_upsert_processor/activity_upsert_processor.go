package activity_upsert_processor

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/artemch2003/analytics-service/internal/redisstore"
	"github.com/artemch2003/analytics-service/internal/services/analyticsservice"
	"github.com/redis/go-redis/v9"
)

type ActivityUpsertProcessor struct {
	svc          *analyticsservice.AnalyticsService
	redis        *redisstore.Store
	idemEventTTL time.Duration
}

func NewActivityUpsertProcessor(svc *analyticsservice.AnalyticsService, redisStore *redisstore.Store, idemEventTTLHours int) *ActivityUpsertProcessor {
	ttl := time.Duration(idemEventTTLHours) * time.Hour
	if ttl <= 0 {
		ttl = 7 * 24 * time.Hour
	}
	return &ActivityUpsertProcessor{
		svc:          svc,
		redis:        redisStore,
		idemEventTTL: ttl,
	}
}

type ActivityUpsertEvent struct {
	EventID    string `json:"event_id"`
	EventType  string `json:"event_type"`
	TS         string `json:"ts"`
	AthleteID  string `json:"athlete_id"`
	ActivityID string `json:"activity_id"`
	Version    int64  `json:"version"`
}

func (p *ActivityUpsertProcessor) Handle(ctx context.Context, payload []byte) error {
	if err := p.svc.Ping(); err != nil {
		return err
	}

	var e ActivityUpsertEvent
	if err := json.Unmarshal(payload, &e); err != nil {
		return fmt.Errorf("invalid json: %w", err)
	}
	if e.EventID == "" {
		return fmt.Errorf("event_id is empty")
	}

	key := fmt.Sprintf("idem:event:%s", e.EventID)
	ok, err := p.redis.Client().SetNX(ctx, key, "1", p.idemEventTTL).Result()
	if err != nil && err != redis.Nil {
		return fmt.Errorf("redis setnx: %w", err)
	}
	if !ok {
		// уже обработано
		return nil
	}

	// Полный пересчёт витрин добьём в следующем шаге; сейчас это каркас.
	return nil
}
