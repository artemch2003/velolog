package bootstrap

import (
	api "github.com/artemch2003/analytics-service/internal/api/analytics_service_api"
	"github.com/artemch2003/analytics-service/internal/services/analyticsservice"
)

func InitAnalyticsServiceAPI(svc *analyticsservice.AnalyticsService) *api.AnalyticsServiceAPI {
	return api.NewAnalyticsServiceAPI(svc)
}
