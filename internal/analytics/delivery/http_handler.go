package delivery

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"realtime-analytics-platform/internal/analytics/usecase"
	"realtime-analytics-platform/internal/logger"
	producerDelivery "realtime-analytics-platform/internal/producer/delivery"
)

// HttpHandler wraps the AnalyticsUsecase layer to handle incoming web traffic.
type HttpHandler struct {
	usecase usecase.AnalyticsUsecase
}

// NewHttpHandler creates an instance of HttpHandler.
func NewHttpHandler(uc usecase.AnalyticsUsecase) *HttpHandler {
	return &HttpHandler{
		usecase: uc,
	}
}

// RegisterRoutes sets up middleware routing pipelines for the analytics endpoints.
func (h *HttpHandler) RegisterRoutes(r *gin.Engine, serviceName string) {
	r.Use(gin.Recovery())
	r.Use(producerDelivery.RequestIDMiddleware())
	r.Use(producerDelivery.StructuredLoggingMiddleware())
	r.Use(producerDelivery.MetricsMiddleware(serviceName))

	// Health checking
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "healthy"})
	})

	// Prometheus scraping endpoint
	r.GET("/metrics", gin.WrapH(promhttp.Handler()))

	// Analytics endpoint grouping
	group := r.Group("/analytics")
	{
		group.GET("/events", h.GetEvents)
		group.GET("/payments", h.GetPayments)
		group.GET("/users", h.GetUsers)
	}
}

// GetEvents serves GET /analytics/events.
func (h *HttpHandler) GetEvents(c *gin.Context) {
	ctx := c.Request.Context()
	ctxLogger := logger.ForContext(ctx)

	res, err := h.usecase.GetEvents(ctx)
	if err != nil {
		ctxLogger.Error("Error retrieving event analytics", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch event statistics"})
		return
	}

	c.JSON(http.StatusOK, res)
}

// GetPayments serves GET /analytics/payments.
func (h *HttpHandler) GetPayments(c *gin.Context) {
	ctx := c.Request.Context()
	ctxLogger := logger.ForContext(ctx)

	res, err := h.usecase.GetPayments(ctx)
	if err != nil {
		ctxLogger.Error("Error retrieving payment analytics", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch payment statistics"})
		return
	}

	c.JSON(http.StatusOK, res)
}

// GetUsers serves GET /analytics/users.
func (h *HttpHandler) GetUsers(c *gin.Context) {
	ctx := c.Request.Context()
	ctxLogger := logger.ForContext(ctx)

	res, err := h.usecase.GetUsers(ctx)
	if err != nil {
		ctxLogger.Error("Error retrieving user analytics", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch user statistics"})
		return
	}

	c.JSON(http.StatusOK, res)
}
