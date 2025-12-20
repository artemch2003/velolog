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

func TestReplay(t *testing.T) {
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
		Payload:    json.RawMessage(`{}`),
	}, nil).Once()
	prod.On("PublishActivityUpsert", mock.Anything, mock.Anything).Return(nil).Once()

	require.NoError(t, svc.Replay(ctx, "act_1"))

	prodCall := requireSingleCall(t, prod.Calls, "PublishActivityUpsert")
	requireActivityUpsertEventArg(t, prodCall.Arguments.Get(1), "ath_1", "act_1")
}

func TestReplay_EmptyID(t *testing.T) {
	ctx := context.Background()
	st := new(mocks.Storage)
	idem := new(mocks.IdempotencyStore)
	prod := new(mocks.Producer)

	svc := NewActivityService(ctx, st, idem, prod, 24)
	require.Error(t, svc.Replay(ctx, "  "))
}
