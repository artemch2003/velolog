package activity_service_api

import (
	"context"
	"errors"
	"time"

	domain "github.com/artemch2003/activity-service/internal/models"
	"github.com/artemch2003/activity-service/internal/pb/activity_api"
	"github.com/artemch2003/activity-service/internal/pb/models"
	"github.com/artemch2003/activity-service/internal/storage/pgstorage"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ActivityService interface {
	Ping() error
	UpsertActivity(ctx context.Context, in domain.UpsertActivityInput) (string, error)
	Replay(ctx context.Context, activityID string) error
	GetActivity(ctx context.Context, activityID string) (*domain.Activity, error)
	ListActivities(ctx context.Context, athleteID string, from, to *time.Time, typ *domain.ActivityType, limit, offset int64) ([]*domain.Activity, error)
	GetStreams(ctx context.Context, activityID string) (*domain.ActivityStreams, error)
}

type ActivityServiceAPI struct {
	activity_api.UnimplementedActivityServiceServer
	svc ActivityService
}

func NewActivityServiceAPI(svc ActivityService) *ActivityServiceAPI {
	return &ActivityServiceAPI{svc: svc}
}

func (a *ActivityServiceAPI) mustPing() error {
	return a.svc.Ping()
}

func toStatusErr(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgstorage.ErrNotFound) {
		return status.Error(codes.NotFound, "not found")
	}
	// Валидации и “пользовательские” ошибки пока маппим на InvalidArgument по эвристике.
	// (Как только вынесем доменные ошибки — будет чётче.)
	return status.Error(codes.InvalidArgument, err.Error())
}

func pbTypeToDomain(t models.ActivityType) domain.ActivityType {
	switch t {
	case models.ActivityType_ACTIVITY_TYPE_RIDE:
		return domain.ActivityTypeRide
	case models.ActivityType_ACTIVITY_TYPE_RUN:
		return domain.ActivityTypeRun
	case models.ActivityType_ACTIVITY_TYPE_SWIM:
		return domain.ActivityTypeSwim
	case models.ActivityType_ACTIVITY_TYPE_STRENGTH:
		return domain.ActivityTypeStrength
	case models.ActivityType_ACTIVITY_TYPE_OTHER:
		return domain.ActivityTypeOther
	default:
		return ""
	}
}

func domainTypeToPB(t domain.ActivityType) models.ActivityType {
	switch t {
	case domain.ActivityTypeRide:
		return models.ActivityType_ACTIVITY_TYPE_RIDE
	case domain.ActivityTypeRun:
		return models.ActivityType_ACTIVITY_TYPE_RUN
	case domain.ActivityTypeSwim:
		return models.ActivityType_ACTIVITY_TYPE_SWIM
	case domain.ActivityTypeStrength:
		return models.ActivityType_ACTIVITY_TYPE_STRENGTH
	case domain.ActivityTypeOther:
		return models.ActivityType_ACTIVITY_TYPE_OTHER
	default:
		return models.ActivityType_ACTIVITY_TYPE_UNSPECIFIED
	}
}

func pbActivityToDomain(a *models.Activity) domain.Activity {
	if a == nil {
		return domain.Activity{}
	}
	return domain.Activity{
		ActivityID:     a.ActivityId,
		AthleteID:      a.AthleteId,
		Type:           pbTypeToDomain(a.Type),
		Name:           a.Name,
		StartTime:      a.StartTime,
		DurationSec:    a.DurationSec,
		DistanceM:      a.DistanceM,
		ElevationM:     a.ElevationM,
		AvgHr:          a.AvgHr,
		MaxHr:          a.MaxHr,
		AvgPowerW:      a.AvgPowerW,
		MaxPowerW:      a.MaxPowerW,
		CaloriesKcal:   a.CaloriesKcal,
		Source:         a.Source,
		IdempotencyKey: a.IdempotencyKey,
		CreatedAt:      a.CreatedAt,
		UpdatedAt:      a.UpdatedAt,
	}
}

func domainActivityToPB(a *domain.Activity) *models.Activity {
	if a == nil {
		return nil
	}
	return &models.Activity{
		ActivityId:     a.ActivityID,
		AthleteId:      a.AthleteID,
		Type:           domainTypeToPB(a.Type),
		Name:           a.Name,
		StartTime:      a.StartTime,
		DurationSec:    a.DurationSec,
		DistanceM:      a.DistanceM,
		ElevationM:     a.ElevationM,
		AvgHr:          a.AvgHr,
		MaxHr:          a.MaxHr,
		AvgPowerW:      a.AvgPowerW,
		MaxPowerW:      a.MaxPowerW,
		CaloriesKcal:   a.CaloriesKcal,
		Source:         a.Source,
		IdempotencyKey: a.IdempotencyKey,
		CreatedAt:      a.CreatedAt,
		UpdatedAt:      a.UpdatedAt,
	}
}

func pbStreamsToDomain(s *models.ActivityStreams) *domain.ActivityStreams {
	if s == nil {
		return nil
	}
	return &domain.ActivityStreams{
		ActivityID:  s.ActivityId,
		SamplingSec: s.SamplingSec,
		Hr:          s.Hr,
		PowerW:      s.PowerW,
		SpeedMps:    s.SpeedMps,
		CadenceRpm:  s.CadenceRpm,
		AltitudeM:   s.AltitudeM,
		TSec:        s.TSec,
	}
}

func domainStreamsToPB(s *domain.ActivityStreams) *models.ActivityStreams {
	if s == nil {
		return nil
	}
	return &models.ActivityStreams{
		ActivityId:  s.ActivityID,
		SamplingSec: s.SamplingSec,
		Hr:          s.Hr,
		PowerW:      s.PowerW,
		SpeedMps:    s.SpeedMps,
		CadenceRpm:  s.CadenceRpm,
		AltitudeM:   s.AltitudeM,
		TSec:        s.TSec,
	}
}
