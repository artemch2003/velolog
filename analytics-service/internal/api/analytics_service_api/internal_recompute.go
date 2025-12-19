package analytics_service_api

import (
	"context"

	"github.com/artemch2003/analytics-service/internal/pb/analytics_api"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (a *AnalyticsServiceAPI) InternalRecompute(ctx context.Context, req *analytics_api.InternalRecomputeRequest) (*analytics_api.InternalRecomputeResponse, error) {
	if err := a.mustPing(); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}
	if err := validateRequired("athlete_id", req.AthleteId); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	if err := a.svc.InternalRecompute(ctx, req.AthleteId, req.From, req.To); err != nil {
		return nil, toStatusErr(err)
	}
	return &analytics_api.InternalRecomputeResponse{Ok: true}, nil
}
