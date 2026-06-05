package usecase

import (
	"context"
	"time"

	"realtime-analytics-platform/internal/analytics/repository"
	"realtime-analytics-platform/internal/domain"
	"realtime-analytics-platform/internal/metrics"
)

// AnalyticsUsecase handles formatting and logic processing for analytics queries.
type AnalyticsUsecase interface {
	GetEvents(ctx context.Context) (*domain.EventsResponse, error)
	GetPayments(ctx context.Context) (*domain.PaymentsResponse, error)
	GetUsers(ctx context.Context) (*domain.UsersResponse, error)
}

type analyticsUsecase struct {
	repo repository.AnalyticsRepository
}

// NewAnalyticsUsecase constructs an instance of analyticsUsecase.
func NewAnalyticsUsecase(repo repository.AnalyticsRepository) AnalyticsUsecase {
	return &analyticsUsecase{
		repo: repo,
	}
}

func (u *analyticsUsecase) GetEvents(ctx context.Context) (*domain.EventsResponse, error) {
	startTime := time.Now()
	total, breakdown, err := u.repo.GetEventStats(ctx)
	duration := time.Since(startTime).Seconds()
	metrics.ProcessingTime.WithLabelValues("db_get_events").Observe(duration)

	if err != nil {
		return nil, err
	}

	return &domain.EventsResponse{
		TotalEvents: total,
		Breakdown:   breakdown,
	}, nil
}

func (u *analyticsUsecase) GetPayments(ctx context.Context) (*domain.PaymentsResponse, error) {
	startTime := time.Now()
	total, count, err := u.repo.GetPaymentStats(ctx)
	duration := time.Since(startTime).Seconds()
	metrics.ProcessingTime.WithLabelValues("db_get_payments").Observe(duration)

	if err != nil {
		return nil, err
	}

	return &domain.PaymentsResponse{
		TotalPayments: total,
		PaymentCount:  count,
	}, nil
}

func (u *analyticsUsecase) GetUsers(ctx context.Context) (*domain.UsersResponse, error) {
	startTime := time.Now()
	count, err := u.repo.GetUserStats(ctx)
	duration := time.Since(startTime).Seconds()
	metrics.ProcessingTime.WithLabelValues("db_get_users").Observe(duration)

	if err != nil {
		return nil, err
	}

	return &domain.UsersResponse{
		ActiveUsers: count,
	}, nil
}
