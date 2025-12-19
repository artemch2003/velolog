package models

// ActivityType — доменный тип активности (как в ТЗ: Ride|Run|Swim|Strength|Other).
type ActivityType string

const (
	ActivityTypeRide     ActivityType = "Ride"
	ActivityTypeRun      ActivityType = "Run"
	ActivityTypeSwim     ActivityType = "Swim"
	ActivityTypeStrength ActivityType = "Strength"
	ActivityTypeOther    ActivityType = "Other"
)

type Activity struct {
	ActivityID      string       `json:"activity_id"`
	AthleteID       string       `json:"athlete_id"`
	Type            ActivityType `json:"type"`
	Name            string       `json:"name"`
	StartTime       string       `json:"start_time"` // RFC3339
	DurationSec     int64        `json:"duration_sec"`
	DistanceM       int64        `json:"distance_m"`
	ElevationM      int64        `json:"elevation_m"`
	AvgHr           int64        `json:"avg_hr"`
	MaxHr           int64        `json:"max_hr"`
	AvgPowerW       int64        `json:"avg_power_w"`
	MaxPowerW       int64        `json:"max_power_w"`
	CaloriesKcal    int64        `json:"calories_kcal"`
	Source          string       `json:"source"`
	IdempotencyKey  string       `json:"idempotency_key"`
	CreatedAt       string       `json:"created_at"`
	UpdatedAt       string       `json:"updated_at"`
}

type ActivityStreams struct {
	ActivityID  string    `json:"activity_id"`
	SamplingSec int64     `json:"sampling_sec"`
	Hr          []int64   `json:"hr"`
	PowerW      []int64   `json:"power_w"`
	SpeedMps    []float64 `json:"speed_mps"`
	CadenceRpm  []int64   `json:"cadence_rpm"`
	AltitudeM   []float64 `json:"altitude_m"`
	TSec        []int64   `json:"t_sec"`
}

type UpsertActivityInput struct {
	Activity Activity
	Streams  *ActivityStreams
}


