package usecase

import (
	"context"
	"database/sql"
	"time"

	"realtime-analytics-platform/internal/domain"
	"realtime-analytics-platform/internal/metrics"
)

// ConsumerUsecase defines the interface for consumer storage actions.
type ConsumerUsecase interface {
	StoreEvent(ctx context.Context, event *domain.Event) error
}

type consumerUsecase struct {
	db *sql.DB
}

// NewConsumerUsecase builds an instance of ConsumerUsecase.
func NewConsumerUsecase(db *sql.DB) ConsumerUsecase {
	return &consumerUsecase{
		db: db,
	}
}

// StoreEvent inserts a new record into the postgres database and updates monitoring metrics.
func (u *consumerUsecase) StoreEvent(ctx context.Context, event *domain.Event) error {
	startTime := time.Now()

	query := `
		INSERT INTO events (user_id, event_type, amount, created_at)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`

	err := u.db.QueryRowContext(ctx, query, event.UserID, event.EventType, event.Amount, event.CreatedAt).Scan(&event.ID)
	duration := time.Since(startTime).Seconds()
	metrics.ProcessingTime.WithLabelValues("db_insert").Observe(duration)

	if err != nil {
		metrics.DBInserts.WithLabelValues("fail").Inc()
		return err
	}

	metrics.DBInserts.WithLabelValues("success").Inc()
	return nil
}
