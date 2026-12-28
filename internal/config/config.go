package config

import (
	"errors"
	"os"
)

type Config struct {
	DatabaseURL string
}

var ErrMissingDatabaseURL = errors.New("missing DATABASE_URL environment variable")

func Load() (*Config, error) {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return nil, ErrMissingDatabaseURL
	}
	return &Config{
		DatabaseURL: databaseURL,
	}, nil
}
