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
	"realtime-analytics-platform/internal/config"
	"realtime-analytics-platform/internal/kafka"
	"realtime-analytics-platform/internal/logger"
	"realtime-analytics-platform/internal/metrics"
	"realtime-analytics-platform/internal/producer/delivery"
	"realtime-analytics-platform/internal/producer/usecase"
)

func main() {
	// 1. Initialize structured logging
	logger.InitLogger("producer-service")
	logger.Info("Starting Producer Service...")

	// 2. Load configurations
	cfg := config.LoadConfig()

	// 3. Register custom metrics
	metrics.RegisterMetrics()

	// Set Gin output to clean
	gin.SetMode(gin.ReleaseMode)

	// 4. Block until Kafka is reachable
	logger.Info("Waiting for Kafka connectivity...", "brokers", cfg.KafkaBrokers)
	if !kafka.WaitForKafka(cfg.KafkaBrokers, 60*time.Second) {
		logger.Error("Startup aborted: Kafka broker unreachable", errors.New("kafka connection failure"))
		os.Exit(1)
	}

	// 5. Initialize Producer Writer
	writer := kafka.NewWriter(cfg.KafkaBrokers, cfg.KafkaTopic)
	defer func() {
		logger.Info("Closing Kafka writer interface...")
		if err := writer.Close(); err != nil {
			logger.Error("Error during Kafka writer closing", err)
		}
	}()

	// 6. Inject Dependencies
	eventUsecase := usecase.NewEventUsecase(writer)
	httpHandler := delivery.NewHttpHandler(eventUsecase)

	// 7. Setup HTTP Engine
	router := gin.New()
	httpHandler.RegisterRoutes(router, "producer-service")

	srv := &http.Server{
		Addr:         ":" + cfg.ProducerPort,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
	}

	// 8. Start server asynchronously
	go func() {
		logger.Info("HTTP Server is listening", "port", cfg.ProducerPort)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("HTTP Server crashed during operation", err)
			os.Exit(1)
		}
	}()

	// 9. Implement Graceful Shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Graceful shutdown initiated: Stopping HTTP server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("HTTP Server forced to exit during shutdown", err)
	}

	logger.Info("Producer Service stopped successfully.")
}
