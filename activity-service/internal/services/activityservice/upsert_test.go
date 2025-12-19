package activityservice

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/artemch2003/activity-service/internal/models"
	"github.com/artemch2003/activity-service/internal/services/activityservice/mocks"
	"github.com/artemch2003/activity-service/internal/storage/pgstorage"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestUpsertActivity_Validation(t *testing.T) {
	st := new(mocks.Storage)
	idem := new(mocks.IdempotencyStore)
	prod := new(mocks.Producer)

	svc := NewActivityService(context.Background(), st, idem, prod, 24)
	_, err := svc.UpsertActivity(context.Background(), models.UpsertActivityInput{
		Activity: models.Activity{
			AthleteID:   "ath_1",
			Type:        models.ActivityTypeRide,
			StartTime:   time.Now().UTC().Format(time.RFC3339),
			DurationSec: 1,
		},
	})
	require.Error(t, err)
}

func TestUpsertActivity_InvalidStartTime(t *testing.T) {
	ctx := context.Background()
	st := new(mocks.Storage)
	idem := new(mocks.IdempotencyStore)
	prod := new(mocks.Producer)
	svc := NewActivityService(ctx, st, idem, prod, 24)

	_, err := svc.UpsertActivity(ctx, models.UpsertActivityInput{
		Activity: models.Activity{
			ActivityID:  "act_1",
			AthleteID:   "ath_1",
			Type:        models.ActivityTypeRide,
			StartTime:   "not-rfc3339",
			DurationSec: 1,
		},
	})
	require.Error(t, err)
	require.Contains(t, err.Error(), "invalid start_time")
}

func TestUpsertActivity_StreamsMismatch(t *testing.T) {
	ctx := context.Background()
	st := new(mocks.Storage)
	idem := new(mocks.IdempotencyStore)
	prod := new(mocks.Producer)
	svc := NewActivityService(ctx, st, idem, prod, 24)

	_, err := svc.UpsertActivity(ctx, models.UpsertActivityInput{
		Activity: models.Activity{
			ActivityID:  "act_1",
			AthleteID:   "ath_1",
			Type:        models.ActivityTypeRide,
			StartTime:   "2025-12-19T00:00:00Z",
			DurationSec: 1,
		},
		Streams: &models.ActivityStreams{
			ActivityID:  "act_other",
			SamplingSec: 1,
		},
	})
	require.Error(t, err)
	require.Contains(t, err.Error(), "streams.activity_id must match")
}

func TestUpsertActivity_SamplingNegative(t *testing.T) {
	ctx := context.Background()
	st := new(mocks.Storage)
	idem := new(mocks.IdempotencyStore)
	prod := new(mocks.Producer)
	svc := NewActivityService(ctx, st, idem, prod, 24)

	_, err := svc.UpsertActivity(ctx, models.UpsertActivityInput{
		Activity: models.Activity{
			ActivityID:  "act_1",
			AthleteID:   "ath_1",
			Type:        models.ActivityTypeRide,
			StartTime:   "2025-12-19T00:00:00Z",
			DurationSec: 1,
		},
		Streams: &models.ActivityStreams{
			ActivityID:  "act_1",
			SamplingSec: -1,
		},
	})
	require.Error(t, err)
	require.Contains(t, err.Error(), "sampling_sec must be >=")
}

func TestUpsertActivity_RedisGetError(t *testing.T) {
	ctx := context.Background()
	st := new(mocks.Storage)
	idem := new(mocks.IdempotencyStore)
	prod := new(mocks.Producer)
	svc := NewActivityService(ctx, st, idem, prod, 24)

	idem.On("Get", mock.Anything, "idem:ingest:ath_1:k1").Return("", errors.New("redis down")).Once()

	_, err := svc.UpsertActivity(ctx, models.UpsertActivityInput{
		Activity: models.Activity{
			ActivityID:     "act_1",
			AthleteID:      "ath_1",
			Type:           models.ActivityTypeRide,
			StartTime:      "2025-12-19T00:00:00Z",
			DurationSec:    1,
			IdempotencyKey: "k1",
		},
	})
	require.Error(t, err)
	require.Contains(t, err.Error(), "redis get idempotency")
}

func TestUpsertActivity_StorageErrors(t *testing.T) {
	ctx := context.Background()

	t.Run("GetIngestionKey error", func(t *testing.T) {
		st := new(mocks.Storage)
		idem := new(mocks.IdempotencyStore)
		prod := new(mocks.Producer)
		svc := NewActivityService(ctx, st, idem, prod, 24)

		idem.On("Get", mock.Anything, "idem:ingest:ath_1:k1").Return("", redis.Nil).Once()
		st.On("GetIngestionKey", mock.Anything, "ath_1", "k1").Return("", false, errors.New("db err")).Once()

		_, err := svc.UpsertActivity(ctx, models.UpsertActivityInput{
			Activity: models.Activity{
				ActivityID:     "act_1",
				AthleteID:      "ath_1",
				Type:           models.ActivityTypeRide,
				StartTime:      "2025-12-19T00:00:00Z",
				DurationSec:    1,
				IdempotencyKey: "k1",
			},
		})
		require.Error(t, err)
	})

	t.Run("UpsertActivityAndStreams error", func(t *testing.T) {
		st := new(mocks.Storage)
		idem := new(mocks.IdempotencyStore)
		prod := new(mocks.Producer)
		svc := NewActivityService(ctx, st, idem, prod, 24)

		idem.On("Get", mock.Anything, "idem:ingest:ath_1:k1").Return("", redis.Nil).Once()
		st.On("GetIngestionKey", mock.Anything, "ath_1", "k1").Return("", false, nil).Once()
		st.On("UpsertActivityAndStreams", mock.Anything, matchActivityRow("act_1", "ath_1", "Ride"), (*pgstorage.StreamsRow)(nil)).Return(errors.New("insert err")).Once()

		_, err := svc.UpsertActivity(ctx, models.UpsertActivityInput{
			Activity: models.Activity{
				ActivityID:     "act_1",
				AthleteID:      "ath_1",
				Type:           models.ActivityTypeRide,
				StartTime:      "2025-12-19T00:00:00Z",
				DurationSec:    1,
				IdempotencyKey: "k1",
			},
		})
		require.Error(t, err)
	})

	t.Run("PutIngestionKey error", func(t *testing.T) {
		st := new(mocks.Storage)
		idem := new(mocks.IdempotencyStore)
		prod := new(mocks.Producer)
		svc := NewActivityService(ctx, st, idem, prod, 24)

		idem.On("Get", mock.Anything, "idem:ingest:ath_1:k1").Return("", redis.Nil).Once()
		st.On("GetIngestionKey", mock.Anything, "ath_1", "k1").Return("", false, nil).Once()
		st.On("UpsertActivityAndStreams", mock.Anything, matchActivityRow("act_1", "ath_1", "Ride"), (*pgstorage.StreamsRow)(nil)).Return(nil).Once()
		st.On("PutIngestionKey", mock.Anything, "ath_1", "k1", "act_1").Return(errors.New("put err")).Once()

		_, err := svc.UpsertActivity(ctx, models.UpsertActivityInput{
			Activity: models.Activity{
				ActivityID:     "act_1",
				AthleteID:      "ath_1",
				Type:           models.ActivityTypeRide,
				StartTime:      "2025-12-19T00:00:00Z",
				DurationSec:    1,
				IdempotencyKey: "k1",
			},
		})
		require.Error(t, err)
	})
}

func TestUpsertActivity_Idempotency_RedisHit(t *testing.T) {
	ctx := context.Background()
	st := new(mocks.Storage)
	idem := new(mocks.IdempotencyStore)
	prod := new(mocks.Producer)

	svc := NewActivityService(ctx, st, idem, prod, 24)

	idem.On("Get", mock.Anything, "idem:ingest:ath_1:k1").Return("act_existing", nil).Once()

	id, err := svc.UpsertActivity(ctx, models.UpsertActivityInput{
		Activity: models.Activity{
			ActivityID:     "act_new",
			AthleteID:      "ath_1",
			Type:           models.ActivityTypeRide,
			StartTime:      time.Now().UTC().Format(time.RFC3339),
			DurationSec:    1,
			IdempotencyKey: "k1",
		},
	})
	require.NoError(t, err)
	require.Equal(t, "act_existing", id)
}

func TestUpsertActivity_Idempotency_DBHit(t *testing.T) {
	ctx := context.Background()
	st := new(mocks.Storage)
	idem := new(mocks.IdempotencyStore)
	prod := new(mocks.Producer)

	svc := NewActivityService(ctx, st, idem, prod, 24)

	idem.On("Get", mock.Anything, "idem:ingest:ath_1:k1").Return("", redis.Nil).Once()
	st.On("GetIngestionKey", mock.Anything, "ath_1", "k1").Return("act_from_db", true, nil).Once()
	idem.On("Set", mock.Anything, "idem:ingest:ath_1:k1", "act_from_db", svc.idemIngestTTL).Return(nil).Once()

	id, err := svc.UpsertActivity(ctx, models.UpsertActivityInput{
		Activity: models.Activity{
			ActivityID:     "act_new",
			AthleteID:      "ath_1",
			Type:           models.ActivityTypeRide,
			StartTime:      time.Now().UTC().Format(time.RFC3339),
			DurationSec:    1,
			IdempotencyKey: "k1",
		},
	})
	require.NoError(t, err)
	require.Equal(t, "act_from_db", id)
}

func TestUpsertActivity_HappyPath_WithStreams(t *testing.T) {
	ctx := context.Background()
	st := new(mocks.Storage)
	idem := new(mocks.IdempotencyStore)
	prod := new(mocks.Producer)

	svc := NewActivityService(ctx, st, idem, prod, 24)

	idem.On("Get", mock.Anything, "idem:ingest:ath_1:k1").Return("", redis.Nil).Once()
	st.On("GetIngestionKey", mock.Anything, "ath_1", "k1").Return("", false, nil).Once()

	st.On("UpsertActivityAndStreams", mock.Anything,
		matchActivityRow("act_1", "ath_1", "Ride"),
		matchStreamsRow("act_1"),
	).Return(nil).Once()

	st.On("PutIngestionKey", mock.Anything, "ath_1", "k1", "act_1").Return(nil).Once()
	idem.On("Set", mock.Anything, "idem:ingest:ath_1:k1", "act_1", svc.idemIngestTTL).Return(nil).Once()

	prod.On("PublishActivityUpsert", mock.Anything, matchAnyEvent("ath_1", "act_1")).Return(nil).Once()

	id, err := svc.UpsertActivity(ctx, models.UpsertActivityInput{
		Activity: models.Activity{
			ActivityID:     " act_1 ",
			AthleteID:      " ath_1 ",
			Type:           models.ActivityTypeRide,
			StartTime:      "2025-12-19T00:00:00Z",
			DurationSec:    3600,
			DistanceM:      100,
			ElevationM:     10,
			IdempotencyKey: " k1 ",
			Source:         "MANUAL_API",
		},
		Streams: &models.ActivityStreams{
			ActivityID:  "act_1",
			SamplingSec: 1,
			Hr:          []int64{1, 2},
			PowerW:      []int64{3, 4},
			SpeedMps:    []float64{1.1},
			CadenceRpm:  []int64{90},
			AltitudeM:   []float64{10.0},
			TSec:        []int64{0, 1},
		},
	})
	require.NoError(t, err)
	require.Equal(t, "act_1", id)
}

func TestUpsertActivity_ProducerError(t *testing.T) {
	ctx := context.Background()
	st := new(mocks.Storage)
	idem := new(mocks.IdempotencyStore)
	prod := new(mocks.Producer)

	svc := NewActivityService(ctx, st, idem, prod, 24)

	idem.On("Get", mock.Anything, "idem:ingest:ath_1:k1").Return("", redis.Nil).Once()
	st.On("GetIngestionKey", mock.Anything, "ath_1", "k1").Return("", false, nil).Once()
	st.On("UpsertActivityAndStreams", mock.Anything, matchActivityRow("act_1", "ath_1", "Ride"), (*pgstorage.StreamsRow)(nil)).Return(nil).Once()
	st.On("PutIngestionKey", mock.Anything, "ath_1", "k1", "act_1").Return(nil).Once()
	idem.On("Set", mock.Anything, "idem:ingest:ath_1:k1", "act_1", svc.idemIngestTTL).Return(nil).Once()

	prod.On("PublishActivityUpsert", mock.Anything, matchAnyEvent("ath_1", "act_1")).Return(errors.New("kafka down")).Once()

	_, err := svc.UpsertActivity(ctx, models.UpsertActivityInput{
		Activity: models.Activity{
			ActivityID:     "act_1",
			AthleteID:      "ath_1",
			Type:           models.ActivityTypeRide,
			StartTime:      "2025-12-19T00:00:00Z",
			DurationSec:    1,
			IdempotencyKey: "k1",
		},
	})
	require.Error(t, err)
	require.Contains(t, err.Error(), "publish kafka event")
}
