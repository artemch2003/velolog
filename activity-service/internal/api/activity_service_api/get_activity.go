package activity_service_api

import (
	"context"

	"github.com/artemch2003/activity-service/internal/pb/activity_api"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (a *ActivityServiceAPI) GetActivity(ctx context.Context, req *activity_api.GetActivityRequest) (*activity_api.GetActivityResponse, error) {
	if err := a.mustPing(); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}

	act, err := a.svc.GetActivity(ctx, req.ActivityId)
	if err != nil {
		return nil, toStatusErr(err)
	}
	return &activity_api.GetActivityResponse{Activity: domainActivityToPB(act)}, nil
}
