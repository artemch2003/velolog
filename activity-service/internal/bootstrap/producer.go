package bootstrap

import (
	"fmt"
	"log"

	"github.com/artemch2003/activity-service/config"
	"github.com/artemch2003/activity-service/internal/kafka/producer"
)

func InitKafkaProducer(cfg *config.Config) *producer.Producer {
	brokers := []string{fmt.Sprintf("%s:%d", cfg.Kafka.Host, cfg.Kafka.Port)}
	p, err := producer.NewProducer(brokers, cfg.Kafka.ActivityUpsertTopic)
	if err != nil {
		log.Panicf("ошибка инициализации kafka producer, %v", err)
		panic(err)
	}
	return p
}
