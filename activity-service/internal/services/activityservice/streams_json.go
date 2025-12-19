package activityservice

import (
	"encoding/json"
	"fmt"

	"github.com/artemch2003/activity-service/internal/models"
)

func marshalStreamsJSON(st *models.ActivityStreams) (json.RawMessage, error) {
	// Храним JSONB как объект с ключами hr/power_w/... (как в ТЗ).
	m := map[string]any{
		"hr":          st.Hr,
		"power_w":     st.PowerW,
		"speed_mps":   st.SpeedMps,
		"cadence_rpm": st.CadenceRpm,
		"altitude_m":  st.AltitudeM,
		"t_sec":       st.TSec,
	}
	return json.Marshal(m)
}

func unmarshalStreamsJSON(activityID string, samplingSec int64, b json.RawMessage) (*models.ActivityStreams, error) {
	var m map[string]json.RawMessage
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, fmt.Errorf("unmarshal streams json: %w", err)
	}

	out := &models.ActivityStreams{
		ActivityID:  activityID,
		SamplingSec: samplingSec,
	}

	_ = json.Unmarshal(m["hr"], &out.Hr)
	_ = json.Unmarshal(m["power_w"], &out.PowerW)
	_ = json.Unmarshal(m["speed_mps"], &out.SpeedMps)
	_ = json.Unmarshal(m["cadence_rpm"], &out.CadenceRpm)
	_ = json.Unmarshal(m["altitude_m"], &out.AltitudeM)
	_ = json.Unmarshal(m["t_sec"], &out.TSec)
	return out, nil
}
