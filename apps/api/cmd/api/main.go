package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"kony-dashboard/apps/api/db"
	"kony-dashboard/apps/api/internal/admin"
	"kony-dashboard/apps/api/internal/analytics"
	"kony-dashboard/apps/api/internal/auth"
	"kony-dashboard/apps/api/internal/formulas"
	"kony-dashboard/apps/api/internal/imports"
	"kony-dashboard/apps/api/internal/platform/config"
	"kony-dashboard/apps/api/internal/platform/database"
	"kony-dashboard/apps/api/internal/platform/database/sqlcgen"
	"kony-dashboard/apps/api/internal/platform/httpserver"
	"kony-dashboard/apps/api/internal/production"
	"kony-dashboard/apps/api/internal/repacking"
	"kony-dashboard/apps/api/internal/reports"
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
		logger.Error("failed to apply database migrations", "error", err)
		os.Exit(1)
	}

	queries := sqlcgen.New(pool)
	authStore := auth.NewPostgresStore(queries, pool)
	authSvc := auth.NewService(authStore, cfg.Session.TTL)

	googleClient, err := auth.NewGoogleOIDCClient(ctx, cfg.GoogleOAuth)
	if err != nil {
		logger.Error("failed to initialize Google OIDC client", "error", err)
		os.Exit(1)
	}

	authHandler := auth.NewHandler(
		authSvc,
		googleClient,
		cfg.Session,
		cfg.GoogleOAuth,
		auth.NewRateLimiter(15, 5*time.Minute),
	).WithSetup(cfg.Environment, cfg.InitialSetupToken)

	var objStore storage.ObjectStore
	if cfg.Storage.Bucket != "" {
		objStore, err = storage.NewS3Store(ctx, cfg.Storage)
		if err != nil {
			logger.Error("failed to initialize S3 object store", "error", err)
			os.Exit(1)
		}
	} else {
		logger.Warn("S3_BUCKET is not configured; workbook upload and download routes will fail until configured")
	}

	importRepo := imports.NewPostgresRepository(pool)
	importSvc := imports.NewService(importRepo, objStore, imports.DefaultMaxUploadBytes)
	importHandler := imports.NewHandler(importSvc, imports.DefaultMaxUploadBytes)

	prodRepo := production.NewPostgresRepository(pool)
	prodHandler := production.NewHandler(prodRepo)

	analyticsRepo := analytics.NewPostgresRepository(pool)
	analyticsHandler := analytics.NewHandler(analyticsRepo)

	reportSvc := reports.NewService(prodRepo, reports.DefaultMaxReportRows)
	reportHandler := reports.NewHandler(reportSvc)

	adminRepo := admin.NewPostgresRepository(pool)
	adminSvc := admin.NewService(adminRepo)
	adminHandler := admin.NewHandler(adminSvc)

	formulaRepo := formulas.NewPgRepository(pool)
	formulaSvc := formulas.NewService(formulaRepo)
	formulaHandler := formulas.NewHandler(formulaSvc)

	repackingRepo := repacking.NewPostgresRepository(pool)
	repackingHandler := repacking.NewHandler(repackingRepo)

	router := httpserver.NewServer(httpserver.Dependencies{
		ReadinessPinger: database.PoolPinger{Pool: pool},
		RegisterV1: func(r chi.Router) {
			r.Use(auth.CSRFOriginMiddleware())
			r.Use(auth.AuthenticateMiddleware(authSvc, cfg.Session.CookieName))
			authHandler.RegisterRoutes(r)
			importHandler.RegisterRoutes(r)
			prodHandler.RegisterRoutes(r)
			analyticsHandler.RegisterRoutes(r)
			reportHandler.RegisterRoutes(r)
			adminHandler.RegisterRoutes(r)
			formulaHandler.RegisterRoutes(r)
			repackingHandler.RegisterRoutes(r)
		},
	})

	addr := fmt.Sprintf("%s:%d", cfg.HTTP.Host, cfg.HTTP.Port)
	srv := &http.Server{
		Addr:              addr,
		Handler:           router,
		ReadTimeout:       cfg.HTTP.ReadTimeout,
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      cfg.HTTP.WriteTimeout,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}

	go func() {
		logger.Info("API server listening", "addr", addr, "env", cfg.Environment)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("http server error", "error", err)
			stop()
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.HTTP.ShutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown failed", "error", err)
	}
	logger.Info("API server stopped")
}
