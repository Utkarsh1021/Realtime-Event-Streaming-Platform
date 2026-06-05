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
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"realtime-analytics-platform/internal/config"
	"realtime-analytics-platform/internal/db"
	"realtime-analytics-platform/internal/kafka"
	"realtime-analytics-platform/internal/logger"
	"realtime-analytics-platform/internal/metrics"
	"realtime-analytics-platform/internal/consumer/usecase"
	"realtime-analytics-platform/internal/consumer/worker"
)

func main() {
	// 1. Initialize structured logging
	logger.InitLogger("consumer-service")
	logger.Info("Starting Consumer Service...")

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

	// 5. Block until Kafka is reachable
	logger.Info("Waiting for Kafka connectivity...", "brokers", cfg.KafkaBrokers)
	if !kafka.WaitForKafka(cfg.KafkaBrokers, 60*time.Second) {
		logger.Error("Startup aborted: Kafka broker unreachable", errors.New("kafka connection failure"))
		os.Exit(1)
	}

	// 6. Initialize Consumer Reader (manual commits)
	reader := kafka.NewReader(cfg.KafkaBrokers, cfg.KafkaTopic, cfg.KafkaGroupID)
	defer func() {
		logger.Info("Closing Kafka reader subscription...")
		if err := reader.Close(); err != nil {
			logger.Error("Error closing Kafka reader", err)
		}
	}()

	// 7. Inject dependencies & build Worker Pool
	consumerUsecase := usecase.NewConsumerUsecase(database)
	workerPool := worker.NewWorkerPool(reader, consumerUsecase, cfg.WorkerCount, cfg.MaxQueueSize)

	// 8. Create cancelable parent context for ingestion shutdown coordination
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 9. Start worker pool
	workerPool.Start(ctx)

	// 10. Start HTTP server solely to expose /metrics and /health check
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.Use(gin.Recovery())

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "healthy"})
	})
	router.GET("/metrics", gin.WrapH(promhttp.Handler()))

	srv := &http.Server{
		Addr:         ":" + cfg.ConsumerPort,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	go func() {
		logger.Info("Metrics and health server started", "port", cfg.ConsumerPort)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("Metrics server crashed", err)
		}
	}()

	// 11. Implement Graceful Shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Graceful shutdown initiated: Stopping consumer activities...")

	// Step A: Cancel context to cease fetching new events from Kafka
	cancel()

	// Step B: Stop metrics HTTP server
	srvCtx, srvCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer srvCancel()
	if err := srv.Shutdown(srvCtx); err != nil {
		logger.Error("Metrics HTTP server forced to exit during shutdown", err)
	}

	// Step C: Drains jobs channel and waits for active worker goroutines
	workerPool.Stop()

	logger.Info("Consumer Service stopped successfully.")
}
