package activityservice

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/artemch2003/activity-service/internal/kafka/producer"
	"github.com/artemch2003/activity-service/internal/models"
	"github.com/artemch2003/activity-service/internal/storage/pgstorage"
	"github.com/redis/go-redis/v9"
)

func (s *ActivityService) UpsertActivity(ctx context.Context, in models.UpsertActivityInput) (string, error) {
	if err := s.Ping(); err != nil {
		return "", err
	}

	act, streams, startTime, err := s.validateUpsert(in)
	if err != nil {
		return "", err
	}

	// Идемпотентность: idem:ingest:{athlete_id}:{idempotency_key} -> activity_id
	if act.IdempotencyKey != "" {
		key := fmt.Sprintf("idem:ingest:%s:%s", act.AthleteID, act.IdempotencyKey)
		existing, err := s.redis.Get(ctx, key)
		if err == nil && existing != "" {
			return existing, nil
		}
		if err != nil && err != redis.Nil {
			return "", fmt.Errorf("redis get idempotency: %w", err)
		}

		activityID, ok, err := s.storage.GetIngestionKey(ctx, act.AthleteID, act.IdempotencyKey)
		if err != nil {
			return "", err
		}
		if ok {
			_ = s.redis.Set(ctx, key, activityID, s.idemIngestTTL)
			return activityID, nil
		}
	}

	typ := string(act.Type)
	if typ == "" {
		return "", fmt.Errorf("unsupported type")
	}

	payload, err := json.Marshal(act)
	if err != nil {
		return "", fmt.Errorf("marshal activity payload: %w", err)
	}

	var streamsRow *pgstorage.StreamsRow
	if streams != nil {
		stPayload, err := marshalStreamsJSON(streams)
		if err != nil {
			return "", err
		}
		streamsRow = &pgstorage.StreamsRow{
			ActivityID:  act.ActivityID,
			SamplingSec: streams.SamplingSec,
			StreamsJSON: stPayload,
		}
	}

	if err := s.storage.UpsertActivityAndStreams(ctx, pgstorage.ActivityRow{
		ActivityID: act.ActivityID,
		AthleteID:  act.AthleteID,
		Type:       typ,
		StartTime:  startTime,
		Payload:    payload,
	}, streamsRow); err != nil {
		return "", err
	}

	if act.IdempotencyKey != "" {
		if err := s.storage.PutIngestionKey(ctx, act.AthleteID, act.IdempotencyKey, act.ActivityID); err != nil {
			return "", err
		}
		key := fmt.Sprintf("idem:ingest:%s:%s", act.AthleteID, act.IdempotencyKey)
		_ = s.redis.Set(ctx, key, act.ActivityID, s.idemIngestTTL)
	}

	// Публикуем событие после успешной записи в БД.
	eventID := newEventID()
	if err := s.producer.PublishActivityUpsert(ctx, producer.ActivityUpsertEvent{
		EventID:    eventID,
		EventType:  "activity.upsert",
		AthleteID:  act.AthleteID,
		ActivityID: act.ActivityID,
		Version:    1,
	}); err != nil {
		return "", fmt.Errorf("publish kafka event: %w", err)
	}

	return act.ActivityID, nil
}
