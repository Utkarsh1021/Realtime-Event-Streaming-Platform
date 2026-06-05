package kafka

import (
	"context"
	"net"
	"time"

	"github.com/segmentio/kafka-go"
	"realtime-analytics-platform/internal/logger"
)

// MessageWriter defines the contract for producing messages.
type MessageWriter interface {
	WriteMessages(ctx context.Context, msgs ...kafka.Message) error
	Close() error
}

// MessageReader defines the contract for consuming messages.
type MessageReader interface {
	FetchMessage(ctx context.Context) (kafka.Message, error)
	CommitMessages(ctx context.Context, msgs ...kafka.Message) error
	Close() error
}

// NewWriter returns a production-grade kafka.Writer wrapper.
func NewWriter(brokers []string, topic string) MessageWriter {
	return &kafka.Writer{
		Addr:         kafka.TCP(brokers...),
		Topic:        topic,
		Balancer:     &kafka.LeastBytes{},
		RequiredAcks: kafka.RequireAll, // High reliability: wait for all replicas
		WriteTimeout: 10 * time.Second,
		ReadTimeout:  10 * time.Second,
	}
}

// NewReader returns a production-grade kafka.Reader wrapper config.
func NewReader(brokers []string, topic, groupID string) MessageReader {
	return kafka.NewReader(kafka.ReaderConfig{
		Brokers:        brokers,
		GroupID:        groupID,
		Topic:          topic,
		MinBytes:       10e3, // 10KB
		MaxBytes:       10e6, // 10MB
		CommitInterval: 0,    // Disable auto-commit: handle offset management manually
		StartOffset:    kafka.LastOffset,
	})
}

// WaitForKafka waits until at least one Kafka broker is reachable.
func WaitForKafka(brokers []string, timeout time.Duration) bool {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		for _, broker := range brokers {
			conn, err := net.DialTimeout("tcp", broker, 2*time.Second)
			if err == nil {
				conn.Close()
				logger.Info("Successfully verified Kafka connectivity", "broker", broker)
				return true
			}
		}
		logger.Warn("Waiting for Kafka brokers to be online...", "brokers", brokers)
		time.Sleep(3 * time.Second)
	}
	return false
}
