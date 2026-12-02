package storage

import (
	"bytes"
	"context"
	"io"
	"os"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"kony-dashboard/apps/api/internal/platform/config"
)

func TestS3Store_MinIOIntegration(t *testing.T) {
	bucket := os.Getenv("TEST_S3_BUCKET")
	endpoint := os.Getenv("TEST_S3_ENDPOINT")
	if bucket == "" || endpoint == "" {
		t.Skip("TEST_S3_BUCKET or TEST_S3_ENDPOINT is not set; skipping live S3 integration test")
	}

	ctx := context.Background()
	store, err := NewS3Store(ctx, config.StorageConfig{
		Endpoint:  endpoint,
		Region:    "ap-southeast-1",
		Bucket:    bucket,
		AccessKey: os.Getenv("TEST_S3_ACCESS_KEY"),
		SecretKey: os.Getenv("TEST_S3_SECRET_KEY"),
	})
	if err != nil {
		t.Fatalf("NewS3Store failed: %v", err)
	}

	// Ensure bucket exists in disposable test MinIO.
	_, _ = store.client.CreateBucket(ctx, &s3.CreateBucketInput{Bucket: aws.String(bucket)})

	key := "integration/sample.xlsx"
	payload := []byte("PK\x03\x04test-xlsx-content")
	if err := store.Put(ctx, key, bytes.NewReader(payload), int64(len(payload)), "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"); err != nil {
		t.Fatalf("S3 Put failed: %v", err)
	}

	rc, err := store.Get(ctx, key)
	if err != nil {
		t.Fatalf("S3 Get failed: %v", err)
	}
	got, _ := io.ReadAll(rc)
	_ = rc.Close()
	if !bytes.Equal(got, payload) {
		t.Fatalf("S3 Get content mismatch: got %q", string(got))
	}

	if err := store.Delete(ctx, key); err != nil {
		t.Fatalf("S3 Delete failed: %v", err)
	}
}
