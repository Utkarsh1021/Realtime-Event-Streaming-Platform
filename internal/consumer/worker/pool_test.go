package worker

import (
	"context"
	"encoding/json"
	"sync"
	"testing"
	"time"

	"github.com/segmentio/kafka-go"
	"realtime-analytics-platform/internal/domain"
)

// MockMessageReader implements a fake kafka.Reader.
type MockMessageReader struct {
	fetchFunc  func(ctx context.Context) (kafka.Message, error)
	commitFunc func(ctx context.Context, msgs ...kafka.Message) error
}

func (m *MockMessageReader) FetchMessage(ctx context.Context) (kafka.Message, error) {
	if m.fetchFunc != nil {
		return m.fetchFunc(ctx)
	}
	return kafka.Message{}, nil
}

func (m *MockMessageReader) CommitMessages(ctx context.Context, msgs ...kafka.Message) error {
	if m.commitFunc != nil {
		return m.commitFunc(ctx, msgs...)
	}
	return nil
}

func (m *MockMessageReader) Close() error {
	return nil
}

// MockConsumerUsecase implements a fake database persistence layer.
type MockConsumerUsecase struct {
	storeFunc func(ctx context.Context, event *domain.Event) error
}

func (m *MockConsumerUsecase) StoreEvent(ctx context.Context, event *domain.Event) error {
	if m.storeFunc != nil {
		return m.storeFunc(ctx, event)
	}
	return nil
}

func TestWorkerPool_ProcessEventFlow(t *testing.T) {
	evt := domain.Event{
		UserID:    "user-x",
		EventType: "payment_success",
		Amount:    300.0,
		RequestID: "track-12345",
	}
	evtBytes, _ := json.Marshal(evt)

	var wg sync.WaitGroup
	wg.Add(1)

	fetched := false
	// Fetch one message, then block/wait
	mockReader := &MockMessageReader{
		fetchFunc: func(ctx context.Context) (kafka.Message, error) {
			if fetched {
				<-ctx.Done()
				return kafka.Message{}, ctx.Err()
			}
			fetched = true
			wg.Done()
			return kafka.Message{
				Topic: "event-stream",
				Value: evtBytes,
			}, nil
		},
		commitFunc: func(ctx context.Context, msgs ...kafka.Message) error {
			return nil
		},
	}

	storeCalled := false
	mockUsecase := &MockConsumerUsecase{
		storeFunc: func(ctx context.Context, event *domain.Event) error {
			storeCalled = true
			if event.UserID != "user-x" {
				t.Errorf("expected user-x, got %s", event.UserID)
			}
			if event.RequestID != "track-12345" {
				t.Errorf("expected RequestID track-12345, got %s", event.RequestID)
			}
			return nil
		},
	}

	pool := NewWorkerPool(mockReader, mockUsecase, 2, 50)
	ctx, cancel := context.WithCancel(context.Background())

	pool.Start(ctx)

	// Wait for worker pool to consume the single event
	wg.Wait()

	// Wait briefly for worker to complete the job
	time.Sleep(50 * time.Millisecond)

	// Shutdown
	cancel()
	pool.Stop()

	if !storeCalled {
		t.Error("expected usecase.StoreEvent to be called by worker")
	}
}
