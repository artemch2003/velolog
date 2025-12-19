package activityservice

import (
	"fmt"
	"strings"
	"time"

	"github.com/artemch2003/activity-service/internal/models"
)

func (s *ActivityService) validateUpsert(in models.UpsertActivityInput) (models.Activity, *models.ActivityStreams, time.Time, error) {
	act := in.Activity
	act.ActivityID = strings.TrimSpace(act.ActivityID)
	act.AthleteID = strings.TrimSpace(act.AthleteID)
	act.Name = strings.TrimSpace(act.Name)
	act.Source = strings.TrimSpace(strings.ToLower(act.Source))
	act.IdempotencyKey = strings.TrimSpace(act.IdempotencyKey)
	act.StartTime = strings.TrimSpace(act.StartTime)

	if act.ActivityID == "" {
		return models.Activity{}, nil, time.Time{}, fmt.Errorf("activity_id is required")
	}
	if act.AthleteID == "" {
		return models.Activity{}, nil, time.Time{}, fmt.Errorf("athlete_id is required")
	}
	if act.Type == "" {
		return models.Activity{}, nil, time.Time{}, fmt.Errorf("type is required")
	}
	if act.StartTime == "" {
		return models.Activity{}, nil, time.Time{}, fmt.Errorf("start_time is required")
	}
	if act.DurationSec < 0 || act.DistanceM < 0 || act.ElevationM < 0 {
		return models.Activity{}, nil, time.Time{}, fmt.Errorf("numeric fields must be >= 0")
	}

	startTime, err := time.Parse(time.RFC3339, act.StartTime)
	if err != nil {
		return models.Activity{}, nil, time.Time{}, fmt.Errorf("invalid start_time (expect RFC3339): %w", err)
	}

	var streams *models.ActivityStreams
	if in.Streams != nil {
		st := *in.Streams
		st.ActivityID = strings.TrimSpace(st.ActivityID)
		if st.ActivityID != "" && st.ActivityID != act.ActivityID {
			return models.Activity{}, nil, time.Time{}, fmt.Errorf("streams.activity_id must match activity_id")
		}
		if st.SamplingSec < 0 {
			return models.Activity{}, nil, time.Time{}, fmt.Errorf("sampling_sec must be >= 0")
		}
		st.ActivityID = act.ActivityID
		streams = &st
	}

	return act, streams, startTime, nil
}
