package imports

import (
	"context"
	"log/slog"
	"time"

	"kony-dashboard/apps/api/internal/storage"
)

type Worker struct {
	repo         Repository
	store        storage.ObjectStore
	logger       *slog.Logger
	pollInterval time.Duration
}

func NewWorker(repo Repository, store storage.ObjectStore, logger *slog.Logger, pollInterval time.Duration) *Worker {
	if pollInterval <= 0 {
		pollInterval = 2 * time.Second
	}
	return &Worker{
		repo:         repo,
		store:        store,
		logger:       logger,
		pollInterval: pollInterval,
	}
}

func (w *Worker) Run(ctx context.Context) error {
	ticker := time.NewTicker(w.pollInterval)
	defer ticker.Stop()

	for {
		processed, err := w.RunOnce(ctx)
		if err != nil && w.logger != nil {
			w.logger.Error("worker iteration failed", "error", err)
		}
		if processed {
			continue // drain queued jobs immediately
		}

		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
	}
}

func (w *Worker) RunOnce(ctx context.Context) (bool, error) {
	batch, claimed, err := w.repo.ClaimNextJob(ctx)
	if err != nil {
		return false, err
	}
	if !claimed {
		return false, nil
	}

	switch batch.State {
	case StatusApplyQueued:
		res, err := w.repo.ApplySnapshot(ctx, batch.ID)
		if err != nil {
			if w.logger != nil {
				w.logger.Error("snapshot apply failed", "batchId", batch.ID, "error", err)
			}
			return true, err
		}
		if w.logger != nil {
			w.logger.Info("snapshot applied",
				"batchId", batch.ID,
				"inserted", res.Inserted,
				"updated", res.Updated,
				"unchanged", res.Unchanged,
				"markedMissing", res.MarkedMissing,
			)
		}
		return true, nil

	default:
		if err := w.processValidation(ctx, batch); err != nil {
			if w.logger != nil {
				w.logger.Error("workbook validation failed", "batchId", batch.ID, "error", err)
			}
			return true, err
		}
		return true, nil
	}
}

func (w *Worker) processValidation(ctx context.Context, batch ImportBatch) error {
	rc, err := w.store.Get(ctx, batch.ObjectStorageKey)
	if err != nil {
		return w.recordParseFailure(ctx, batch, "object_read_failed", err.Error())
	}
	defer func() { _ = rc.Close() }()

	parsedMulti, err := ParseMultiSheetWorkbook(ctx, rc)
	if err != nil {
		return w.recordParseFailure(ctx, batch, "workbook_parse_failed", err.Error())
	}

	if saver, ok := w.repo.(MultiSheetSaver); ok {
		if err := saver.SaveMultiSheetData(ctx, batch.ID, parsedMulti); err != nil {
			return w.recordParseFailure(ctx, batch, "multisheet_save_failed", err.Error())
		}
	}

	normalized, report := ValidateRows(parsedMulti.Primary.ExtraHeaders, parsedMulti.Primary.Rows)
	return w.repo.StageBatchValidation(ctx, batch.ID, parsedMulti.Primary.Rows, normalized, report)
}

func (w *Worker) recordParseFailure(ctx context.Context, batch ImportBatch, code, message string) error {
	report := ValidationReport{
		TotalRows:   0,
		ValidRows:   0,
		InvalidRows: 1,
		Errors: []ValidationIssue{
			{
				RowNumber: 1,
				Field:     "workbook",
				Code:      code,
				Message:   message,
				Severity:  SeverityError,
			},
		},
	}
	return w.repo.StageBatchValidation(ctx, batch.ID, nil, nil, report)
}
