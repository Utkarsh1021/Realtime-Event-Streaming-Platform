package delivery

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"realtime-analytics-platform/internal/domain"
	"realtime-analytics-platform/internal/logger"
	"realtime-analytics-platform/internal/metrics"
	"realtime-analytics-platform/internal/producer/usecase"
)

// HttpHandler wraps the usecase for handling API traffic.
type HttpHandler struct {
	usecase usecase.EventUsecase
}

// NewHttpHandler creates a HTTP delivery handler.
func NewHttpHandler(uc usecase.EventUsecase) *HttpHandler {
	return &HttpHandler{
		usecase: uc,
	}
}

// RequestIDMiddleware injects a unique UUID into the request header and context.
func RequestIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		reqID := c.GetHeader("X-Request-ID")
		if reqID == "" {
			reqID = uuid.New().String()
		}
		c.Header("X-Request-ID", reqID)

		// Set request ID in Gin context and standard Context
		c.Set(string(logger.RequestIDKey), reqID)
		ctx := context.WithValue(c.Request.Context(), logger.RequestIDKey, reqID)
		c.Request = c.Request.WithContext(ctx)

		c.Next()
	}
}

// StructuredLoggingMiddleware logs request metadata using structured slog.
func StructuredLoggingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		startTime := time.Now()
		c.Next()
		latency := time.Since(startTime)

		ctxLogger := logger.ForContext(c.Request.Context())
		ctxLogger.Info("handled request",
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"status", c.Writer.Status(),
			"latency_ms", latency.Milliseconds(),
			"client_ip", c.ClientIP(),
		)
	}
}

// MetricsMiddleware updates Prometheus counter and histogram metrics.
func MetricsMiddleware(serviceName string) gin.HandlerFunc {
	return func(c *gin.Context) {
		startTime := time.Now()
		c.Next()
		duration := time.Since(startTime).Seconds()
		status := strconv.Itoa(c.Writer.Status())

		metrics.APIRequestCounter.WithLabelValues(serviceName, c.Request.Method, c.Request.URL.Path, status).Inc()
		metrics.ProcessingTime.WithLabelValues(serviceName + "_api").Observe(duration)
	}
}

// RegisterRoutes sets up all routing configurations on the Gin Engine.
func (h *HttpHandler) RegisterRoutes(r *gin.Engine, serviceName string) {
	r.Use(gin.Recovery())
	r.Use(RequestIDMiddleware())
	r.Use(StructuredLoggingMiddleware())
	r.Use(MetricsMiddleware(serviceName))

	// Health checking
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "healthy"})
	})

	// Prometheus scraping endpoint
	r.GET("/metrics", gin.WrapH(promhttp.Handler()))

	// Event ingestion
	r.POST("/events", h.PublishEvent)
}

// PublishEvent receives HTTP requests, runs model binding/validation, and calls the usecase to stream the event.
func (h *HttpHandler) PublishEvent(c *gin.Context) {
	var event domain.Event
	if err := c.ShouldBindJSON(&event); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body: " + err.Error()})
		return
	}

	ctx := c.Request.Context()
	ctxLogger := logger.ForContext(ctx)

	// Extract Request ID from context and assign to the event
	if reqID, ok := ctx.Value(logger.RequestIDKey).(string); ok {
		event.RequestID = reqID
	}

	if err := h.usecase.PublishEvent(ctx, &event); err != nil {
		ctxLogger.Error("error publishing event", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to stream event to broker"})
		return
	}

	c.JSON(http.StatusAccepted, gin.H{
		"message":    "Event received and queued",
		"event_type": event.EventType,
		"user_id":    event.UserID,
	})
}
