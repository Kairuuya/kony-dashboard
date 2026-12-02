package database

import (
	"context"
	"crypto/tls"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
	"kony-dashboard/apps/api/internal/platform/config"
)

type PoolPinger struct {
	Pool *pgxpool.Pool
}

func (p PoolPinger) Ping(req *http.Request) error {
	if p.Pool == nil {
		return fmt.Errorf("database pool is nil")
	}
	return p.Pool.Ping(req.Context())
}

func NewPool(ctx context.Context, cfg config.DatabaseConfig) (*pgxpool.Pool, error) {
	poolCfg, err := pgxpool.ParseConfig(cfg.URL)
	if err != nil {
		return nil, fmt.Errorf("parse database url: %w", err)
	}

	if cfg.MaxConns > 0 {
		poolCfg.MaxConns = cfg.MaxConns
	}
	if cfg.MinConns >= 0 {
		poolCfg.MinConns = cfg.MinConns
	}
	if cfg.ConnectTimeout > 0 {
		poolCfg.ConnConfig.ConnectTimeout = cfg.ConnectTimeout
	}
	if cfg.RequireTLS && poolCfg.ConnConfig.TLSConfig == nil {
		poolCfg.ConnConfig.TLSConfig = &tls.Config{
			MinVersion: tls.VersionTLS12,
		}
	}

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, fmt.Errorf("create database pool: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, cfg.ConnectTimeout)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

	return pool, nil
}
