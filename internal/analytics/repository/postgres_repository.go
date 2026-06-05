package repository

import (
	"context"
	"database/sql"
)

// AnalyticsRepository defines the interface for database queries.
type AnalyticsRepository interface {
	GetEventStats(ctx context.Context) (int64, map[string]int64, error)
	GetPaymentStats(ctx context.Context) (float64, int64, error)
	GetUserStats(ctx context.Context) (int64, error)
}

type postgresRepository struct {
	db *sql.DB
}

// NewPostgresRepository builds an instance of postgresRepository.
func NewPostgresRepository(db *sql.DB) AnalyticsRepository {
	return &postgresRepository{
		db: db,
	}
}

// GetEventStats counts total rows in events and retrieves counts grouped by event_type.
func (r *postgresRepository) GetEventStats(ctx context.Context) (int64, map[string]int64, error) {
	var total int64
	err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM events").Scan(&total)
	if err != nil {
		return 0, nil, err
	}

	rows, err := r.db.QueryContext(ctx, "SELECT event_type, COUNT(*) FROM events GROUP BY event_type")
	if err != nil {
		return 0, nil, err
	}
	defer rows.Close()

	breakdown := make(map[string]int64)
	for rows.Next() {
		var eventType string
		var count int64
		if err := rows.Scan(&eventType, &count); err != nil {
			return 0, nil, err
		}
		breakdown[eventType] = count
	}

	return total, breakdown, nil
}

// GetPaymentStats sums payment amounts and counts payment successes.
func (r *postgresRepository) GetPaymentStats(ctx context.Context) (float64, int64, error) {
	var totalAmount float64
	var count int64

	// Filtering specifically on payment_success event type
	query := `
		SELECT COALESCE(SUM(amount), 0.0), COUNT(*) 
		FROM events 
		WHERE event_type = 'payment_success'
	`
	err := r.db.QueryRowContext(ctx, query).Scan(&totalAmount, &count)
	if err != nil {
		return 0.0, 0, err
	}

	return totalAmount, count, nil
}

// GetUserStats calculates the distinct user_id count.
func (r *postgresRepository) GetUserStats(ctx context.Context) (int64, error) {
	var count int64
	err := r.db.QueryRowContext(ctx, "SELECT COUNT(DISTINCT user_id) FROM events").Scan(&count)
	if err != nil {
		return 0, err
	}
	return count, nil
}
