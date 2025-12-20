package activityservice

import (
	"context"
	"testing"
	"time"

	"github.com/artemch2003/activity-service/internal/models"
	"github.com/artemch2003/activity-service/internal/services/activityservice/mocks"
	"github.com/stretchr/testify/require"
)

func TestValidateUpsert_RequiredFieldsAndNumericChecks(t *testing.T) {
	svc := NewActivityService(context.Background(), new(mocks.Storage), new(mocks.IdempotencyStore), new(mocks.Producer), 24)

	t.Run("athlete_id required", func(t *testing.T) {
		_, _, _, err := svc.validateUpsert(models.UpsertActivityInput{
			Activity: models.Activity{
				ActivityID:  "act_1",
				AthleteID:   " ",
				Type:        models.ActivityTypeRide,
				StartTime:   time.Now().UTC().Format(time.RFC3339),
				DurationSec: 1,
			},
		})
		require.Error(t, err)
		require.Contains(t, err.Error(), "athlete_id is required")
	})

	t.Run("type required", func(t *testing.T) {
		_, _, _, err := svc.validateUpsert(models.UpsertActivityInput{
			Activity: models.Activity{
				ActivityID:  "act_1",
				AthleteID:   "ath_1",
				Type:        models.ActivityType(""),
				StartTime:   time.Now().UTC().Format(time.RFC3339),
				DurationSec: 1,
			},
		})
		require.Error(t, err)
		require.Contains(t, err.Error(), "type is required")
	})

	t.Run("start_time required", func(t *testing.T) {
		_, _, _, err := svc.validateUpsert(models.UpsertActivityInput{
			Activity: models.Activity{
				ActivityID:  "act_1",
				AthleteID:   "ath_1",
				Type:        models.ActivityTypeRide,
				StartTime:   " ",
				DurationSec: 1,
			},
		})
		require.Error(t, err)
		require.Contains(t, err.Error(), "start_time is required")
	})

	t.Run("numeric fields must be >= 0", func(t *testing.T) {
		_, _, _, err := svc.validateUpsert(models.UpsertActivityInput{
			Activity: models.Activity{
				ActivityID:  "act_1",
				AthleteID:   "ath_1",
				Type:        models.ActivityTypeRide,
				StartTime:   time.Now().UTC().Format(time.RFC3339),
				DurationSec: -1,
				DistanceM:   0,
				ElevationM:  0,
			},
		})
		require.Error(t, err)
		require.Contains(t, err.Error(), "numeric fields must be")
	})
}

func TestValidateUpsert_StreamsActivityIDEmptyIsFilled(t *testing.T) {
	svc := NewActivityService(context.Background(), new(mocks.Storage), new(mocks.IdempotencyStore), new(mocks.Producer), 24)

	act, streams, _, err := svc.validateUpsert(models.UpsertActivityInput{
		Activity: models.Activity{
			ActivityID:  " act_1 ",
			AthleteID:   " ath_1 ",
			Type:        models.ActivityTypeRide,
			StartTime:   "2025-12-19T00:00:00Z",
			DurationSec: 1,
		},
		Streams: &models.ActivityStreams{
			ActivityID:  "  ", // после TrimSpace станет пустым -> должен заполниться act.ActivityID
			SamplingSec: 1,
		},
	})
	require.NoError(t, err)
	require.Equal(t, "act_1", act.ActivityID)
	require.NotNil(t, streams)
	require.Equal(t, "act_1", streams.ActivityID)
}


