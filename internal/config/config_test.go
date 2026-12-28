package config

import (
	"testing"
)

func TestLoad_ValidDatabaseURL(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://user:password@localhost:5432/dbname")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Error loading DATABASE_URL: %v", err)
	}
	if cfg.DatabaseURL != "postgres://user:password@localhost:5432/dbname" {
		t.Errorf("Expected DATABASE_URL to be 'postgres://user:password@localhost:5432/dbname', got '%s'", cfg.DatabaseURL)
	}
}

func TestLoad_MissingDatabaseURL(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	_, err := Load()
	if err == nil {
		t.Fatalf("Expected error loading DATABASE_URL, got nil")
	}
}
