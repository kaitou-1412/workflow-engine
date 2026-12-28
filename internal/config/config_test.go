package config

import (
	"errors"
	"strings"
	"testing"
	"time"
)

const testDatabaseURL = "postgres://user:password@localhost:5432/dbname"

func TestLoad_MissingDatabaseURL(t *testing.T) {
	t.Setenv("DATABASE_URL", "")

	_, err := Load()
	if !errors.Is(err, ErrMissingDatabaseURL) {
		t.Fatalf("Load() error = %v, want %v", err, ErrMissingDatabaseURL)
	}
}

func TestLoad_Defaults(t *testing.T) {
	t.Setenv("DATABASE_URL", testDatabaseURL)
	t.Setenv("HTTP_ADDR", "")
	t.Setenv("SHUTDOWN_TIMEOUT", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() unexpected error: %v", err)
	}

	want := Config{
		DatabaseURL:     testDatabaseURL,
		HTTPAddr:        ":8080",
		ShutdownTimeout: 10 * time.Second,
	}
	if *cfg != want {
		t.Errorf("Load() = %+v, want %+v", *cfg, want)
	}
}

func TestLoad_CustomValues(t *testing.T) {
	t.Setenv("DATABASE_URL", testDatabaseURL)
	t.Setenv("HTTP_ADDR", ":9090")
	t.Setenv("SHUTDOWN_TIMEOUT", "30s")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() unexpected error: %v", err)
	}

	want := Config{
		DatabaseURL:     testDatabaseURL,
		HTTPAddr:        ":9090",
		ShutdownTimeout: 30 * time.Second,
	}
	if *cfg != want {
		t.Errorf("Load() = %+v, want %+v", *cfg, want)
	}
}

func TestLoad_InvalidShutdownTimeout(t *testing.T) {
	// "10" has no unit, which time.ParseDuration rejects.
	for _, value := range []string{"banana", "10"} {
		t.Run(value, func(t *testing.T) {
			t.Setenv("DATABASE_URL", testDatabaseURL)
			t.Setenv("SHUTDOWN_TIMEOUT", value)

			_, err := Load()
			if err == nil {
				t.Fatalf("Load() with SHUTDOWN_TIMEOUT=%q: expected an error, got nil", value)
			}
			if !strings.Contains(err.Error(), "SHUTDOWN_TIMEOUT") {
				t.Errorf("error %q should name SHUTDOWN_TIMEOUT", err)
			}
		})
	}
}
