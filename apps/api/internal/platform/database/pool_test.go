package database

import (
	"context"
	"os"
	"testing"
	"time"

	"kony-dashboard/apps/api/internal/platform/config"
)

func TestNewPool_InvalidURLFailsCleanly(t *testing.T) {
	_, err := NewPool(context.Background(), config.DatabaseConfig{
		URL:            "://not-a-valid-url",
		ConnectTimeout: time.Second,
	})
	if err == nil {
		t.Fatal("expected error for invalid database URL")
	}
}

func TestNewPool_IntegrationReadiness(t *testing.T) {
	dbURL := os.Getenv("TEST_DATABASE_URL")
	if dbURL == "" {
		t.Skip("TEST_DATABASE_URL is not set; skipping live PostgreSQL integration test")
	}

	pool, err := NewPool(context.Background(), config.DatabaseConfig{
		URL:            dbURL,
		MaxConns:       4,
		MinConns:       1,
		ConnectTimeout: 3 * time.Second,
	})
	if err != nil {
		t.Fatalf("expected live pool connection, got error: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(context.Background()); err != nil {
		t.Fatalf("expected ping to succeed: %v", err)
	}
}
