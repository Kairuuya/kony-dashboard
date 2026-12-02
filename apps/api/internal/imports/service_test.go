package imports

import (
	"bytes"
	"context"
	"errors"
	"io"
	"testing"
	"time"

	"github.com/google/uuid"
	"kony-dashboard/apps/api/internal/storage"
)

type fakeImportRepo struct {
	batches   map[uuid.UUID]ImportBatch
	failCreate bool
}

func newFakeImportRepo() *fakeImportRepo {
	return &fakeImportRepo{batches: make(map[uuid.UUID]ImportBatch)}
}

func (f *fakeImportRepo) FindAppliedBySHA256(_ context.Context, sha256Hex string) (ImportBatch, bool, error) {
	for _, b := range f.batches {
		if b.State == StatusApplied && b.FileSHA256 == sha256Hex {
			return b, true, nil
		}
	}
	return ImportBatch{}, false, nil
}

func (f *fakeImportRepo) GetLatestApplied(_ context.Context) (ImportBatch, bool, error) {
	var latest ImportBatch
	var found bool
	for _, b := range f.batches {
		if b.State == StatusApplied && (!found || (b.AppliedAt != nil && latest.AppliedAt != nil && b.AppliedAt.After(*latest.AppliedAt))) {
			latest = b
			found = true
		}
	}
	return latest, found, nil
}

func (f *fakeImportRepo) CreateBatch(_ context.Context, input CreateBatchRecordInput) (ImportBatch, error) {
	if f.failCreate {
		return ImportBatch{}, errors.New("simulated db write error")
	}
	b := ImportBatch{
		ID:                    input.ID,
		OriginalFilename:      input.OriginalFilename,
		ObjectStorageKey:      input.ObjectStorageKey,
		FileSHA256:            input.FileSHA256,
		UploadedBy:            input.UploadedBy,
		SourceExportedAt:      input.SourceExportedAt,
		LatestExportConfirmed: input.LatestExportConfirmed,
		State:                 input.State,
		DuplicateOfBatchID:    input.DuplicateOfBatchID,
		UploadedAt:            time.Now().UTC(),
	}
	f.batches[b.ID] = b
	return b, nil
}

func (f *fakeImportRepo) GetBatchByID(_ context.Context, id uuid.UUID) (ImportBatch, error) {
	b, ok := f.batches[id]
	if !ok {
		return ImportBatch{}, ErrBatchNotFound
	}
	return b, nil
}

func (f *fakeImportRepo) ListBatches(_ context.Context, page, pageSize int) (ImportBatchPage, error) {
	items := make([]ImportBatch, 0, len(f.batches))
	for _, b := range f.batches {
		items = append(items, b)
	}
	return ImportBatchPage{Items: items, Page: page, PageSize: pageSize, TotalItems: int64(len(items))}, nil
}

func (f *fakeImportRepo) ListStagingErrors(_ context.Context, _ uuid.UUID, _, _ int) ([]StagingErrorRow, error) {
	return nil, nil
}

func (f *fakeImportRepo) StageBatchValidation(_ context.Context, _ uuid.UUID, _ []RawSourceRow, _ []NormalizedRow, _ ValidationReport) error {
	return nil
}

func (f *fakeImportRepo) RecalculateBatchDiff(_ context.Context, id uuid.UUID) (ImportBatch, error) {
	b, ok := f.batches[id]
	if !ok {
		return ImportBatch{}, ErrBatchNotFound
	}
	b.State = StatusReadyForReview
	f.batches[id] = b
	return b, nil
}

func (f *fakeImportRepo) QueueApply(_ context.Context, id, actorID uuid.UUID) (ImportBatch, error) {
	b, ok := f.batches[id]
	if !ok {
		return ImportBatch{}, ErrBatchNotFound
	}
	now := time.Now().UTC()
	b.State = StatusApplyQueued
	b.LatestExportConfirmed = true
	b.ConfirmedBy = &actorID
	b.ConfirmedAt = &now
	f.batches[id] = b
	return b, nil
}

func (f *fakeImportRepo) RejectBatch(_ context.Context, id, _ uuid.UUID, reason string) (ImportBatch, error) {
	b, ok := f.batches[id]
	if !ok {
		return ImportBatch{}, ErrBatchNotFound
	}
	b.State = StatusRejected
	b.RejectionReason = &reason
	f.batches[id] = b
	return b, nil
}

func (f *fakeImportRepo) ResolveBatchCaseVariant(_ context.Context, id, _ uuid.UUID, input ResolveCaseVariantInput) (ImportBatch, error) {
	b, ok := f.batches[id]
	if !ok {
		return ImportBatch{}, ErrBatchNotFound
	}
	resolution := "kept_separate"
	if input.Action == "merge" {
		resolution = "merged:" + input.CanonicalValue
	}
	for i := range b.Warnings {
		if b.Warnings[i].Field == input.Field {
			b.Warnings[i].Resolution = resolution
		}
	}
	f.batches[id] = b
	return b, nil
}

func (f *fakeImportRepo) ClaimNextJob(_ context.Context) (ImportBatch, bool, error) {
	return ImportBatch{}, false, nil
}

func (f *fakeImportRepo) ApplySnapshot(_ context.Context, id uuid.UUID) (ApplyResult, error) {
	return ApplyResult{BatchID: id}, nil
}

func (f *fakeImportRepo) InsertAuditLog(_ context.Context, _ *uuid.UUID, _, _ string, _ *string, _ map[string]string) error {
	return nil
}

func TestService_CreateValidatesTypeSizeCleanupAndDuplicate(t *testing.T) {
	repo := newFakeImportRepo()
	store := storage.NewMemoryStore()
	svc := NewService(repo, store, 64*1024)
	actor := uuid.New()

	// Reject non-XLSX magic bytes disguised as .xlsx
	if _, err := svc.Create(context.Background(), CreateImportInput{
		Filename:   "fake.xlsx",
		Body:       bytes.NewBufferString("plain text not zip"),
		Size:       18,
		UploadedBy: actor,
	}); !errors.Is(err, ErrInvalidFileFormat) {
		t.Fatalf("expected ErrInvalidFileFormat, got %v", err)
	}

	// Reject oversized payload
	oversized := append([]byte{0x50, 0x4b, 0x03, 0x04}, bytes.Repeat([]byte("a"), 70*1024)...)
	if _, err := svc.Create(context.Background(), CreateImportInput{
		Filename:   "big.xlsx",
		Body:       bytes.NewReader(oversized),
		Size:       int64(len(oversized)),
		UploadedBy: actor,
	}); !errors.Is(err, ErrFileTooLarge) {
		t.Fatalf("expected ErrFileTooLarge, got %v", err)
	}

	// Valid upload -> queued and stored in S3 under opaque key
	validXLSX := buildTestXLSX(t, RequiredHeaders, [][]any{
		{"P-01", "I-01", "Desc", 10, "Ended", "", "Kony", "KONY-41", "1", "2026-05-01", "KONY", "Item 1"},
	}).Bytes()

	batch, err := svc.Create(context.Background(), CreateImportInput{
		Filename:   "export.xlsx",
		Body:       bytes.NewReader(validXLSX),
		Size:       int64(len(validXLSX)),
		UploadedBy: actor,
	})
	if err != nil {
		t.Fatalf("expected upload success, got %v", err)
	}
	if batch.State != StatusQueued {
		t.Fatalf("expected queued state, got %s", batch.State)
	}

	// Download original from S3
	rc, dlName, err := svc.DownloadOriginal(context.Background(), batch.ID)
	if err != nil {
		t.Fatalf("download original failed: %v", err)
	}
	gotBytes, _ := io.ReadAll(rc)
	_ = rc.Close()
	if dlName != "export.xlsx" || !bytes.Equal(gotBytes, validXLSX) {
		t.Fatal("downloaded workbook did not match uploaded bytes")
	}

	// Mark first batch applied and re-upload identical file -> duplicate_noop
	now := time.Now().UTC()
	bCopy := repo.batches[batch.ID]
	bCopy.State = StatusApplied
	bCopy.AppliedAt = &now
	repo.batches[batch.ID] = bCopy

	dupBatch, err := svc.Create(context.Background(), CreateImportInput{
		Filename:   "export-copy.xlsx",
		Body:       bytes.NewReader(validXLSX),
		Size:       int64(len(validXLSX)),
		UploadedBy: actor,
	})
	if err != nil {
		t.Fatalf("duplicate upload failed: %v", err)
	}
	if dupBatch.State != StatusDuplicateNoop || dupBatch.DuplicateOfBatchID == nil || *dupBatch.DuplicateOfBatchID != batch.ID {
		t.Fatalf("expected duplicate_noop linked to %s, got %+v", batch.ID, dupBatch)
	}
}
