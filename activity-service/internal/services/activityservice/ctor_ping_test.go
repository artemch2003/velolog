package activityservice

import (
	"context"
	"testing"
	"time"

	"github.com/artemch2003/activity-service/internal/services/activityservice/mocks"
	"github.com/stretchr/testify/require"
)

func TestNewActivityService_DefaultTTL(t *testing.T) {
	st := new(mocks.Storage)
	idem := new(mocks.IdempotencyStore)
	prod := new(mocks.Producer)

	svc := NewActivityService(context.Background(), st, idem, prod, 0)
	require.Equal(t, 7*24*time.Hour, svc.idemIngestTTL)
}

func TestPing_NilDeps(t *testing.T) {
	svc := &ActivityService{}
	require.Error(t, svc.Ping())
}
