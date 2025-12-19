package activityservice

import (
	"context"
	"fmt"
	"strings"

	"github.com/artemch2003/activity-service/internal/models"
)

func (s *ActivityService) GetStreams(ctx context.Context, activityID string) (*models.ActivityStreams, error) {
	if err := s.Ping(); err != nil {
		return nil, err
	}
	activityID = strings.TrimSpace(activityID)
	if activityID == "" {
		return nil, fmt.Errorf("activity_id is required")
	}
	row, err := s.storage.GetStreams(ctx, activityID)
	if err != nil {
		return nil, err
	}
	return unmarshalStreamsJSON(row.ActivityID, row.SamplingSec, row.StreamsJSON)
}
