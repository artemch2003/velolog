package activity_service_api

import (
	"context"
	"time"

	domain "github.com/artemch2003/activity-service/internal/models"
	"github.com/artemch2003/activity-service/internal/pb/activity_api"
	"github.com/artemch2003/activity-service/internal/pb/models"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (a *ActivityServiceAPI) ListMyActivities(ctx context.Context, req *activity_api.ListMyActivitiesRequest) (*activity_api.ListMyActivitiesResponse, error) {
	if err := a.mustPing(); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}

	var from *time.Time
	if req.From != "" {
		t, err := time.Parse(time.RFC3339, req.From)
		if err != nil {
			return nil, status.Error(codes.InvalidArgument, "invalid from (expect RFC3339)")
		}
		from = &t
	}
	var to *time.Time
	if req.To != "" {
		t, err := time.Parse(time.RFC3339, req.To)
		if err != nil {
			return nil, status.Error(codes.InvalidArgument, "invalid to (expect RFC3339)")
		}
		to = &t
	}

	var typ *models.ActivityType
	if req.Type != models.ActivityType_ACTIVITY_TYPE_UNSPECIFIED {
		t := req.Type
		typ = &t
	}

	var dTyp *domain.ActivityType
	if typ != nil {
		t := pbTypeToDomain(*typ)
		dTyp = &t
	}

	items, err := a.svc.ListActivities(ctx, req.AthleteId, from, to, dTyp, req.Limit, req.Offset)
	if err != nil {
		return nil, toStatusErr(err)
	}

	out := make([]*models.Activity, 0, len(items))
	for _, it := range items {
		out = append(out, domainActivityToPB(it))
	}
	return &activity_api.ListMyActivitiesResponse{Items: out}, nil
}
