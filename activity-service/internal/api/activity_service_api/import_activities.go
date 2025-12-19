package activity_service_api

import (
	"context"

	domain "github.com/artemch2003/activity-service/internal/models"
	"github.com/artemch2003/activity-service/internal/pb/activity_api"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (a *ActivityServiceAPI) ImportActivities(ctx context.Context, req *activity_api.ImportActivitiesRequest) (*activity_api.ImportActivitiesResponse, error) {
	if err := a.mustPing(); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}

	var imported int64
	for _, item := range req.Items {
		_, err := a.svc.UpsertActivity(ctx, domain.UpsertActivityInput{
			Activity: pbActivityToDomain(item.GetActivity()),
			Streams:  pbStreamsToDomain(item.GetStreams()),
		})
		if err != nil {
			return nil, toStatusErr(err)
		}
		imported++
	}

	return &activity_api.ImportActivitiesResponse{Ok: true, Imported: imported}, nil
}
