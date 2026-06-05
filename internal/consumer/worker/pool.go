package worker

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"time"

	"github.com/segmentio/kafka-go"
	"realtime-analytics-platform/internal/consumer/usecase"
	"realtime-analytics-platform/internal/domain"
	infraKafka "realtime-analytics-platform/internal/kafka"
	"realtime-analytics-platform/internal/logger"
	"realtime-analytics-platform/internal/metrics"
)

// WorkerPool manages the concurrency layer for consuming Kafka messages.
type WorkerPool struct {
	reader     infraKafka.MessageReader
	usecase    usecase.ConsumerUsecase
	jobsChan   chan kafka.Message
	wg         sync.WaitGroup
	workers    int
	maxRetries int
}

// NewWorkerPool instantiates a WorkerPool with the configured workers and queue size.
func NewWorkerPool(reader infraKafka.MessageReader, usecase usecase.ConsumerUsecase, workers, queueSize int) *WorkerPool {
	return &WorkerPool{
		reader:     reader,
		usecase:    usecase,
		jobsChan:   make(chan kafka.Message, queueSize),
		workers:    workers,
		maxRetries: 5,
	}
}

// Start launches the workers and runs the Kafka ingestion loop.
func (wp *WorkerPool) Start(ctx context.Context) {
	// 1. Launch worker goroutines
	for i := 1; i <= wp.workers; i++ {
		wp.wg.Add(1)
		go wp.worker(ctx, i)
	}

	logger.Info("Worker pool started", "workers_count", wp.workers)

	// 2. Run Kafka ingestion loop
	go func() {
		for {
			select {
			case <-ctx.Done():
				logger.Info("Ingestion loop terminated via context cancellation.")
				close(wp.jobsChan)
				return
			default:
				// FetchMessage blocks waiting for messages. Safe for context cancellation.
				msg, err := wp.reader.FetchMessage(ctx)
				if err != nil {
					if errors.Is(err, context.Canceled) {
						continue
					}
					logger.Error("Error fetching message from Kafka", err)
					time.Sleep(2 * time.Second) // prevent log flooding
					continue
				}

				metrics.KafkaMessagesConsumed.WithLabelValues(msg.Topic, "received").Inc()

				// Dispatch message to worker queue
				select {
				case wp.jobsChan <- msg:
					// Job dispatched
				case <-ctx.Done():
					logger.Info("Context cancelled. Draining message dispatch queue.")
					close(wp.jobsChan)
					return
				}
			}
		}
	}()
}

// Stop waits for all worker goroutines to finish current tasks.
func (wp *WorkerPool) Stop() {
	logger.Info("Shutting down worker pool. Waiting for active jobs to drain...")
	wp.wg.Wait()
	logger.Info("Worker pool stopped successfully.")
}

func (wp *WorkerPool) worker(ctx context.Context, id int) {
	defer wp.wg.Done()

	for msg := range wp.jobsChan {
		var event domain.Event
		err := json.Unmarshal(msg.Value, &event)
		if err != nil {
			logger.Error("Failed to parse event JSON", err, "worker_id", id)
			metrics.KafkaMessagesConsumed.WithLabelValues(msg.Topic, "corrupted").Inc()
			// Commit offset to avoid blocking partition
			if commitErr := wp.reader.CommitMessages(ctx, msg); commitErr != nil {
				logger.Error("Failed to commit offset for corrupted payload", commitErr, "worker_id", id)
			}
			continue
		}

		// Inject Request ID from event into job context for tracing
		jobCtx := ctx
		if event.RequestID != "" {
			jobCtx = context.WithValue(ctx, logger.RequestIDKey, event.RequestID)
		}
		ctxLogger := logger.ForContext(jobCtx)

		// Process event with backoff retry
		err = wp.processWithRetry(jobCtx, id, &event)
		if err != nil {
			ctxLogger.Error("Worker failed to store event after max retries", "error", err, 
				"worker_id", id, 
				"user_id", event.UserID,
			)
			metrics.KafkaMessagesConsumed.WithLabelValues(msg.Topic, "fail").Inc()
		} else {
			ctxLogger.Info("Worker successfully stored event", 
				"worker_id", id, 
				"user_id", event.UserID, 
				"event_type", event.EventType,
			)
			metrics.KafkaMessagesConsumed.WithLabelValues(msg.Topic, "success").Inc()
		}

		// Commit offset manually after processing
		startTime := time.Now()
		err = wp.reader.CommitMessages(ctx, msg)
		duration := time.Since(startTime).Seconds()
		metrics.ProcessingTime.WithLabelValues("kafka_commit").Observe(duration)

		if err != nil {
			ctxLogger.Error("Failed to commit offset for message", "error", err, "worker_id", id)
		}
	}
}

func (wp *WorkerPool) processWithRetry(ctx context.Context, workerID int, event *domain.Event) error {
	var err error
	backoff := 100 * time.Millisecond
	ctxLogger := logger.ForContext(ctx)

	for i := 0; i < wp.maxRetries; i++ {
		err = wp.usecase.StoreEvent(ctx, event)
		if err == nil {
			return nil
		}

		ctxLogger.Warn("Database insert failed. Retrying with backoff...",
			"worker_id", workerID,
			"attempt", i+1,
			"backoff_ms", backoff.Milliseconds(),
			"error", err.Error(),
		)

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(backoff):
			backoff *= 2
		}
	}

	return err
}
