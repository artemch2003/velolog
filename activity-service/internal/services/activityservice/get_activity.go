package activityservice

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/artemch2003/activity-service/internal/models"
)

func (s *ActivityService) GetActivity(ctx context.Context, activityID string) (*models.Activity, error) {
	if err := s.Ping(); err != nil {
		return nil, err
	}
	activityID = strings.TrimSpace(activityID)
	if activityID == "" {
		return nil, fmt.Errorf("activity_id is required")
	}
	row, err := s.storage.GetActivityByID(ctx, activityID)
	if err != nil {
		return nil, err
	}
	var act models.Activity
	if err := json.Unmarshal(row.Payload, &act); err != nil {
		return nil, fmt.Errorf("unmarshal activity payload: %w", err)
	}
	return &act, nil
}
