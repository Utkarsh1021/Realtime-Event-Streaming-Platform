package delivery

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"realtime-analytics-platform/internal/domain"
	"realtime-analytics-platform/internal/metrics"
)

// MockAnalyticsUsecase mocks the usecase.AnalyticsUsecase interface.
type MockAnalyticsUsecase struct {
	getEventsFunc   func(ctx context.Context) (*domain.EventsResponse, error)
	getPaymentsFunc func(ctx context.Context) (*domain.PaymentsResponse, error)
	getUsersFunc    func(ctx context.Context) (*domain.UsersResponse, error)
}

func (m *MockAnalyticsUsecase) GetEvents(ctx context.Context) (*domain.EventsResponse, error) {
	if m.getEventsFunc != nil {
		return m.getEventsFunc(ctx)
	}
	return nil, nil
}

func (m *MockAnalyticsUsecase) GetPayments(ctx context.Context) (*domain.PaymentsResponse, error) {
	if m.getPaymentsFunc != nil {
		return m.getPaymentsFunc(ctx)
	}
	return nil, nil
}

func (m *MockAnalyticsUsecase) GetUsers(ctx context.Context) (*domain.UsersResponse, error) {
	if m.getUsersFunc != nil {
		return m.getUsersFunc(ctx)
	}
	return nil, nil
}

func TestGetEventsAPI_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	metrics.RegisterMetrics()

	mockUsecase := &MockAnalyticsUsecase{
		getEventsFunc: func(ctx context.Context) (*domain.EventsResponse, error) {
			return &domain.EventsResponse{
				TotalEvents: 100,
				Breakdown:   map[string]int64{"test_type": 100},
			}, nil
		},
	}

	handler := NewHttpHandler(mockUsecase)
	router := gin.New()
	handler.RegisterRoutes(router, "analytics-test")

	req := httptest.NewRequest(http.MethodGet, "/analytics/events", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Errorf("expected HTTP 200 OK, got %d", resp.Code)
	}
}

func TestGetPaymentsAPI_Failure(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockUsecase := &MockAnalyticsUsecase{
		getPaymentsFunc: func(ctx context.Context) (*domain.PaymentsResponse, error) {
			return nil, errors.New("failed to fetch database aggregates")
		},
	}

	handler := NewHttpHandler(mockUsecase)
	router := gin.New()
	handler.RegisterRoutes(router, "analytics-test")

	req := httptest.NewRequest(http.MethodGet, "/analytics/payments", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusInternalServerError {
		t.Errorf("expected HTTP 500 Internal Server Error, got %d", resp.Code)
	}
}

func TestGetUsersAPI_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockUsecase := &MockAnalyticsUsecase{
		getUsersFunc: func(ctx context.Context) (*domain.UsersResponse, error) {
			return &domain.UsersResponse{
				ActiveUsers: 50,
			}, nil
		},
	}

	handler := NewHttpHandler(mockUsecase)
	router := gin.New()
	handler.RegisterRoutes(router, "analytics-test")

	req := httptest.NewRequest(http.MethodGet, "/analytics/users", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Errorf("expected HTTP 200 OK, got %d", resp.Code)
	}
}
