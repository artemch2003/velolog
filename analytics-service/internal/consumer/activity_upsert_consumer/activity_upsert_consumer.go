package activity_upsert_consumer

import (
	"context"
	"log/slog"
	"time"

	"github.com/segmentio/kafka-go"
)

type Processor interface {
	Handle(ctx context.Context, payload []byte) error
}

type ActivityUpsertConsumer struct {
	processor Processor
	brokers   []string
	topic     string
	dlqTopic  string
}

func NewActivityUpsertConsumer(p Processor, brokers []string, topic string, dlqTopic string) *ActivityUpsertConsumer {
	return &ActivityUpsertConsumer{
		processor: p,
		brokers:   brokers,
		topic:     topic,
		dlqTopic:  dlqTopic,
	}
}

func (c *ActivityUpsertConsumer) Consume(ctx context.Context) {
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:           c.brokers,
		GroupID:           "analytics-service",
		Topic:             c.topic,
		HeartbeatInterval: 3 * time.Second,
		SessionTimeout:    30 * time.Second,
	})
	defer r.Close()

	dlq := &kafka.Writer{
		Addr:  kafka.TCP(c.brokers...),
		Topic: c.dlqTopic,
	}
	defer dlq.Close()

	for {
		msg, err := r.ReadMessage(ctx)
		if err != nil {
			slog.Error("ActivityUpsertConsumer.consume error", "error", err.Error())
			continue
		}

		if err := c.processor.Handle(ctx, msg.Value); err != nil {
			slog.Error("ActivityUpsertConsumer.handle error", "error", err.Error())
			if err := dlq.WriteMessages(ctx, kafka.Message{
				Key:   msg.Key,
				Value: msg.Value,
				Time:  time.Now(),
			}); err != nil {
				slog.Error("ActivityUpsertConsumer.dlq write error", "error", err.Error())
			}
		}
	}
}
