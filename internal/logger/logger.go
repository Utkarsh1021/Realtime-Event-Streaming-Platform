package logger

import (
	"context"
	"log/slog"
	"os"
)

type contextKey string

// Context keys for structured logging fields.
const (
	RequestIDKey contextKey = "request_id"
)

var defaultLogger *slog.Logger

// InitLogger initializes the global structured logger with a service name label.
func InitLogger(serviceName string) {
	opts := &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}
	// All output logs automatically include service name, timestamp, and severity level.
	handler := slog.NewJSONHandler(os.Stdout, opts).WithAttrs([]slog.Attr{
		slog.String("service", serviceName),
	})
	defaultLogger = slog.New(handler)
	slog.SetDefault(defaultLogger)
}

// ForContext retrieves a logger preloaded with the request_id from context.
func ForContext(ctx context.Context) *slog.Logger {
	if defaultLogger == nil {
		InitLogger("default")
	}
	logger := defaultLogger
	if ctx != nil {
		if reqID, ok := ctx.Value(RequestIDKey).(string); ok && reqID != "" {
			logger = logger.With(slog.String("request_id", reqID))
		}
	}
	return logger
}

// Info logs a message at Info level.
func Info(msg string, args ...any) {
	if defaultLogger == nil {
		InitLogger("default")
	}
	defaultLogger.Info(msg, args...)
}

// Error logs a message and error stack trace/message at Error level.
func Error(msg string, err error, args ...any) {
	if defaultLogger == nil {
		InitLogger("default")
	}
	if err != nil {
		args = append(args, slog.String("error", err.Error()))
	}
	defaultLogger.Error(msg, args...)
}

// Warn logs a message at Warn level.
func Warn(msg string, args ...any) {
	if defaultLogger == nil {
		InitLogger("default")
	}
	defaultLogger.Warn(msg, args...)
}
