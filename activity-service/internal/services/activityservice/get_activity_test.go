package activityservice

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/artemch2003/activity-service/internal/services/activityservice/mocks"
	"github.com/artemch2003/activity-service/internal/storage/pgstorage"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestGetActivity_NotFound(t *testing.T) {
	ctx := context.Background()
	st := new(mocks.Storage)
	idem := new(mocks.IdempotencyStore)
	prod := new(mocks.Producer)
	svc := NewActivityService(ctx, st, idem, prod, 24)

	st.On("GetActivityByID", mock.Anything, "missing").Return((*pgstorage.ActivityRow)(nil), pgstorage.ErrNotFound).Once()
	_, err := svc.GetActivity(ctx, "missing")
	require.ErrorIs(t, err, pgstorage.ErrNotFound)
}

func TestGetActivity_Success(t *testing.T) {
	ctx := context.Background()
	st := new(mocks.Storage)
	idem := new(mocks.IdempotencyStore)
	prod := new(mocks.Producer)
	svc := NewActivityService(ctx, st, idem, prod, 24)

	payload := json.RawMessage(`{"activity_id":"act_1","athlete_id":"ath_1","type":"Ride","start_time":"2025-12-19T00:00:00Z","duration_sec":1}`)
	st.On("GetActivityByID", mock.Anything, "act_1").Return(&pgstorage.ActivityRow{
		ActivityID: "act_1",
		AthleteID:  "ath_1",
		Type:       "Ride",
		StartTime:  time.Now().UTC(),
		Payload:    payload,
	}, nil).Once()

	act, err := svc.GetActivity(ctx, "act_1")
	require.NoError(t, err)
	require.Equal(t, "act_1", act.ActivityID)
	require.Equal(t, "ath_1", act.AthleteID)
}

func TestGetActivity_InvalidJSON(t *testing.T) {
	ctx := context.Background()
	st := new(mocks.Storage)
	idem := new(mocks.IdempotencyStore)
	prod := new(mocks.Producer)
	svc := NewActivityService(ctx, st, idem, prod, 24)

	st.On("GetActivityByID", mock.Anything, "act_1").Return(&pgstorage.ActivityRow{
		ActivityID: "act_1",
		AthleteID:  "ath_1",
		Type:       "Ride",
		StartTime:  time.Now().UTC(),
		Payload:    json.RawMessage(`not-json`),
	}, nil).Once()

	_, err := svc.GetActivity(ctx, "act_1")
	require.Error(t, err)
}

func TestGetActivity_EmptyID(t *testing.T) {
	ctx := context.Background()
	st := new(mocks.Storage)
	idem := new(mocks.IdempotencyStore)
	prod := new(mocks.Producer)
	svc := NewActivityService(ctx, st, idem, prod, 24)

	_, err := svc.GetActivity(ctx, "   ")
	require.Error(t, err)
	require.Contains(t, err.Error(), "activity_id is required")
}

func TestGetActivity_TrimsIDBeforeStorageCall(t *testing.T) {
	ctx := context.Background()
	st := new(mocks.Storage)
	idem := new(mocks.IdempotencyStore)
	prod := new(mocks.Producer)
	svc := NewActivityService(ctx, st, idem, prod, 24)

	payload := json.RawMessage(`{"activity_id":"act_1","athlete_id":"ath_1","type":"Ride","start_time":"2025-12-19T00:00:00Z","duration_sec":1}`)
	st.On("GetActivityByID", mock.Anything, "act_1").Return(&pgstorage.ActivityRow{
		ActivityID: "act_1",
		AthleteID:  "ath_1",
		Type:       "Ride",
		StartTime:  time.Now().UTC(),
		Payload:    payload,
	}, nil).Once()

	act, err := svc.GetActivity(ctx, "  act_1  ")
	require.NoError(t, err)
	require.Equal(t, "act_1", act.ActivityID)
}
