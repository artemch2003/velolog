package pgstorage

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

var ErrNotFound = errors.New("not found")

type ActivityRow struct {
	ActivityID string
	AthleteID  string
	Type       string
	StartTime  time.Time
	Payload    json.RawMessage
}

type StreamsRow struct {
	ActivityID   string
	SamplingSec  int64
	StreamsJSON  json.RawMessage
}

func (s *PGStorage) GetActivityByID(ctx context.Context, activityID string) (*ActivityRow, error) {
	const q = `
SELECT activity_id, athlete_id, type, start_time, payload_json
FROM activities
WHERE activity_id = $1
`
	var r ActivityRow
	err := s.db.QueryRow(ctx, q, activityID).Scan(&r.ActivityID, &r.AthleteID, &r.Type, &r.StartTime, &r.Payload)
	if err != nil {
		if isNoRows(err) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("query activity: %w", err)
	}
	return &r, nil
}

func (s *PGStorage) ListActivities(ctx context.Context, athleteID string, from *time.Time, to *time.Time, typ *string, limit, offset int64) ([]ActivityRow, error) {
	// Простой вариант: собираем WHERE динамически (учебно).
	q := `
SELECT activity_id, athlete_id, type, start_time, payload_json
FROM activities
WHERE athlete_id = $1
`
	args := []any{athleteID}
	argN := 2

	if from != nil {
		q += fmt.Sprintf(" AND start_time >= $%d", argN)
		args = append(args, *from)
		argN++
	}
	if to != nil {
		q += fmt.Sprintf(" AND start_time <= $%d", argN)
		args = append(args, *to)
		argN++
	}
	if typ != nil && *typ != "" {
		q += fmt.Sprintf(" AND type = $%d", argN)
		args = append(args, *typ)
		argN++
	}

	q += " ORDER BY start_time DESC"
	if limit > 0 {
		q += fmt.Sprintf(" LIMIT $%d", argN)
		args = append(args, limit)
		argN++
	}
	if offset > 0 {
		q += fmt.Sprintf(" OFFSET $%d", argN)
		args = append(args, offset)
		argN++
	}

	rows, err := s.db.Query(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("query list activities: %w", err)
	}
	defer rows.Close()

	var out []ActivityRow
	for rows.Next() {
		var r ActivityRow
		if err := rows.Scan(&r.ActivityID, &r.AthleteID, &r.Type, &r.StartTime, &r.Payload); err != nil {
			return nil, fmt.Errorf("scan activity: %w", err)
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *PGStorage) UpsertActivityAndStreams(ctx context.Context, row ActivityRow, streams *StreamsRow) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	const upsertAct = `
INSERT INTO activities (activity_id, athlete_id, type, start_time, payload_json, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, now(), now())
ON CONFLICT (activity_id) DO UPDATE SET
  athlete_id = EXCLUDED.athlete_id,
  type = EXCLUDED.type,
  start_time = EXCLUDED.start_time,
  payload_json = EXCLUDED.payload_json,
  updated_at = now()
`
	if _, err := tx.Exec(ctx, upsertAct, row.ActivityID, row.AthleteID, row.Type, row.StartTime, row.Payload); err != nil {
		return fmt.Errorf("upsert activities: %w", err)
	}

	if streams != nil {
		const upsertStreams = `
INSERT INTO activity_streams (activity_id, sampling_sec, streams_json, created_at, updated_at)
VALUES ($1, $2, $3, now(), now())
ON CONFLICT (activity_id) DO UPDATE SET
  sampling_sec = EXCLUDED.sampling_sec,
  streams_json = EXCLUDED.streams_json,
  updated_at = now()
`
		if _, err := tx.Exec(ctx, upsertStreams, streams.ActivityID, streams.SamplingSec, streams.StreamsJSON); err != nil {
			return fmt.Errorf("upsert activity_streams: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}
	return nil
}

func (s *PGStorage) GetStreams(ctx context.Context, activityID string) (*StreamsRow, error) {
	const q = `
SELECT activity_id, sampling_sec, streams_json
FROM activity_streams
WHERE activity_id = $1
`
	var r StreamsRow
	err := s.db.QueryRow(ctx, q, activityID).Scan(&r.ActivityID, &r.SamplingSec, &r.StreamsJSON)
	if err != nil {
		if isNoRows(err) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("query streams: %w", err)
	}
	return &r, nil
}

func (s *PGStorage) GetIngestionKey(ctx context.Context, athleteID, idempotencyKey string) (string, bool, error) {
	const q = `
SELECT activity_id
FROM ingestion_keys
WHERE athlete_id = $1 AND idempotency_key = $2
`
	var activityID string
	err := s.db.QueryRow(ctx, q, athleteID, idempotencyKey).Scan(&activityID)
	if err != nil {
		if isNoRows(err) {
			return "", false, nil
		}
		return "", false, fmt.Errorf("query ingestion_keys: %w", err)
	}
	return activityID, true, nil
}

func (s *PGStorage) PutIngestionKey(ctx context.Context, athleteID, idempotencyKey, activityID string) error {
	const q = `
INSERT INTO ingestion_keys (athlete_id, idempotency_key, activity_id, created_at)
VALUES ($1, $2, $3, now())
ON CONFLICT (athlete_id, idempotency_key) DO NOTHING
`
	_, err := s.db.Exec(ctx, q, athleteID, idempotencyKey, activityID)
	if err != nil {
		return fmt.Errorf("insert ingestion_keys: %w", err)
	}
	return nil
}


