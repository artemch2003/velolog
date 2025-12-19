package producer

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/segmentio/kafka-go"
)

type Producer struct {
	w     *kafka.Writer
	topic string
}

func NewProducer(brokers []string, topic string) (*Producer, error) {
	if topic == "" {
		return nil, fmt.Errorf("topic is empty")
	}
	w := &kafka.Writer{
		Addr:     kafka.TCP(brokers...),
		Topic:    topic,
		Balancer: &kafka.LeastBytes{},
	}
	return &Producer{w: w, topic: topic}, nil
}

func (p *Producer) Close() error {
	return p.w.Close()
}

type ActivityUpsertEvent struct {
	EventID    string `json:"event_id"`
	EventType  string `json:"event_type"`
	TS         string `json:"ts"`
	AthleteID  string `json:"athlete_id"`
	ActivityID string `json:"activity_id"`
	Version    int64  `json:"version"`
}

func (p *Producer) PublishActivityUpsert(ctx context.Context, e ActivityUpsertEvent) error {
	if e.EventType == "" {
		e.EventType = "activity.upsert"
	}
	if e.TS == "" {
		e.TS = time.Now().UTC().Format(time.RFC3339)
	}

	b, err := json.Marshal(e)
	if err != nil {
		return fmt.Errorf("marshal event: %w", err)
	}

	return p.w.WriteMessages(ctx, kafka.Message{
		Key:   []byte(e.ActivityID),
		Value: b,
	})
}


