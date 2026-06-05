package db

import (
	"database/sql"
	"time"

	_ "github.com/lib/pq"
	"realtime-analytics-platform/internal/logger"
)

// ConnectPostgres initializes a connection pool to Postgres.
// It includes a retry loop to prevent failures if Postgres is booting up.
func ConnectPostgres(connStr string) (*sql.DB, error) {
	var db *sql.DB
	var err error

	const maxRetries = 10
	const retryDelay = 3 * time.Second

	for i := 0; i < maxRetries; i++ {
		db, err = sql.Open("postgres", connStr)
		if err == nil {
			db.SetMaxOpenConns(25)
			db.SetMaxIdleConns(5)
			db.SetConnMaxLifetime(5 * time.Minute)

			err = db.Ping()
			if err == nil {
				logger.Info("Successfully connected to PostgreSQL")
				return db, nil
			}
		}

		logger.Warn("Failed to connect to PostgreSQL, retrying...", 
			"attempt", i+1, 
			"error", err.Error(),
		)
		time.Sleep(retryDelay)
	}

	return nil, err
}
