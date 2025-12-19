package models

type Dashboard struct {
	AthleteID string
	Range     string
	From      string
	To        string

	Totals DashboardTotals
	ByDay  []DashboardByDayItem
	Notes  []DashboardNote
}

type DashboardTotals struct {
	Sessions    int64
	DurationSec int64
	DistanceM   int64
	ElevationM  int64
	Load        float64
}

type DashboardByDayItem struct {
	Day         string
	DurationSec int64
	Load        float64
}

type DashboardNote struct {
	Type string
	Text string
}
