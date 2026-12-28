package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/kaitou-1412/workflow-engine/internal/app"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	// After the first signal, restore the default so a second Ctrl+C quits at once.
	context.AfterFunc(ctx, stop)

	if err := app.Run(ctx, version); err != nil {
		slog.Error("server failed", "error", err)
		os.Exit(1)
	}
}
