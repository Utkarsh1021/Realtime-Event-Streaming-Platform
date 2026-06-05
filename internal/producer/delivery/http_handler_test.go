package delivery

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"realtime-analytics-platform/internal/domain"
	"realtime-analytics-platform/internal/metrics"
)

// MockEventUsecase mocks the usecase.EventUsecase interface.
type MockEventUsecase struct {
	publishFunc func(ctx context.Context, event *domain.Event) error
}

func (m *MockEventUsecase) PublishEvent(ctx context.Context, event *domain.Event) error {
	if m.publishFunc != nil {
		return m.publishFunc(ctx, event)
	}
	return nil
}

func TestPublishEventAPI_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	metrics.RegisterMetrics()

	mockUsecase := &MockEventUsecase{
		publishFunc: func(ctx context.Context, event *domain.Event) error {
			return nil
		},
	}

	handler := NewHttpHandler(mockUsecase)
	router := gin.New()
	handler.RegisterRoutes(router, "producer-test")

	payload := `{"user_id":"u-999","event_type":"payment_success","amount":75.50}`
	req := httptest.NewRequest(http.MethodPost, "/events", bytes.NewBufferString(payload))
	req.Header.Set("Content-Type", "application/json")

	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusAccepted {
		t.Errorf("expected HTTP 202 Accepted, got %d", resp.Code)
	}

	reqID := resp.Header().Get("X-Request-ID")
	if reqID == "" {
		t.Error("expected X-Request-ID header to be populated by middleware")
	}
}

func TestPublishEventAPI_ValidationError(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockUsecase := &MockEventUsecase{}
	handler := NewHttpHandler(mockUsecase)
	router := gin.New()
	handler.RegisterRoutes(router, "producer-test")

	// Payload missing required "user_id"
	payload := `{"event_type":"payment_success","amount":75.50}`
	req := httptest.NewRequest(http.MethodPost, "/events", bytes.NewBufferString(payload))
	req.Header.Set("Content-Type", "application/json")

	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusBadRequest {
		t.Errorf("expected HTTP 400 Bad Request, got %d", resp.Code)
	}
}

func TestPublishEventAPI_ServerFailure(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockUsecase := &MockEventUsecase{
		publishFunc: func(ctx context.Context, event *domain.Event) error {
			return errors.New("kafka cluster is unreachable")
		},
	}

	handler := NewHttpHandler(mockUsecase)
	router := gin.New()
	handler.RegisterRoutes(router, "producer-test")

	payload := `{"user_id":"u-999","event_type":"payment_success","amount":75.50}`
	req := httptest.NewRequest(http.MethodPost, "/events", bytes.NewBufferString(payload))
	req.Header.Set("Content-Type", "application/json")

	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusInternalServerError {
		t.Errorf("expected HTTP 500 Internal Server Error, got %d", resp.Code)
	}
}
