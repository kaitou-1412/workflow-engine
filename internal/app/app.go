// Package app wires the server's dependencies together and runs it.
package app

import (
	"context"
	"fmt"
	"log/slog"
	"net"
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

// Run starts the application and blocks until ctx is cancelled or it fails.
func Run(ctx context.Context, version string) error {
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

	ln, err := net.Listen("tcp", cfg.HTTPAddr)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	srv := &http.Server{
		Handler:           httpapi.NewRouter(pool),
		ReadHeaderTimeout: readHeaderTimeout,
	}

	slog.Info("server started", "addr", ln.Addr().String(), "version", version)
	if err := serve(ctx, srv, ln, cfg.ShutdownTimeout); err != nil {
		return err
	}

	// Closed only after in-flight requests finish, since they may still need it.
	pool.Close()
	slog.Info("shutdown complete")
	return nil
}

// serve handles requests until ctx is cancelled, then stops accepting new
// connections and gives in-flight requests up to shutdownTimeout to finish.
func serve(ctx context.Context, srv *http.Server, ln net.Listener, shutdownTimeout time.Duration) error {
	// Buffered so the goroutine can exit even when nobody reads the result.
	serveErr := make(chan error, 1)
	go func() { serveErr <- srv.Serve(ln) }()

	select {
	case err := <-serveErr:
		// Shutdown hasn't been called yet, so this is always a real failure.
		return fmt.Errorf("serve http: %w", err)
	case <-ctx.Done():
	}

	slog.Info("shutting down", "timeout", shutdownTimeout.String())

	// ctx is already cancelled, so the deadline needs a fresh context.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		srv.Close() // Drop the requests that didn't finish in time.
		return fmt.Errorf("shut down http server: %w", err)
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
