package imports

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"kony-dashboard/apps/api/internal/storage"
)

const DefaultMaxUploadBytes int64 = 25 * 1024 * 1024 // 25 MiB

var (
	ErrBatchNotFound       = errors.New("import batch not found")
	ErrInvalidFileFormat   = errors.New("file must be a valid .xlsx workbook")
	ErrFileTooLarge        = errors.New("uploaded file exceeds maximum size limit")
	ErrInvalidBatchState   = errors.New("import batch is not in a valid state for this action")
	ErrHasInvalidRows      = errors.New("import batch contains invalid rows and cannot be applied")
	ErrConfirmationRequire = errors.New("latest complete export confirmation is required")
	ErrStaleSourceExport   = errors.New("source export timestamp is older than the latest applied snapshot")
)

type ImportStatus string

const (
	StatusUploaded       ImportStatus = "uploaded"
	StatusQueued         ImportStatus = "queued"
	StatusValidating     ImportStatus = "validating"
	StatusReadyForReview ImportStatus = "ready_for_review"
	StatusApplyQueued    ImportStatus = "apply_queued"
	StatusApplied        ImportStatus = "applied"
	StatusRejected       ImportStatus = "rejected"
	StatusSuperseded     ImportStatus = "superseded"
	StatusFailed         ImportStatus = "failed"
	StatusDuplicateNoop  ImportStatus = "duplicate_noop"
)

type ImportBatch struct {
	ID                    uuid.UUID         `json:"id"`
	OriginalFilename      string            `json:"originalFilename"`
	ObjectStorageKey      string            `json:"-"`
	FileSHA256            string            `json:"fileSha256"`
	UploadedBy            uuid.UUID         `json:"uploadedBy"`
	SourceExportedAt      *time.Time        `json:"sourceExportedAt"`
	LatestExportConfirmed bool              `json:"latestExportConfirmed"`
	ConfirmedBy           *uuid.UUID        `json:"confirmedBy"`
	ConfirmedAt           *time.Time        `json:"confirmedAt"`
	State                 ImportStatus      `json:"state"`
	DuplicateOfBatchID    *uuid.UUID        `json:"duplicateOfBatchId"`
	TotalRows             int               `json:"totalRows"`
	ValidRows             int               `json:"validRows"`
	InvalidRows           int               `json:"invalidRows"`
	NewRows               int               `json:"newRows"`
	UpdatedRows           int               `json:"updatedRows"`
	UnchangedRows         int               `json:"unchangedRows"`
	MissingRows           int               `json:"missingRows"`
	Warnings              []ValidationIssue `json:"warnings"`
	ErrorSummary          []ValidationIssue `json:"errorSummary"`
	RejectionReason       *string           `json:"rejectionReason"`
	UploadedAt            time.Time         `json:"uploadedAt"`
	ProcessedAt           *time.Time        `json:"processedAt"`
	AppliedAt             *time.Time        `json:"appliedAt"`
}

type ImportBatchPage struct {
	Items      []ImportBatch `json:"items"`
	Page       int           `json:"page"`
	PageSize   int           `json:"pageSize"`
	TotalItems int64         `json:"totalItems"`
}

type StagingErrorRow struct {
	RowNumber int               `json:"rowNumber"`
	Messages  []ValidationIssue `json:"messages"`
}

type ImportPreview struct {
	Batch         ImportBatch       `json:"batch"`
	ErrorsPage    []StagingErrorRow `json:"errorsPage"`
	ErrorsTotal   int               `json:"errorsTotal"`
	Page          int               `json:"page"`
	PageSize      int               `json:"pageSize"`
}

type DiffCounts struct {
	NewRows       int
	UpdatedRows   int
	UnchangedRows int
	MissingRows   int
}

type ApplyResult struct {
	BatchID             uuid.UUID
	Inserted            int
	Updated             int
	Unchanged           int
	MarkedMissing       int
	LatestImportAt      time.Time
}

type CreateImportInput struct {
	Filename              string
	ContentType           string
	Body                  io.Reader
	Size                  int64
	UploadedBy            uuid.UUID
	SourceExportedAt      *time.Time
	LatestExportConfirmed bool
}

type CreateBatchRecordInput struct {
	ID                    uuid.UUID
	OriginalFilename      string
	ObjectStorageKey      string
	FileSHA256            string
	UploadedBy            uuid.UUID
	SourceExportedAt      *time.Time
	LatestExportConfirmed bool
	State                 ImportStatus
	DuplicateOfBatchID    *uuid.UUID
}

type ResolveCaseVariantInput struct {
	Field          string   `json:"field"`
	Variants       []string `json:"variants"`
	Action         string   `json:"action"` // "keep_separate" | "merge"
	CanonicalValue string   `json:"canonicalValue"`
}

type Repository interface {
	FindAppliedBySHA256(ctx context.Context, sha256Hex string) (ImportBatch, bool, error)
	GetLatestApplied(ctx context.Context) (ImportBatch, bool, error)
	CreateBatch(ctx context.Context, input CreateBatchRecordInput) (ImportBatch, error)
	GetBatchByID(ctx context.Context, id uuid.UUID) (ImportBatch, error)
	ListBatches(ctx context.Context, page, pageSize int) (ImportBatchPage, error)
	ListStagingErrors(ctx context.Context, batchID uuid.UUID, page, pageSize int) ([]StagingErrorRow, error)
	StageBatchValidation(ctx context.Context, batchID uuid.UUID, rawRows []RawSourceRow, normalized []NormalizedRow, report ValidationReport) error
	RecalculateBatchDiff(ctx context.Context, batchID uuid.UUID) (ImportBatch, error)
	ResolveBatchCaseVariant(ctx context.Context, batchID, actorID uuid.UUID, input ResolveCaseVariantInput) (ImportBatch, error)
	QueueApply(ctx context.Context, batchID, actorID uuid.UUID) (ImportBatch, error)
	RejectBatch(ctx context.Context, batchID, actorID uuid.UUID, reason string) (ImportBatch, error)
	ClaimNextJob(ctx context.Context) (ImportBatch, bool, error)
	ApplySnapshot(ctx context.Context, batchID uuid.UUID) (ApplyResult, error)
	InsertAuditLog(ctx context.Context, actorID *uuid.UUID, action, resourceType string, resourceID *string, metadata map[string]string) error
}

type Service interface {
	Create(ctx context.Context, input CreateImportInput) (ImportBatch, error)
	Get(ctx context.Context, id uuid.UUID) (ImportBatch, error)
	List(ctx context.Context, page, pageSize int) (ImportBatchPage, error)
	GetPreview(ctx context.Context, id uuid.UUID, page, pageSize int) (ImportPreview, error)
	Recalculate(ctx context.Context, id, actorID uuid.UUID) (ImportBatch, error)
	ResolveCaseVariant(ctx context.Context, id, actorID uuid.UUID, input ResolveCaseVariantInput) (ImportBatch, error)
	RequestApply(ctx context.Context, id, actorID uuid.UUID, latestExportConfirmed bool) (ImportBatch, error)
	Reject(ctx context.Context, id, actorID uuid.UUID, reason string) (ImportBatch, error)
	DownloadOriginal(ctx context.Context, id uuid.UUID) (io.ReadCloser, string, error)
}

type service struct {
	repo           Repository
	store          storage.ObjectStore
	maxUploadBytes int64
}

func NewService(repo Repository, store storage.ObjectStore, maxUploadBytes int64) Service {
	if maxUploadBytes <= 0 {
		maxUploadBytes = DefaultMaxUploadBytes
	}
	return &service{
		repo:           repo,
		store:          store,
		maxUploadBytes: maxUploadBytes,
	}
}

func (s *service) Create(ctx context.Context, input CreateImportInput) (ImportBatch, error) {
	cleanName := sanitizeFilename(input.Filename)
	ext := filepath.Ext(cleanName)
	if !strings.EqualFold(ext, ".xlsx") && !strings.EqualFold(ext, ".xlsm") {
		return ImportBatch{}, ErrInvalidFileFormat
	}

	if input.Size > s.maxUploadBytes {
		return ImportBatch{}, ErrFileTooLarge
	}

	// Read up to maxUploadBytes+1 to enforce limit even when Size is unknown, while computing SHA-256.
	limited := io.LimitReader(input.Body, s.maxUploadBytes+1)
	var buf bytes.Buffer
	hasher := sha256.New()
	tee := io.TeeReader(limited, hasher)

	written, err := io.Copy(&buf, tee)
	if err != nil {
		return ImportBatch{}, fmt.Errorf("read upload stream: %w", err)
	}
	if written > s.maxUploadBytes {
		return ImportBatch{}, ErrFileTooLarge
	}

	rawBytes := buf.Bytes()
	// Verify ZIP/XLSX magic header (PK\x03\x04) so non-XLSX content cannot masquerade by filename.
	if len(rawBytes) < 4 || rawBytes[0] != 0x50 || rawBytes[1] != 0x4b || rawBytes[2] != 0x03 || rawBytes[3] != 0x04 {
		return ImportBatch{}, ErrInvalidFileFormat
	}

	sumHex := hex.EncodeToString(hasher.Sum(nil))
	if existing, found, err := s.repo.FindAppliedBySHA256(ctx, sumHex); err != nil {
		return ImportBatch{}, err
	} else if found {
		batchID := uuid.New()
		dupID := existing.ID
		batch, err := s.repo.CreateBatch(ctx, CreateBatchRecordInput{
			ID:                    batchID,
			OriginalFilename:      cleanName,
			ObjectStorageKey:      existing.ObjectStorageKey,
			FileSHA256:            sumHex,
			UploadedBy:            input.UploadedBy,
			SourceExportedAt:      input.SourceExportedAt,
			LatestExportConfirmed: input.LatestExportConfirmed,
			State:                 StatusDuplicateNoop,
			DuplicateOfBatchID:    &dupID,
		})
		if err != nil {
			return ImportBatch{}, err
		}
		resID := batch.ID.String()
		_ = s.repo.InsertAuditLog(ctx, &input.UploadedBy, "import.duplicate_noop", "import_batch", &resID, map[string]string{
			"duplicate_of": dupID.String(),
		})
		return batch, nil
	}

	// Stale-export check if source timestamp is provided.
	if input.SourceExportedAt != nil {
		if latest, ok, err := s.repo.GetLatestApplied(ctx); err == nil && ok && latest.SourceExportedAt != nil {
			if input.SourceExportedAt.Before(*latest.SourceExportedAt) {
				return ImportBatch{}, ErrStaleSourceExport
			}
		}
	}

	if s.store == nil {
		return ImportBatch{}, errors.New("object storage is not configured")
	}

	batchID := uuid.New()
	objectKey := fmt.Sprintf("imports/%s/%s.xlsx", time.Now().UTC().Format("2006/01/02"), batchID.String())

	if err := s.store.Put(ctx, objectKey, bytes.NewReader(rawBytes), int64(len(rawBytes)), "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"); err != nil {
		return ImportBatch{}, fmt.Errorf("store workbook object: %w", err)
	}

	batch, err := s.repo.CreateBatch(ctx, CreateBatchRecordInput{
		ID:                    batchID,
		OriginalFilename:      cleanName,
		ObjectStorageKey:      objectKey,
		FileSHA256:            sumHex,
		UploadedBy:            input.UploadedBy,
		SourceExportedAt:      input.SourceExportedAt,
		LatestExportConfirmed: input.LatestExportConfirmed,
		State:                 StatusQueued,
	})
	if err != nil {
		_ = s.store.Delete(ctx, objectKey)
		return ImportBatch{}, err
	}

	resID := batch.ID.String()
	_ = s.repo.InsertAuditLog(ctx, &input.UploadedBy, "import.upload", "import_batch", &resID, map[string]string{
		"filename": cleanName,
	})
	return batch, nil
}

func (s *service) Get(ctx context.Context, id uuid.UUID) (ImportBatch, error) {
	return s.repo.GetBatchByID(ctx, id)
}

func (s *service) List(ctx context.Context, page, pageSize int) (ImportBatchPage, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 25
	}
	if pageSize > 100 {
		pageSize = 100
	}
	return s.repo.ListBatches(ctx, page, pageSize)
}

func (s *service) GetPreview(ctx context.Context, id uuid.UUID, page, pageSize int) (ImportPreview, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 25
	}
	if pageSize > 100 {
		pageSize = 100
	}

	batch, err := s.repo.GetBatchByID(ctx, id)
	if err != nil {
		return ImportPreview{}, err
	}
	if batch.State == StatusUploaded || batch.State == StatusQueued || batch.State == StatusValidating {
		return ImportPreview{}, ErrInvalidBatchState
	}

	errRows, err := s.repo.ListStagingErrors(ctx, id, page, pageSize)
	if err != nil {
		return ImportPreview{}, err
	}

	return ImportPreview{
		Batch:       batch,
		ErrorsPage:  errRows,
		ErrorsTotal: batch.InvalidRows,
		Page:        page,
		PageSize:    pageSize,
	}, nil
}

func (s *service) Recalculate(ctx context.Context, id, actorID uuid.UUID) (ImportBatch, error) {
	batch, err := s.repo.RecalculateBatchDiff(ctx, id)
	if err != nil {
		return ImportBatch{}, err
	}
	resID := id.String()
	_ = s.repo.InsertAuditLog(ctx, &actorID, "import.recalculate", "import_batch", &resID, nil)
	return batch, nil
}

func (s *service) RequestApply(ctx context.Context, id, actorID uuid.UUID, latestExportConfirmed bool) (ImportBatch, error) {
	if !latestExportConfirmed {
		return ImportBatch{}, ErrConfirmationRequire
	}

	batch, err := s.repo.GetBatchByID(ctx, id)
	if err != nil {
		return ImportBatch{}, err
	}
	if batch.InvalidRows > 0 {
		return ImportBatch{}, ErrHasInvalidRows
	}
	if batch.State == StatusApplied || batch.State == StatusApplyQueued {
		return batch, nil // idempotent replay
	}
	if batch.State != StatusReadyForReview {
		return ImportBatch{}, ErrInvalidBatchState
	}

	if batch.SourceExportedAt != nil {
		if latest, ok, err := s.repo.GetLatestApplied(ctx); err == nil && ok && latest.SourceExportedAt != nil {
			if batch.SourceExportedAt.Before(*latest.SourceExportedAt) {
				return ImportBatch{}, ErrStaleSourceExport
			}
		}
	}

	queued, err := s.repo.QueueApply(ctx, id, actorID)
	if err != nil {
		return ImportBatch{}, err
	}
	resID := id.String()
	_ = s.repo.InsertAuditLog(ctx, &actorID, "import.apply_requested", "import_batch", &resID, nil)
	return queued, nil
}

func (s *service) Reject(ctx context.Context, id, actorID uuid.UUID, reason string) (ImportBatch, error) {
	cleanReason := strings.TrimSpace(reason)
	if cleanReason == "" {
		return ImportBatch{}, errors.New("rejection reason is required")
	}

	rejected, err := s.repo.RejectBatch(ctx, id, actorID, cleanReason)
	if err != nil {
		return ImportBatch{}, err
	}
	resID := id.String()
	_ = s.repo.InsertAuditLog(ctx, &actorID, "import.rejected", "import_batch", &resID, map[string]string{
		"reason": cleanReason,
	})
	return rejected, nil
}

var ErrInvalidCaseResolution = errors.New("invalid case-variant resolution payload")

func (s *service) ResolveCaseVariant(ctx context.Context, id, actorID uuid.UUID, input ResolveCaseVariantInput) (ImportBatch, error) {
	input.Field = CleanText(input.Field)
	input.Action = strings.TrimSpace(input.Action)
	input.CanonicalValue = CleanText(input.CanonicalValue)
	cleanedVariants := make([]string, 0, len(input.Variants))
	for _, v := range input.Variants {
		if cv := CleanText(v); cv != "" {
			cleanedVariants = append(cleanedVariants, cv)
		}
	}
	input.Variants = cleanedVariants

	if input.Field == "" || len(input.Variants) == 0 {
		return ImportBatch{}, ErrInvalidCaseResolution
	}
	if input.Action != "keep_separate" && input.Action != "merge" {
		return ImportBatch{}, ErrInvalidCaseResolution
	}
	if input.Action == "merge" && input.CanonicalValue == "" {
		return ImportBatch{}, ErrInvalidCaseResolution
	}

	updated, err := s.repo.ResolveBatchCaseVariant(ctx, id, actorID, input)
	if err != nil {
		return ImportBatch{}, err
	}
	resID := id.String()
	_ = s.repo.InsertAuditLog(ctx, &actorID, "import.case_variant_resolved", "import_batch", &resID, map[string]string{
		"field":          input.Field,
		"action":         input.Action,
		"canonicalValue": input.CanonicalValue,
	})
	return updated, nil
}

func (s *service) DownloadOriginal(ctx context.Context, id uuid.UUID) (io.ReadCloser, string, error) {
	batch, err := s.repo.GetBatchByID(ctx, id)
	if err != nil {
		return nil, "", err
	}
	if batch.ObjectStorageKey == "" {
		return nil, "", ErrBatchNotFound
	}
	if s.store == nil {
		return nil, "", errors.New("object storage is not configured")
	}
	rc, err := s.store.Get(ctx, batch.ObjectStorageKey)
	if err != nil {
		return nil, "", err
	}
	return rc, sanitizeFilename(batch.OriginalFilename), nil
}

func sanitizeFilename(name string) string {
	base := filepath.Base(strings.TrimSpace(name))
	base = strings.ReplaceAll(base, "\"", "")
	if base == "" || base == "." {
		return "import.xlsx"
	}
	return base
}

func marshalIssues(issues []ValidationIssue) []byte {
	if len(issues) == 0 {
		return []byte("[]")
	}
	raw, err := json.Marshal(issues)
	if err != nil {
		return []byte("[]")
	}
	return raw
}
