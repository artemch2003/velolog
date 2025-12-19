package analytics_service_api

import (
	"context"

	"github.com/artemch2003/analytics-service/internal/pb/analytics_api"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (a *AnalyticsServiceAPI) GetPlan(ctx context.Context, req *analytics_api.GetPlanRequest) (*analytics_api.GetPlanResponse, error) {
	if err := a.mustPing(); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}
	if err := validateRequired("athlete_id", req.AthleteId); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	plan, err := a.svc.GetPlan(ctx, req.AthleteId, req.WeekStart)
	if err != nil {
		return nil, toStatusErr(err)
	}
	return domainPlanToPB(plan), nil
}
