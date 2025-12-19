package activity_service_api

import (
	"context"

	domain "github.com/artemch2003/activity-service/internal/models"
	"github.com/artemch2003/activity-service/internal/pb/activity_api"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (a *ActivityServiceAPI) UpsertActivity(ctx context.Context, req *activity_api.UpsertActivityRequest) (*activity_api.UpsertActivityResponse, error) {
	if err := a.mustPing(); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	id, err := a.svc.UpsertActivity(ctx, domain.UpsertActivityInput{
		Activity: pbActivityToDomain(req.GetActivity()),
		Streams:  pbStreamsToDomain(req.GetStreams()),
	})
	if err != nil {
		return nil, toStatusErr(err)
	}
	return &activity_api.UpsertActivityResponse{Ok: true, ActivityId: id}, nil
}
