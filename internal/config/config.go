package config

import (
	"os"
	"strconv"
	"strings"
)

// Config holds all environmental configuration parameters.
type Config struct {
	ProducerPort  string
	ConsumerPort  string
	AnalyticsPort string
	KafkaBrokers  []string
	KafkaTopic    string
	KafkaGroupID  string
	DatabaseURL   string
	WorkerCount   int
	MaxQueueSize  int
}

// LoadConfig reads variables from the environment and initializes default values if missing.
func LoadConfig() *Config {
	brokersStr := getEnv("KAFKA_BROKERS", "localhost:9092")
	brokers := strings.Split(brokersStr, ",")

	return &Config{
		ProducerPort:  getEnv("PRODUCER_PORT", "8080"),
		ConsumerPort:  getEnv("CONSUMER_PORT", "8081"),
		AnalyticsPort: getEnv("ANALYTICS_PORT", "8082"),
		KafkaBrokers:  brokers,
		KafkaTopic:    getEnv("KAFKA_TOPIC", "event-stream"),
		KafkaGroupID:  getEnv("KAFKA_GROUP_ID", "event-consumer-group"),
		DatabaseURL:   getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/analytics_db?sslmode=disable"),
		WorkerCount:   getEnvAsInt("WORKER_COUNT", 5),
		MaxQueueSize:  getEnvAsInt("MAX_QUEUE_SIZE", 100),
	}
}

func getEnv(key, defaultVal string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultVal
}

func getEnvAsInt(key string, defaultVal int) int {
	valStr := getEnv(key, "")
	if val, err := strconv.Atoi(valStr); err == nil {
		return val
	}
	return defaultVal
}
