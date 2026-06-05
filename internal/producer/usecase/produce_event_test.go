package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/segmentio/kafka-go"
	"realtime-analytics-platform/internal/domain"
)

// MockKafkaWriter mocks the infra.MessageWriter.
type MockKafkaWriter struct {
	writeFunc func(ctx context.Context, msgs ...kafka.Message) error
}

func (m *MockKafkaWriter) WriteMessages(ctx context.Context, msgs ...kafka.Message) error {
	if m.writeFunc != nil {
		return m.writeFunc(ctx, msgs...)
	}
	return nil
}

func (m *MockKafkaWriter) Close() error {
	return nil
}

func TestPublishEvent_Success(t *testing.T) {
	called := false
	mockWriter := &MockKafkaWriter{
		writeFunc: func(ctx context.Context, msgs ...kafka.Message) error {
			called = true
			if len(msgs) != 1 {
				t.Fatalf("expected 1 message, got %d", len(msgs))
			}
			if string(msgs[0].Key) != "test-user-123" {
				t.Errorf("expected message key test-user-123, got %s", string(msgs[0].Key))
			}
			return nil
		},
	}

	uc := NewEventUsecase(mockWriter)
	event := &domain.Event{
		UserID:    "test-user-123",
		EventType: "payment_success",
		Amount:    250.00,
	}

	err := uc.PublishEvent(context.Background(), event)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if !called {
		t.Error("expected Kafka writeFunc to be called")
	}
}

func TestPublishEvent_KafkaFailure(t *testing.T) {
	mockWriter := &MockKafkaWriter{
		writeFunc: func(ctx context.Context, msgs ...kafka.Message) error {
			return errors.New("kafka cluster is down")
		},
	}

	uc := NewEventUsecase(mockWriter)
	event := &domain.Event{
		UserID:    "test-user-123",
		EventType: "click_button",
		Amount:    0.0,
	}

	err := uc.PublishEvent(context.Background(), event)
	if err == nil {
		t.Error("expected usecase error when kafka returns error, got nil")
	}
}
