package metrics

import (
	"sync"

	"github.com/prometheus/client_golang/prometheus"
)

var (
	// APIRequestCounter counts inbound API calls per service, route, and status code.
	APIRequestCounter = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "api_request_count_total",
			Help: "Total count of API requests received.",
		},
		[]string{"service", "method", "path", "status"},
	)

	// KafkaMessagesConsumed tracks successful vs failed consumes.
	KafkaMessagesConsumed = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "kafka_messages_consumed_total",
			Help: "Total count of Kafka messages consumed.",
		},
		[]string{"topic", "status"},
	)

	// KafkaMessagesProduced tracks successful vs failed produces.
	KafkaMessagesProduced = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "kafka_messages_produced_total",
			Help: "Total count of Kafka messages produced.",
		},
		[]string{"topic", "status"},
	)

	// DBInserts tracks db inserts count and success/failure status.
	DBInserts = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "db_inserts_total",
			Help: "Total count of DB insertions.",
		},
		[]string{"status"},
	)

	// ProcessingTime measures performance of background workers and DB operations.
	ProcessingTime = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "processing_time_seconds",
			Help:    "Latency of internal operations.",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"operation"},
	)
)

var registerOnce sync.Once

// RegisterMetrics safely registers metrics with the Prometheus default registry.
func RegisterMetrics() {
	registerOnce.Do(func() {
		_ = prometheus.Register(APIRequestCounter)
		_ = prometheus.Register(KafkaMessagesConsumed)
		_ = prometheus.Register(KafkaMessagesProduced)
		_ = prometheus.Register(DBInserts)
		_ = prometheus.Register(ProcessingTime)
	})
}
