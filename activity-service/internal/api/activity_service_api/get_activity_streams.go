package activity_service_api

import (
	"context"
	"strings"

	"github.com/artemch2003/activity-service/internal/pb/activity_api"
	"github.com/artemch2003/activity-service/internal/pb/models"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (a *ActivityServiceAPI) GetActivityStreams(ctx context.Context, req *activity_api.GetActivityStreamsRequest) (*activity_api.GetActivityStreamsResponse, error) {
	if err := a.mustPing(); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}

	st, err := a.svc.GetStreams(ctx, req.ActivityId)
	if err != nil {
		return nil, toStatusErr(err)
	}

	pbStreams := domainStreamsToPB(st)

	// keys=hr,power_w,... — фильтруем поля в ответе.
	keys := strings.TrimSpace(req.Keys)
	if keys == "" {
		return &activity_api.GetActivityStreamsResponse{Streams: pbStreams}, nil
	}
	set := map[string]bool{}
	for _, k := range strings.Split(keys, ",") {
		k = strings.TrimSpace(k)
		if k != "" {
			set[k] = true
		}
	}
	out := &models.ActivityStreams{ActivityId: pbStreams.ActivityId, SamplingSec: pbStreams.SamplingSec}
	if set["hr"] {
		out.Hr = pbStreams.Hr
	}
	if set["power_w"] {
		out.PowerW = pbStreams.PowerW
	}
	if set["speed_mps"] {
		out.SpeedMps = pbStreams.SpeedMps
	}
	if set["cadence_rpm"] {
		out.CadenceRpm = pbStreams.CadenceRpm
	}
	if set["altitude_m"] {
		out.AltitudeM = pbStreams.AltitudeM
	}
	if set["t_sec"] {
		out.TSec = pbStreams.TSec
	}
	return &activity_api.GetActivityStreamsResponse{Streams: out}, nil
}
