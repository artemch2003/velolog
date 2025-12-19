package bootstrap

import (
	"fmt"

	"github.com/artemch2003/analytics-service/config"
	"github.com/artemch2003/analytics-service/internal/consumer/activity_upsert_consumer"
	processor "github.com/artemch2003/analytics-service/internal/services/processors/activity_upsert_processor"
)

func InitActivityUpsertConsumer(cfg *config.Config, p *processor.ActivityUpsertProcessor) *activity_upsert_consumer.ActivityUpsertConsumer {
	brokers := []string{fmt.Sprintf("%s:%d", cfg.Kafka.Host, cfg.Kafka.Port)}
	return activity_upsert_consumer.NewActivityUpsertConsumer(p, brokers, cfg.Kafka.ActivityUpsertTopic, cfg.Kafka.ActivityDLQTopic)
}
