package pgstorage

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pkg/errors"
)

type PGStorage struct {
	db *pgxpool.Pool
}

func NewPGStorage(connString string) (*PGStorage, error) {
	cfg, err := pgxpool.ParseConfig(connString)
	if err != nil {
		return nil, errors.Wrap(err, "ошибка парсинга конфига")
	}

	db, err := pgxpool.NewWithConfig(context.Background(), cfg)
	if err != nil {
		return nil, errors.Wrap(err, "ошибка подключения")
	}

	s := &PGStorage{db: db}
	if err := s.initTables(); err != nil {
		return nil, err
	}

	return s, nil
}

func (s *PGStorage) Close() {
	s.db.Close()
}

func (s *PGStorage) initTables() error {
	sql := fmt.Sprintf(`
CREATE TABLE IF NOT EXISTS activities (
  activity_id TEXT PRIMARY KEY,
  athlete_id  TEXT NOT NULL,
  type        TEXT NOT NULL,
  start_time  TIMESTAMPTZ NOT NULL,
  payload_json JSONB NOT NULL,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS activity_streams (
  activity_id TEXT PRIMARY KEY REFERENCES activities(activity_id) ON DELETE CASCADE,
  sampling_sec INT NOT NULL,
  streams_json JSONB NOT NULL,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS ingestion_keys (
  athlete_id TEXT NOT NULL,
  idempotency_key TEXT NOT NULL,
  activity_id TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (athlete_id, idempotency_key)
);
`)
	_, err := s.db.Exec(context.Background(), sql)
	if err != nil {
		return errors.Wrap(err, "initition tables")
	}
	return nil
}


