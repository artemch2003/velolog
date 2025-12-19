package activityservice

import (
	"github.com/artemch2003/activity-service/internal/kafka/producer"
	"github.com/artemch2003/activity-service/internal/storage/pgstorage"
	"github.com/stretchr/testify/mock"
)

func matchActivityRow(activityID, athleteID, typ string) interface{} {
	return mock.MatchedBy(func(r pgstorage.ActivityRow) bool {
		return r.ActivityID == activityID && r.AthleteID == athleteID && r.Type == typ && len(r.Payload) > 0 && !r.StartTime.IsZero()
	})
}

func matchStreamsRow(activityID string) interface{} {
	return mock.MatchedBy(func(r *pgstorage.StreamsRow) bool {
		return r != nil && r.ActivityID == activityID && r.SamplingSec >= 0 && len(r.StreamsJSON) > 0
	})
}

func matchAnyEvent(athleteID, activityID string) interface{} {
	return mock.MatchedBy(func(e producer.ActivityUpsertEvent) bool {
		return e.AthleteID == athleteID && e.ActivityID == activityID && e.EventType == "activity.upsert" && e.EventID != ""
	})
}
