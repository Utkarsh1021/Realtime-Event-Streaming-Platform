package usecase

import (
	"context"
	"errors"
	"testing"
)

// MockAnalyticsRepository mocks the repository.AnalyticsRepository interface.
type MockAnalyticsRepository struct {
	getEventStatsFunc   func(ctx context.Context) (int64, map[string]int64, error)
	getPaymentStatsFunc func(ctx context.Context) (float64, int64, error)
	getUserStatsFunc    func(ctx context.Context) (int64, error)
}

func (m *MockAnalyticsRepository) GetEventStats(ctx context.Context) (int64, map[string]int64, error) {
	if m.getEventStatsFunc != nil {
		return m.getEventStatsFunc(ctx)
	}
	return 0, nil, nil
}

func (m *MockAnalyticsRepository) GetPaymentStats(ctx context.Context) (float64, int64, error) {
	if m.getPaymentStatsFunc != nil {
		return m.getPaymentStatsFunc(ctx)
	}
	return 0.0, 0, nil
}

func (m *MockAnalyticsRepository) GetUserStats(ctx context.Context) (int64, error) {
	if m.getUserStatsFunc != nil {
		return m.getUserStatsFunc(ctx)
	}
	return 0, nil
}

func TestGetEvents_Success(t *testing.T) {
	mockRepo := &MockAnalyticsRepository{
		getEventStatsFunc: func(ctx context.Context) (int64, map[string]int64, error) {
			return 150, map[string]int64{"payment_success": 50, "user_login": 100}, nil
		},
	}

	uc := NewAnalyticsUsecase(mockRepo)
	res, err := uc.GetEvents(context.Background())
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if res.TotalEvents != 150 {
		t.Errorf("expected 150 total events, got %d", res.TotalEvents)
	}
	if res.Breakdown["payment_success"] != 50 {
		t.Errorf("expected 50 payment_success, got %d", res.Breakdown["payment_success"])
	}
}

func TestGetEvents_DatabaseError(t *testing.T) {
	mockRepo := &MockAnalyticsRepository{
		getEventStatsFunc: func(ctx context.Context) (int64, map[string]int64, error) {
			return 0, nil, errors.New("db error")
		},
	}

	uc := NewAnalyticsUsecase(mockRepo)
	_, err := uc.GetEvents(context.Background())
	if err == nil {
		t.Error("expected error, got nil")
	}
}

func TestGetPayments_Success(t *testing.T) {
	mockRepo := &MockAnalyticsRepository{
		getPaymentStatsFunc: func(ctx context.Context) (float64, int64, error) {
			return 15000.50, 25, nil
		},
	}

	uc := NewAnalyticsUsecase(mockRepo)
	res, err := uc.GetPayments(context.Background())
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if res.TotalPayments != 15000.50 {
		t.Errorf("expected 15000.50 total payments, got %f", res.TotalPayments)
	}
	if res.PaymentCount != 25 {
		t.Errorf("expected 25 payments count, got %d", res.PaymentCount)
	}
}

func TestGetUsers_Success(t *testing.T) {
	mockRepo := &MockAnalyticsRepository{
		getUserStatsFunc: func(ctx context.Context) (int64, error) {
			return 12, nil
		},
	}

	uc := NewAnalyticsUsecase(mockRepo)
	res, err := uc.GetUsers(context.Background())
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if res.ActiveUsers != 12 {
		t.Errorf("expected 12 active users, got %d", res.ActiveUsers)
	}
}
