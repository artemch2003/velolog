package bootstrap

import (
	api "github.com/artemch2003/activity-service/internal/api/activity_service_api"
	"github.com/artemch2003/activity-service/internal/services/activityservice"
)

func InitActivityServiceAPI(svc *activityservice.ActivityService) *api.ActivityServiceAPI {
	return api.NewActivityServiceAPI(svc)
}
