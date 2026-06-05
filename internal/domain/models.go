package domain

import "time"

// Event represents a streaming event inside the system.
type Event struct {
	ID        int64     `json:"id" db:"id"`
	UserID    string    `json:"user_id" db:"user_id" binding:"required"`
	EventType string    `json:"event_type" db:"event_type" binding:"required"`
	Amount    float64   `json:"amount" db:"amount"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	RequestID string    `json:"request_id"`
}

// EventsResponse represents the payload returned by GET /analytics/events.
type EventsResponse struct {
	TotalEvents int64            `json:"total_events"`
	Breakdown   map[string]int64 `json:"breakdown"`
}

// PaymentsResponse represents the payload returned by GET /analytics/payments.
type PaymentsResponse struct {
	TotalPayments float64 `json:"total_payments"`
	PaymentCount  int64   `json:"payment_count"`
}

// UsersResponse represents the payload returned by GET /analytics/users.
type UsersResponse struct {
	ActiveUsers int64 `json:"active_users"`
}
