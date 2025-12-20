package activityservice

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/artemch2003/activity-service/internal/services/activityservice/mocks"
	"github.com/artemch2003/activity-service/internal/storage/pgstorage"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestGetStreams_InvalidJSON(t *testing.T) {
	ctx := context.Background()
	st := new(mocks.Storage)
	idem := new(mocks.IdempotencyStore)
	prod := new(mocks.Producer)
	svc := NewActivityService(ctx, st, idem, prod, 24)

	st.On("GetStreams", mock.Anything, "act_1").Return(&pgstorage.StreamsRow{
		ActivityID:  "act_1",
		SamplingSec: 1,
		StreamsJSON: json.RawMessage(`not-json`),
	}, nil).Once()
	_, err := svc.GetStreams(ctx, "act_1")
	require.Error(t, err)
}

func TestGetStreams_SuccessAndValidation(t *testing.T) {
	ctx := context.Background()
	st := new(mocks.Storage)
	idem := new(mocks.IdempotencyStore)
	prod := new(mocks.Producer)
	svc := NewActivityService(ctx, st, idem, prod, 24)

	_, err := svc.GetStreams(ctx, " ")
	require.Error(t, err)

	st.On("GetStreams", mock.Anything, "act_1").Return(&pgstorage.StreamsRow{
		ActivityID:  "act_1",
		SamplingSec: 1,
		StreamsJSON: json.RawMessage(`{"hr":[120,121],"power_w":[200],"t_sec":[0,1]}`),
	}, nil).Once()

	s, err := svc.GetStreams(ctx, "act_1")
	require.NoError(t, err)
	require.Equal(t, "act_1", s.ActivityID)
	require.Equal(t, int64(1), s.SamplingSec)
	require.Equal(t, []int64{120, 121}, s.Hr)
}

func TestGetStreams_StorageError(t *testing.T) {
	ctx := context.Background()
	st := new(mocks.Storage)
	idem := new(mocks.IdempotencyStore)
	prod := new(mocks.Producer)
	svc := NewActivityService(ctx, st, idem, prod, 24)

	st.On("GetStreams", mock.Anything, "act_1").Return((*pgstorage.StreamsRow)(nil), errors.New("db down")).Once()
	_, err := svc.GetStreams(ctx, "act_1")
	require.Error(t, err)
}
