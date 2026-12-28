// Package app wires the server's dependencies together and runs it.
package app

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/kaitou-1412/workflow-engine/internal/config"
	"github.com/kaitou-1412/workflow-engine/internal/httpapi"
)

const (
	dbConnectTimeout  = 5 * time.Second
	readHeaderTimeout = 5 * time.Second
)

// Run starts the application and blocks until it finishes or fails.
func Run(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	pool, err := connectDB(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	slog.Info("database connected")

	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           httpapi.NewRouter(pool),
		ReadHeaderTimeout: readHeaderTimeout,
	}

	slog.Info("server starting", "addr", cfg.HTTPAddr)
	if err := srv.ListenAndServe(); err != nil {
		return fmt.Errorf("serve http: %w", err)
	}
	return nil
}

// connectDB creates a connection pool and checks that the database is reachable.
func connectDB(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, fmt.Errorf("create database pool: %w", err)
	}

	// New doesn't wait for a connection, so ping to find problems at startup.
	pingCtx, cancel := context.WithTimeout(ctx, dbConnectTimeout)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

	return pool, nil
}
