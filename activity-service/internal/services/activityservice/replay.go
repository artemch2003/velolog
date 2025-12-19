package activityservice

import (
	"context"
	"fmt"
	"strings"

	"github.com/artemch2003/activity-service/internal/kafka/producer"
)

func (s *ActivityService) Replay(ctx context.Context, activityID string) error {
	if err := s.Ping(); err != nil {
		return err
	}
	activityID = strings.TrimSpace(activityID)
	if activityID == "" {
		return fmt.Errorf("activity_id is required")
	}
	row, err := s.storage.GetActivityByID(ctx, activityID)
	if err != nil {
		return err
	}
	return s.producer.PublishActivityUpsert(ctx, producer.ActivityUpsertEvent{
		EventID:    newEventID(),
		EventType:  "activity.upsert",
		AthleteID:  row.AthleteID,
		ActivityID: row.ActivityID,
		Version:    1,
	})
}
