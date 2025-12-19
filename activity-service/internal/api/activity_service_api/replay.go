package activity_service_api

import (
	"context"

	"github.com/artemch2003/activity-service/internal/pb/activity_api"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (a *ActivityServiceAPI) Replay(ctx context.Context, req *activity_api.ReplayRequest) (*activity_api.ReplayResponse, error) {
	if err := a.mustPing(); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}
	if err := a.svc.Replay(ctx, req.ActivityId); err != nil {
		return nil, toStatusErr(err)
	}
	return &activity_api.ReplayResponse{Ok: true}, nil
}
