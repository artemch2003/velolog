package activityservice

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/artemch2003/activity-service/internal/models"
	"github.com/artemch2003/activity-service/internal/services/activityservice/mocks"
	"github.com/artemch2003/activity-service/internal/storage/pgstorage"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestListActivities_EmptyAthlete(t *testing.T) {
	ctx := context.Background()
	st := new(mocks.Storage)
	idem := new(mocks.IdempotencyStore)
	prod := new(mocks.Producer)
	svc := NewActivityService(ctx, st, idem, prod, 24)

	_, err := svc.ListActivities(ctx, " ", nil, nil, nil, 10, 0)
	require.Error(t, err)
}

func TestListActivities_SuccessWithTypeFilter(t *testing.T) {
	ctx := context.Background()
	st := new(mocks.Storage)
	idem := new(mocks.IdempotencyStore)
	prod := new(mocks.Producer)
	svc := NewActivityService(ctx, st, idem, prod, 24)

	typ := models.ActivityTypeRide
	rows := []pgstorage.ActivityRow{
		{ActivityID: "act_1", AthleteID: "ath_1", Type: "Ride", StartTime: time.Now().UTC(), Payload: json.RawMessage(`{"activity_id":"act_1","athlete_id":"ath_1","type":"Ride","start_time":"2025-12-19T00:00:00Z","duration_sec":1}`)},
	}

	ride := "Ride"
	st.On("ListActivities", mock.Anything, "ath_1", (*time.Time)(nil), (*time.Time)(nil), &ride, int64(10), int64(0)).
		Return(rows, nil).
		Once()

	out, err := svc.ListActivities(ctx, "ath_1", nil, nil, &typ, 10, 0)
	require.NoError(t, err)
	require.Len(t, out, 1)
	require.Equal(t, "act_1", out[0].ActivityID)
}
