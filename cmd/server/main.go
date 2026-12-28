package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/kaitou-1412/workflow-engine/internal/app"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	if err := app.Run(context.Background()); err != nil {
		slog.Error("server failed", "error", err)
		os.Exit(1)
	}
}
