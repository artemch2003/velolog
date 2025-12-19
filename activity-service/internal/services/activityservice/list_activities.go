package activityservice

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/artemch2003/activity-service/internal/models"
)

func (s *ActivityService) ListActivities(ctx context.Context, athleteID string, from, to *time.Time, typ *models.ActivityType, limit, offset int64) ([]*models.Activity, error) {
	if err := s.Ping(); err != nil {
		return nil, err
	}
	athleteID = strings.TrimSpace(athleteID)
	if athleteID == "" {
		return nil, fmt.Errorf("athlete_id is required")
	}

	var typeStr *string
	if typ != nil && *typ != "" {
		v := string(*typ)
		typeStr = &v
	}

	rows, err := s.storage.ListActivities(ctx, athleteID, from, to, typeStr, limit, offset)
	if err != nil {
		return nil, err
	}

	out := make([]*models.Activity, 0, len(rows))
	for _, r := range rows {
		var act models.Activity
		if err := json.Unmarshal(r.Payload, &act); err != nil {
			return nil, fmt.Errorf("unmarshal activity payload: %w", err)
		}
		out = append(out, &act)
	}
	return out, nil
}
