package analytics_service_api

import (
	"context"
	"fmt"

	"github.com/artemch2003/analytics-service/internal/models"
	"github.com/artemch2003/analytics-service/internal/pb/analytics_api"
	pb_models "github.com/artemch2003/analytics-service/internal/pb/models"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type AnalyticsService interface {
	Ping() error

	GetDashboard(ctx context.Context, athleteID, rng, from, to string) (*models.Dashboard, error)
	GetMetrics(ctx context.Context, athleteID, from, to string) ([]models.Metric, error)
	GetPlan(ctx context.Context, athleteID, weekStart string) (*models.Plan, error)
	RecomputePlan(ctx context.Context, athleteID, weekStart string) error
	InternalRecompute(ctx context.Context, athleteID, from, to string) error
}

type AnalyticsServiceAPI struct {
	analytics_api.UnimplementedAnalyticsServiceServer
	svc AnalyticsService
}

func NewAnalyticsServiceAPI(svc AnalyticsService) *AnalyticsServiceAPI {
	return &AnalyticsServiceAPI{svc: svc}
}

func (a *AnalyticsServiceAPI) mustPing() error {
	return a.svc.Ping()
}

func toStatusErr(err error) error {
	if err == nil {
		return nil
	}
	// Пока без доменных ошибок: маппим на InvalidArgument.
	return status.Error(codes.InvalidArgument, err.Error())
}

func domainDashboardToPB(d *models.Dashboard) *analytics_api.GetDashboardResponse {
	if d == nil {
		return &analytics_api.GetDashboardResponse{}
	}
	out := &analytics_api.GetDashboardResponse{
		AthleteId: d.AthleteID,
		Range:     d.Range,
		From:      d.From,
		To:        d.To,
		Totals: &pb_models.DashboardTotals{
			Sessions:    d.Totals.Sessions,
			DurationSec: d.Totals.DurationSec,
			DistanceM:   d.Totals.DistanceM,
			ElevationM:  d.Totals.ElevationM,
			Load:        d.Totals.Load,
		},
	}
	for _, it := range d.ByDay {
		out.ByDay = append(out.ByDay, &pb_models.DashboardByDayItem{
			Day:         it.Day,
			DurationSec: it.DurationSec,
			Load:        it.Load,
		})
	}
	for _, n := range d.Notes {
		out.Notes = append(out.Notes, &pb_models.DashboardNote{
			Type: n.Type,
			Text: n.Text,
		})
	}
	return out
}

func domainMetricsToPB(items []models.Metric) *analytics_api.GetMetricsResponse {
	out := &analytics_api.GetMetricsResponse{}
	for _, m := range items {
		out.Items = append(out.Items, &pb_models.Metric{
			Metric:      m.Metric,
			Value:       m.Value,
			Unit:        m.Unit,
			Confidence:  m.Confidence,
			Explanation: m.Explanation,
			ComputedAt:  m.ComputedAt,
		})
	}
	return out
}

func domainPlanToPB(p *models.Plan) *analytics_api.GetPlanResponse {
	if p == nil {
		return &analytics_api.GetPlanResponse{}
	}
	out := &analytics_api.GetPlanResponse{
		AthleteId:   p.AthleteID,
		WeekStart:   p.WeekStart,
		GeneratedAt: p.GeneratedAt,
	}
	for _, it := range p.Items {
		out.Items = append(out.Items, &pb_models.PlanItem{
			Day:         it.Day,
			Type:        it.Type,
			Target:      it.Target,
			DurationMin: it.DurationMin,
		})
	}
	return out
}

func validateRequired(field, val string) error {
	if val == "" {
		return fmt.Errorf("%s is required", field)
	}
	return nil
}
