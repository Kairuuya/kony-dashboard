package storage

import (
	"bytes"
	"context"
	"io"
	"testing"

	"kony-dashboard/apps/api/internal/platform/config"
)

func TestNewS3Store_RequiresBucket(t *testing.T) {
	if _, err := NewS3Store(context.Background(), config.StorageConfig{}); err == nil {
		t.Fatal("expected error when S3_BUCKET is empty")
	}
}

func TestMemoryStore_RoundTripAndDelete(t *testing.T) {
	store := NewMemoryStore()
	if err := store.Put(context.Background(), "imports/test.xlsx", bytes.NewBufferString("xlsx-bytes"), 10, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"); err != nil {
		t.Fatalf("put failed: %v", err)
	}
	rc, err := store.Get(context.Background(), "imports/test.xlsx")
	if err != nil {
		t.Fatalf("get failed: %v", err)
	}
	got, _ := io.ReadAll(rc)
	_ = rc.Close()
	if string(got) != "xlsx-bytes" {
		t.Fatalf("unexpected bytes: %q", string(got))
	}
	if err := store.Delete(context.Background(), "imports/test.xlsx"); err != nil {
		t.Fatalf("delete failed: %v", err)
	}
	if _, err := store.Get(context.Background(), "imports/test.xlsx"); err == nil {
		t.Fatal("expected object to be deleted")
	}
}
