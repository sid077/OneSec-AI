// Package db provides database connectivity stubs.
// In the MVP, the application uses an in-memory store (see queries.go).
// This file is reserved for a future PostgreSQL connection.
package db

import (
	"fmt"
	"os"
)

// Config holds database connection parameters.
type Config struct {
	DSN string
}

// ConfigFromEnv reads the DATABASE_URL environment variable.
func ConfigFromEnv() Config {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://onesec:onesec@localhost:5432/onesec?sslmode=disable"
	}
	return Config{DSN: dsn}
}

// DB is a placeholder for a real *sql.DB connection.
type DB struct {
	cfg Config
}

// Open would establish a PostgreSQL connection in production.
// In the MVP, this is a no-op; data lives in the in-memory store.
func Open(cfg Config) (*DB, error) {
	fmt.Printf("[db] MVP mode: using in-memory store (DSN=%s is ignored)\n", cfg.DSN)
	return &DB{cfg: cfg}, nil
}

// Close would close the underlying connection pool.
func (d *DB) Close() error {
	return nil
}
