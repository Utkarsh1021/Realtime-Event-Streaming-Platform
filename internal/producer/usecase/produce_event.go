package usecase

import (
	"context"
	"encoding/json"
	"time"

	"github.com/segmentio/kafka-go"
	"realtime-analytics-platform/internal/domain"
	infraKafka "realtime-analytics-platform/internal/kafka"
	"realtime-analytics-platform/internal/metrics"
)

// EventUsecase defines the interface for event business operations.
type EventUsecase interface {
	PublishEvent(ctx context.Context, event *domain.Event) error
}

type eventUsecase struct {
	writer infraKafka.MessageWriter
}

// NewEventUsecase creates a new instance of EventUsecase.
func NewEventUsecase(writer infraKafka.MessageWriter) EventUsecase {
	return &eventUsecase{
		writer: writer,
	}
}

// PublishEvent sets the timestamp, marshals the event, writes it to Kafka, and records execution metrics.
func (u *eventUsecase) PublishEvent(ctx context.Context, event *domain.Event) error {
	event.CreatedAt = time.Now().UTC()
	payload, err := json.Marshal(event)
	if err != nil {
		return err
	}

	startTime := time.Now()
	err = u.writer.WriteMessages(ctx, kafka.Message{
		Key:   []byte(event.UserID),
		Value: payload,
	})
	duration := time.Since(startTime).Seconds()
	metrics.ProcessingTime.WithLabelValues("kafka_produce").Observe(duration)

	if err != nil {
		metrics.KafkaMessagesProduced.WithLabelValues(event.EventType, "fail").Inc()
		return err
	}

	metrics.KafkaMessagesProduced.WithLabelValues(event.EventType, "success").Inc()
	return nil
}
