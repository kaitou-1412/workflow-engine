package config

import (
	"errors"
	"fmt"
	"os"
	"time"
)

type Config struct {
	DatabaseURL     string
	HTTPAddr        string
	ShutdownTimeout time.Duration
}

var ErrMissingDatabaseURL = errors.New("missing DATABASE_URL environment variable")

func Load() (*Config, error) {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return nil, ErrMissingDatabaseURL
	}
	httpAddr := os.Getenv("HTTP_ADDR")
	if httpAddr == "" {
		httpAddr = ":8080"
	}
	shutdownTimeoutString := os.Getenv("SHUTDOWN_TIMEOUT")
	if shutdownTimeoutString == "" {
		shutdownTimeoutString = "10s"
	}
	shutdownTimeout, err := time.ParseDuration(shutdownTimeoutString)
	if err != nil {
		return nil, fmt.Errorf("invalid SHUTDOWN_TIMEOUT: %w", err)
	}
	return &Config{
		DatabaseURL:     databaseURL,
		HTTPAddr:        httpAddr,
		ShutdownTimeout: shutdownTimeout,
	}, nil
}
