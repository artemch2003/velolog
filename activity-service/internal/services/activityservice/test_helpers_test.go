package activityservice

import (
	"testing"

	"github.com/artemch2003/activity-service/internal/kafka/producer"
	"github.com/artemch2003/activity-service/internal/storage/pgstorage"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func requireSingleCall(t *testing.T, calls []mock.Call, method string) mock.Call {
	t.Helper()

	var matched []mock.Call
	for _, c := range calls {
		if c.Method == method {
			matched = append(matched, c)
		}
	}
	require.Len(t, matched, 1, "expected exactly 1 call to %q", method)
	return matched[0]
}

func requireNoCall(t *testing.T, calls []mock.Call, method string) {
	t.Helper()

	for _, c := range calls {
		if c.Method == method {
			require.Failf(t, "unexpected call", "unexpected call to %q", method)
		}
	}
}

func requireActivityRowArg(t *testing.T, arg interface{}, activityID, athleteID, typ string) pgstorage.ActivityRow {
	t.Helper()

	row, ok := arg.(pgstorage.ActivityRow)
	require.True(t, ok, "expected pgstorage.ActivityRow, got %T", arg)
	require.Equal(t, activityID, row.ActivityID)
	require.Equal(t, athleteID, row.AthleteID)
	require.Equal(t, typ, row.Type)
	require.NotZero(t, row.StartTime)
	require.NotEmpty(t, row.Payload)
	return row
}

func requireNilStreamsRowArg(t *testing.T, arg interface{}) {
	t.Helper()

	// testify/mock may store a typed nil (*T)(nil) as a non-nil interface{}.
	if arg == nil {
		return
	}
	r, ok := arg.(*pgstorage.StreamsRow)
	require.True(t, ok, "expected *pgstorage.StreamsRow (possibly nil), got %T", arg)
	require.Nil(t, r)
}

func requireStreamsRowArg(t *testing.T, arg interface{}, activityID string) *pgstorage.StreamsRow {
	t.Helper()

	r, ok := arg.(*pgstorage.StreamsRow)
	require.True(t, ok, "expected *pgstorage.StreamsRow, got %T", arg)
	require.NotNil(t, r)
	require.Equal(t, activityID, r.ActivityID)
	require.GreaterOrEqual(t, r.SamplingSec, int64(0))
	require.NotEmpty(t, r.StreamsJSON)
	return r
}

func requireActivityUpsertEventArg(t *testing.T, arg interface{}, athleteID, activityID string) producer.ActivityUpsertEvent {
	t.Helper()

	e, ok := arg.(producer.ActivityUpsertEvent)
	require.True(t, ok, "expected producer.ActivityUpsertEvent, got %T", arg)
	require.Equal(t, athleteID, e.AthleteID)
	require.Equal(t, activityID, e.ActivityID)
	require.Equal(t, "activity.upsert", e.EventType)
	require.NotEmpty(t, e.EventID)
	return e
}
