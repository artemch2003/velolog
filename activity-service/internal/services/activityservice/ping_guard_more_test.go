package activityservice

import (
	"context"
	"testing"
	"time"

	"github.com/artemch2003/activity-service/internal/models"
	"github.com/stretchr/testify/require"
)

func TestActivityService_PingGuard_AllMethods(t *testing.T) {
	ctx := context.Background()
	svc := &ActivityService{} // nil deps

	_, err := svc.GetActivity(ctx, "act_1")
	require.Error(t, err)

	_, err = svc.ListActivities(ctx, "ath_1", nil, nil, nil, 10, 0)
	require.Error(t, err)

	_, err = svc.GetStreams(ctx, "act_1")
	require.Error(t, err)

	err = svc.Replay(ctx, "act_1")
	require.Error(t, err)

	_, err = svc.UpsertActivity(ctx, models.UpsertActivityInput{
		Activity: models.Activity{
			ActivityID:  "act_1",
			AthleteID:   "ath_1",
			Type:        models.ActivityTypeRide,
			StartTime:   time.Now().UTC().Format(time.RFC3339),
			DurationSec: 1,
		},
	})
	require.Error(t, err)
}


