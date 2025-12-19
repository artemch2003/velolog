package models

type Plan struct {
	AthleteID   string
	WeekStart   string
	Items       []PlanItem
	GeneratedAt string
}

type PlanItem struct {
	Day         string
	Type        string
	Target      string
	DurationMin int64
}
