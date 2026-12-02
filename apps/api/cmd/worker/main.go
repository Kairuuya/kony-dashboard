package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"kony-dashboard/apps/api/db"
	"kony-dashboard/apps/api/internal/imports"
	"kony-dashboard/apps/api/internal/platform/config"
	"kony-dashboard/apps/api/internal/platform/database"
	"kony-dashboard/apps/api/internal/storage"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

	cfg, err := config.Load()
	if err != nil {
		logger.Error("failed to load configuration", "error", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := database.NewPool(ctx, cfg.Database)
	if err != nil {
		logger.Error("failed to connect to PostgreSQL", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := db.MigrateUp(ctx, pool); err != nil {
		logger.Error("failed to apply migrations", "error", err)
		os.Exit(1)
	}

	store, err := storage.NewS3Store(ctx, cfg.Storage)
	if err != nil {
		logger.Error("failed to initialize S3 object store", "error", err)
		os.Exit(1)
	}

	repo := imports.NewPostgresRepository(pool)
	worker := imports.NewWorker(repo, store, logger, 2*time.Second)

	logger.Info("import worker started", "env", cfg.Environment)
	if err := worker.Run(ctx); err != nil {
		logger.Error("import worker exited with error", "error", err)
		os.Exit(1)
	}
	logger.Info("import worker stopped")
}
