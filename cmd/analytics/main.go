package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"realtime-analytics-platform/internal/analytics/delivery"
	"realtime-analytics-platform/internal/analytics/repository"
	"realtime-analytics-platform/internal/analytics/usecase"
	"realtime-analytics-platform/internal/config"
	"realtime-analytics-platform/internal/db"
	"realtime-analytics-platform/internal/logger"
	"realtime-analytics-platform/internal/metrics"
)

func main() {
	// 1. Initialize structured logging
	logger.InitLogger("analytics-service")
	logger.Info("Starting Analytics Service...")

	// 2. Load configurations
	cfg := config.LoadConfig()

	// 3. Register custom metrics
	metrics.RegisterMetrics()

	// 4. Connect to PostgreSQL
	database, err := db.ConnectPostgres(cfg.DatabaseURL)
	if err != nil {
		logger.Error("Startup aborted: database connection failed", err)
		os.Exit(1)
	}
	defer func() {
		logger.Info("Closing database connection pool...")
		if err := database.Close(); err != nil {
			logger.Error("Error closing database connection pool", err)
		}
	}()

	// 5. Inject dependencies
	analyticsRepo := repository.NewPostgresRepository(database)
	analyticsUsecase := usecase.NewAnalyticsUsecase(analyticsRepo)
	httpHandler := delivery.NewHttpHandler(analyticsUsecase)

	// Set Gin mode
	gin.SetMode(gin.ReleaseMode)

	// 6. Setup HTTP Engine
	router := gin.New()
	httpHandler.RegisterRoutes(router, "analytics-service")

	srv := &http.Server{
		Addr:         ":" + cfg.AnalyticsPort,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
	}

	// 7. Run server asynchronously
	go func() {
		logger.Info("HTTP Server is listening", "port", cfg.AnalyticsPort)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("HTTP Server crashed during operation", err)
			os.Exit(1)
		}
	}()

	// 8. Graceful Shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Graceful shutdown initiated: Stopping HTTP server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("HTTP Server forced to exit during shutdown", err)
	}

	logger.Info("Analytics Service stopped successfully.")
}
