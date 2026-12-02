package imports

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"kony-dashboard/apps/api/internal/platform/database/sqlcgen"
)

const snapshotApplyAdvisoryLockKey int64 = 78042001

type PostgresRepository struct {
	pool    *pgxpool.Pool
	queries *sqlcgen.Queries
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{
		pool:    pool,
		queries: sqlcgen.New(pool),
	}
}

func (r *PostgresRepository) FindAppliedBySHA256(ctx context.Context, sha256Hex string) (ImportBatch, bool, error) {
	row, err := r.queries.FindAppliedBatchBySHA256(ctx, sha256Hex)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ImportBatch{}, false, nil
		}
		return ImportBatch{}, false, err
	}
	return ImportBatch{
		ID:               row.ID,
		OriginalFilename: row.OriginalFilename,
		FileSHA256:       row.FileSha256,
		State:            ImportStatus(row.State),
		TotalRows:        int(row.TotalRows),
		AppliedAt:        timestamptzPtr(row.AppliedAt),
	}, true, nil
}

func (r *PostgresRepository) GetLatestApplied(ctx context.Context) (ImportBatch, bool, error) {
	row, err := r.queries.GetLatestAppliedBatch(ctx)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ImportBatch{}, false, nil
		}
		return ImportBatch{}, false, err
	}
	return ImportBatch{
		ID:               row.ID,
		OriginalFilename: row.OriginalFilename,
		FileSHA256:       row.FileSha256,
		SourceExportedAt: timestamptzPtr(row.SourceExportedAt),
		TotalRows:        int(row.TotalRows),
		AppliedAt:        timestamptzPtr(row.AppliedAt),
	}, true, nil
}

func (r *PostgresRepository) CreateBatch(ctx context.Context, input CreateBatchRecordInput) (ImportBatch, error) {
	var srcAt pgtype.Timestamptz
	if input.SourceExportedAt != nil {
		srcAt = pgtype.Timestamptz{Time: *input.SourceExportedAt, Valid: true}
	}
	row, err := r.queries.CreateImportBatch(ctx, sqlcgen.CreateImportBatchParams{
		ID:                    input.ID,
		OriginalFilename:      input.OriginalFilename,
		ObjectStorageKey:      input.ObjectStorageKey,
		FileSha256:            input.FileSHA256,
		UploadedBy:            input.UploadedBy,
		SourceExportedAt:      srcAt,
		LatestExportConfirmed: input.LatestExportConfirmed,
		State:                 string(input.State),
		DuplicateOfBatchID:    input.DuplicateOfBatchID,
	})
	if err != nil {
		return ImportBatch{}, err
	}
	return mapBatch(row), nil
}

func (r *PostgresRepository) GetBatchByID(ctx context.Context, id uuid.UUID) (ImportBatch, error) {
	row, err := r.queries.GetImportBatchByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ImportBatch{}, ErrBatchNotFound
		}
		return ImportBatch{}, err
	}
	return mapBatch(row), nil
}

func (r *PostgresRepository) ListBatches(ctx context.Context, page, pageSize int) (ImportBatchPage, error) {
	offset := int32((page - 1) * pageSize)
	total, err := r.queries.CountImportBatches(ctx)
	if err != nil {
		return ImportBatchPage{}, err
	}
	rows, err := r.queries.ListImportBatches(ctx, sqlcgen.ListImportBatchesParams{
		LimitRows:  int32(pageSize),
		OffsetRows: offset,
	})
	if err != nil {
		return ImportBatchPage{}, err
	}

	items := make([]ImportBatch, 0, len(rows))
	for _, row := range rows {
		items = append(items, ImportBatch{
			ID:                    row.ID,
			OriginalFilename:      row.OriginalFilename,
			FileSHA256:            row.FileSha256,
			UploadedBy:            row.UploadedBy,
			SourceExportedAt:      timestamptzPtr(row.SourceExportedAt),
			LatestExportConfirmed: row.LatestExportConfirmed,
			State:                 ImportStatus(row.State),
			DuplicateOfBatchID:    row.DuplicateOfBatchID,
			TotalRows:             int(row.TotalRows),
			ValidRows:             int(row.ValidRows),
			InvalidRows:           int(row.InvalidRows),
			NewRows:               int(row.NewRows),
			UpdatedRows:           int(row.UpdatedRows),
			UnchangedRows:         int(row.UnchangedRows),
			MissingRows:           int(row.MissingRows),
			RejectionReason:       row.RejectionReason,
			UploadedAt:            row.UploadedAt.Time,
			ProcessedAt:           timestamptzPtr(row.ProcessedAt),
			AppliedAt:             timestamptzPtr(row.AppliedAt),
		})
	}
	return ImportBatchPage{
		Items:      items,
		Page:       page,
		PageSize:   pageSize,
		TotalItems: total,
	}, nil
}

func (r *PostgresRepository) ListStagingErrors(ctx context.Context, batchID uuid.UUID, page, pageSize int) ([]StagingErrorRow, error) {
	rows, err := r.queries.ListStagingErrorsByBatch(ctx, sqlcgen.ListStagingErrorsByBatchParams{
		ImportBatchID: batchID,
		LimitRows:     int32(pageSize),
		OffsetRows:    int32((page - 1) * pageSize),
	})
	if err != nil {
		return nil, err
	}
	out := make([]StagingErrorRow, 0, len(rows))
	for _, row := range rows {
		var msgs []ValidationIssue
		_ = json.Unmarshal(row.ValidationMessages, &msgs)
		out = append(out, StagingErrorRow{
			RowNumber: int(row.RowNumber),
			Messages:  msgs,
		})
	}
	return out, nil
}

func (r *PostgresRepository) StageBatchValidation(ctx context.Context, batchID uuid.UUID, rawRows []RawSourceRow, normalized []NormalizedRow, report ValidationReport) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// Idempotent cleanup in case worker retries after lease expiration.
	if _, err := tx.Exec(ctx, `DELETE FROM import_staging_rows WHERE import_batch_id = $1`, batchID); err != nil {
		return fmt.Errorf("clear previous staging rows: %w", err)
	}

	normByRow := make(map[int]NormalizedRow, len(normalized))
	for _, n := range normalized {
		normByRow[n.RowNumber] = n
	}
	errsByRow := make(map[int][]ValidationIssue)
	for _, e := range report.Errors {
		errsByRow[e.RowNumber] = append(errsByRow[e.RowNumber], e)
	}

	copyRows := make([][]any, 0, len(rawRows))
	for _, raw := range rawRows {
		rawJSON, _ := json.Marshal(raw)
		if n, ok := normByRow[raw.RowNumber]; ok {
			var qty pgtype.Numeric
			_ = qty.Scan(n.QuantityCanonical)
			copyRows = append(copyRows, []any{
				batchID,
				int32(n.RowNumber),
				n.ProductionCode,
				n.ItemNumber,
				n.TextDescription,
				qty,
				n.Status,
				n.RemainStatus,
				n.Pool,
				n.WorkCenterRaw,
				n.WorkCenterKey,
				n.WorkCenterCasefoldKey,
				n.ProductionBatch,
				pgtype.Date{Time: n.ScheduleDate, Valid: true},
				n.ModuleID,
				n.ItemName,
				n.RowHash,
				true,
				rawJSON,
				[]byte("[]"),
			})
			continue
		}

		errMsgs := errsByRow[raw.RowNumber]
		copyRows = append(copyRows, []any{
			batchID,
			int32(raw.RowNumber),
			nilIfEmpty(raw.Production),
			nil,
			nil,
			nil,
			nil,
			nil,
			nil,
			nil,
			nil,
			nil,
			nil,
			nil,
			nil,
			nil,
			nil,
			false,
			rawJSON,
			marshalIssues(errMsgs),
		})
	}

	cols := []string{
		"import_batch_id", "row_number", "production_code", "item_number",
		"text_description", "quantity", "status", "remain_status", "pool",
		"work_center_raw", "work_center_key", "work_center_casefold_key",
		"production_batch", "schedule_date", "module_id", "item_name",
		"row_hash", "is_valid", "raw_payload", "validation_messages",
	}
	if _, err := tx.CopyFrom(ctx, pgx.Identifier{"import_staging_rows"}, cols, pgx.CopyFromRows(copyRows)); err != nil {
		return fmt.Errorf("copy staging rows: %w", err)
	}

	qtx := r.queries.WithTx(tx)
	warningsJSON := marshalIssues(capIssues(report.Warnings, 200))
	errorsJSON := marshalIssues(capIssues(report.Errors, 200))

	if report.InvalidRows > 0 {
		if err := qtx.MarkImportBatchFailed(ctx, sqlcgen.MarkImportBatchFailedParams{
			ID:           batchID,
			TotalRows:    int32(report.TotalRows),
			ValidRows:    int32(report.ValidRows),
			InvalidRows:  int32(report.InvalidRows),
			Warnings:     warningsJSON,
			ErrorSummary: errorsJSON,
		}); err != nil {
			return err
		}
		return tx.Commit(ctx)
	}

	diff, err := computeDiffTx(ctx, tx, batchID)
	if err != nil {
		return err
	}

	if err := qtx.MarkImportBatchReadyForReview(ctx, sqlcgen.MarkImportBatchReadyForReviewParams{
		ID:            batchID,
		TotalRows:     int32(report.TotalRows),
		ValidRows:     int32(report.ValidRows),
		InvalidRows:   int32(report.InvalidRows),
		NewRows:       int32(diff.NewRows),
		UpdatedRows:   int32(diff.UpdatedRows),
		UnchangedRows: int32(diff.UnchangedRows),
		MissingRows:   int32(diff.MissingRows),
		Warnings:      warningsJSON,
		ErrorSummary:  errorsJSON,
	}); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *PostgresRepository) RecalculateBatchDiff(ctx context.Context, batchID uuid.UUID) (ImportBatch, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return ImportBatch{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var state string
	var invalidRows int32
	if err := tx.QueryRow(ctx, `SELECT state, invalid_rows FROM import_batches WHERE id = $1 FOR UPDATE`, batchID).Scan(&state, &invalidRows); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ImportBatch{}, ErrBatchNotFound
		}
		return ImportBatch{}, err
	}
	if invalidRows > 0 || (state != string(StatusReadyForReview) && state != string(StatusSuperseded)) {
		return ImportBatch{}, ErrInvalidBatchState
	}

	diff, err := computeDiffTx(ctx, tx, batchID)
	if err != nil {
		return ImportBatch{}, err
	}

	if _, err := tx.Exec(ctx, `
		UPDATE import_batches
		SET state = 'ready_for_review',
		    new_rows = $2,
		    updated_rows = $3,
		    unchanged_rows = $4,
		    missing_rows = $5,
		    processed_at = NOW()
		WHERE id = $1`,
		batchID, diff.NewRows, diff.UpdatedRows, diff.UnchangedRows, diff.MissingRows,
	); err != nil {
		return ImportBatch{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return ImportBatch{}, err
	}
	return r.GetBatchByID(ctx, batchID)
}

func (r *PostgresRepository) QueueApply(ctx context.Context, batchID, actorID uuid.UUID) (ImportBatch, error) {
	_, err := r.queries.QueueImportApply(ctx, sqlcgen.QueueImportApplyParams{
		ID:          batchID,
		ConfirmedBy: &actorID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ImportBatch{}, ErrInvalidBatchState
		}
		return ImportBatch{}, err
	}
	return r.GetBatchByID(ctx, batchID)
}

func (r *PostgresRepository) RejectBatch(ctx context.Context, batchID, _ uuid.UUID, reason string) (ImportBatch, error) {
	_, err := r.queries.RejectImportBatch(ctx, sqlcgen.RejectImportBatchParams{
		ID:              batchID,
		RejectionReason: &reason,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ImportBatch{}, ErrInvalidBatchState
		}
		return ImportBatch{}, err
	}
	return r.GetBatchByID(ctx, batchID)
}

func (r *PostgresRepository) ClaimNextJob(ctx context.Context) (ImportBatch, bool, error) {
	row, err := r.queries.ClaimNextImportJob(ctx)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ImportBatch{}, false, nil
		}
		return ImportBatch{}, false, err
	}
	return mapBatch(row), true, nil
}

func (r *PostgresRepository) ApplySnapshot(ctx context.Context, batchID uuid.UUID) (ApplyResult, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return ApplyResult{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// Serialize snapshot application across all workers.
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, snapshotApplyAdvisoryLockKey); err != nil {
		return ApplyResult{}, fmt.Errorf("acquire advisory lock: %w", err)
	}

	var state string
	var invalidRows int32
	var uploadedAt time.Time
	var confirmed bool
	if err := tx.QueryRow(ctx, `
		SELECT state, invalid_rows, uploaded_at, latest_export_confirmed
		FROM import_batches
		WHERE id = $1
		FOR UPDATE`, batchID).Scan(&state, &invalidRows, &uploadedAt, &confirmed); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ApplyResult{}, ErrBatchNotFound
		}
		return ApplyResult{}, err
	}

	if state == string(StatusApplied) {
		return ApplyResult{BatchID: batchID}, nil
	}
	if state != string(StatusApplyQueued) || invalidRows > 0 || !confirmed {
		return ApplyResult{}, ErrInvalidBatchState
	}

	// Capture diff counts inside the serialized lock right before mutation.
	diff, err := computeDiffTx(ctx, tx, batchID)
	if err != nil {
		return ApplyResult{}, err
	}

	// 1. Record history for missing_from_snapshot orders BEFORE flipping flag.
	if _, err := tx.Exec(ctx, `
		INSERT INTO production_order_history (id, production_code, import_batch_id, action, before_payload, after_payload)
		SELECT gen_random_uuid(), po.production_code, $1, 'missing_from_snapshot', to_jsonb(po), NULL
		FROM production_orders po
		WHERE po.present_in_latest_snapshot = TRUE
		  AND NOT EXISTS (
		      SELECT 1 FROM import_staging_rows sr
		      WHERE sr.import_batch_id = $1 AND sr.is_valid = TRUE AND sr.production_code = po.production_code
		  )`, batchID); err != nil {
		return ApplyResult{}, fmt.Errorf("record missing history: %w", err)
	}

	// 2. Soft-mark records absent from this snapshot.
	if _, err := tx.Exec(ctx, `
		UPDATE production_orders po
		SET present_in_latest_snapshot = FALSE,
		    updated_at = NOW()
		WHERE po.present_in_latest_snapshot = TRUE
		  AND NOT EXISTS (
		      SELECT 1 FROM import_staging_rows sr
		      WHERE sr.import_batch_id = $1 AND sr.is_valid = TRUE AND sr.production_code = po.production_code
		  )`, batchID); err != nil {
		return ApplyResult{}, fmt.Errorf("mark missing snapshot rows: %w", err)
	}

	// 3. Record inserted and updated history before mutating production_orders.
	if _, err := tx.Exec(ctx, `
		INSERT INTO production_order_history (id, production_code, import_batch_id, action, before_payload, after_payload)
		SELECT
			gen_random_uuid(),
			sr.production_code,
			$1,
			CASE WHEN po.production_code IS NULL THEN 'inserted' ELSE 'updated' END,
			CASE WHEN po.production_code IS NULL THEN NULL ELSE to_jsonb(po) END,
			jsonb_build_object(
				'production_code', sr.production_code,
				'item_number', sr.item_number,
				'text_description', sr.text_description,
				'quantity', sr.quantity,
				'status', sr.status,
				'remain_status', sr.remain_status,
				'pool', sr.pool,
				'work_center_raw', sr.work_center_raw,
				'production_batch', sr.production_batch,
				'schedule_date', sr.schedule_date,
				'module_id', sr.module_id,
				'item_name', sr.item_name,
				'row_hash', sr.row_hash
			)
		FROM import_staging_rows sr
		LEFT JOIN production_orders po ON po.production_code = sr.production_code
		WHERE sr.import_batch_id = $1
		  AND sr.is_valid = TRUE
		  AND (po.production_code IS NULL OR po.row_hash <> sr.row_hash OR po.present_in_latest_snapshot = FALSE)`,
		batchID); err != nil {
		return ApplyResult{}, fmt.Errorf("record upsert history: %w", err)
	}

	// 4. Upsert valid staged rows; unchanged rows keep their existing updated_at.
	if _, err := tx.Exec(ctx, `
		INSERT INTO production_orders (
			production_code, item_number, text_description, quantity, status,
			remain_status, pool, work_center_raw, work_center_key, work_center_casefold_key,
			production_batch, schedule_date, module_id, item_name, row_hash,
			last_seen_import_batch_id, present_in_latest_snapshot
		)
		SELECT
			sr.production_code, sr.item_number, sr.text_description, sr.quantity, sr.status,
			sr.remain_status, sr.pool, sr.work_center_raw, sr.work_center_key, sr.work_center_casefold_key,
			sr.production_batch, sr.schedule_date, sr.module_id, sr.item_name, sr.row_hash,
			$1, TRUE
		FROM import_staging_rows sr
		WHERE sr.import_batch_id = $1 AND sr.is_valid = TRUE
		ON CONFLICT (production_code) DO UPDATE SET
			item_number = EXCLUDED.item_number,
			text_description = EXCLUDED.text_description,
			quantity = EXCLUDED.quantity,
			status = EXCLUDED.status,
			remain_status = EXCLUDED.remain_status,
			pool = EXCLUDED.pool,
			work_center_raw = EXCLUDED.work_center_raw,
			work_center_key = EXCLUDED.work_center_key,
			work_center_casefold_key = EXCLUDED.work_center_casefold_key,
			production_batch = EXCLUDED.production_batch,
			schedule_date = EXCLUDED.schedule_date,
			module_id = EXCLUDED.module_id,
			item_name = EXCLUDED.item_name,
			row_hash = EXCLUDED.row_hash,
			last_seen_import_batch_id = EXCLUDED.last_seen_import_batch_id,
			present_in_latest_snapshot = TRUE,
			updated_at = CASE
				WHEN production_orders.row_hash IS DISTINCT FROM EXCLUDED.row_hash
				  OR production_orders.present_in_latest_snapshot = FALSE
				THEN NOW()
				ELSE production_orders.updated_at
			END`,
		batchID); err != nil {
		return ApplyResult{}, fmt.Errorf("upsert production orders: %w", err)
	}

	qtx := r.queries.WithTx(tx)
	if err := qtx.MarkBatchApplied(ctx, sqlcgen.MarkBatchAppliedParams{
		ID:            batchID,
		NewRows:       int32(diff.NewRows),
		UpdatedRows:   int32(diff.UpdatedRows),
		UnchangedRows: int32(diff.UnchangedRows),
		MissingRows:   int32(diff.MissingRows),
	}); err != nil {
		return ApplyResult{}, err
	}

	// 5. Mark older unapplied ready_for_review batches as superseded.
	if err := qtx.SupersedeOlderReadyBatches(ctx, sqlcgen.SupersedeOlderReadyBatchesParams{
		AppliedBatchID:    batchID,
		AppliedUploadedAt: pgtype.Timestamptz{Time: uploadedAt, Valid: true},
	}); err != nil {
		return ApplyResult{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return ApplyResult{}, err
	}

	return ApplyResult{
		BatchID:        batchID,
		Inserted:       diff.NewRows,
		Updated:        diff.UpdatedRows,
		Unchanged:      diff.UnchangedRows,
		MarkedMissing:  diff.MissingRows,
		LatestImportAt: time.Now().UTC(),
	}, nil
}

func (r *PostgresRepository) ResolveBatchCaseVariant(ctx context.Context, batchID, actorID uuid.UUID, input ResolveCaseVariantInput) (ImportBatch, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return ImportBatch{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var rawWarnings []byte
	var state string
	err = tx.QueryRow(ctx, `SELECT warnings, state FROM import_batches WHERE id = $1 FOR UPDATE`, batchID).Scan(&rawWarnings, &state)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ImportBatch{}, ErrBatchNotFound
		}
		return ImportBatch{}, err
	}

	var warnings []ValidationIssue
	_ = json.Unmarshal(rawWarnings, &warnings)

	resolution := "kept_separate"
	if input.Action == "merge" {
		resolution = "merged:" + input.CanonicalValue
		switch input.Field {
		case "Work center":
			now := time.Now().UTC()
			for _, variant := range input.Variants {
				if variant == input.CanonicalValue {
					continue
				}
				if _, err := tx.Exec(ctx, `
					INSERT INTO work_center_aliases (work_center_raw, canonical_work_center_key, updated_by, updated_at)
					VALUES ($1, $2, $3, $4)
					ON CONFLICT (work_center_raw) DO UPDATE
					SET canonical_work_center_key = EXCLUDED.canonical_work_center_key,
					    updated_by = EXCLUDED.updated_by,
					    updated_at = EXCLUDED.updated_at`,
					variant, input.CanonicalValue, actorID, now,
				); err != nil {
					return ImportBatch{}, fmt.Errorf("upsert work center alias: %w", err)
				}
			}
		case "Pool", "Status", "ModuleID", "Remain status", "Item name":
			if state == string(StatusReadyForReview) || state == string(StatusSuperseded) {
				var col string
				switch input.Field {
				case "Pool":
					col = "pool"
				case "Status":
					col = "status"
				case "ModuleID":
					col = "module_id"
				case "Remain status":
					col = "remain_status"
				case "Item name":
					col = "item_name"
				}
				updateSQL := fmt.Sprintf(`
					UPDATE import_staging_rows
					SET %s = $1
					WHERE import_batch_id = $2 AND %s = ANY($3)`, col, col)
				if _, err := tx.Exec(ctx, updateSQL, input.CanonicalValue, batchID, input.Variants); err != nil {
					return ImportBatch{}, fmt.Errorf("update staged %s: %w", col, err)
				}
				if _, err := tx.Exec(ctx, `
					UPDATE import_staging_rows
					SET row_hash = encode(sha256(convert_to(concat_ws(chr(31),
						production_code, item_number, text_description, quantity::TEXT,
						status, COALESCE(remain_status, ''), pool, work_center_raw,
						production_batch, TO_CHAR(schedule_date, 'YYYY-MM-DD'),
						COALESCE(module_id, ''), item_name
					), 'UTF8')), 'hex')
					WHERE import_batch_id = $1 AND is_valid = TRUE`, batchID); err != nil {
					return ImportBatch{}, fmt.Errorf("recompute staging row_hash: %w", err)
				}
			}
		}
	}

	variantSet := make(map[string]struct{}, len(input.Variants))
	for _, v := range input.Variants {
		variantSet[v] = struct{}{}
	}
	for i := range warnings {
		if warnings[i].Field != input.Field {
			continue
		}
		matched := false
		for _, opt := range warnings[i].Variants {
			if _, ok := variantSet[opt.Value]; ok {
				matched = true
				break
			}
		}
		if matched {
			warnings[i].Resolution = resolution
		}
	}

	updatedWarnings, err := json.Marshal(warnings)
	if err != nil {
		updatedWarnings = []byte("[]")
	}
	if _, err := tx.Exec(ctx, `UPDATE import_batches SET warnings = $2 WHERE id = $1`, batchID, updatedWarnings); err != nil {
		return ImportBatch{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return ImportBatch{}, err
	}
	return r.GetBatchByID(ctx, batchID)
}

func (r *PostgresRepository) InsertAuditLog(ctx context.Context, actorID *uuid.UUID, action, resourceType string, resourceID *string, metadata map[string]string) error {
	rawMeta, err := json.Marshal(metadata)
	if err != nil || metadata == nil {
		rawMeta = []byte("{}")
	}
	return r.queries.InsertAuditLog(ctx, sqlcgen.InsertAuditLogParams{
		ID:           uuid.New(),
		ActorUserID:  actorID,
		Action:       action,
		ResourceType: resourceType,
		ResourceID:   resourceID,
		Metadata:     rawMeta,
	})
}

func computeDiffTx(ctx context.Context, tx pgx.Tx, batchID uuid.UUID) (DiffCounts, error) {
	var diff DiffCounts
	err := tx.QueryRow(ctx, `
		SELECT
			COUNT(*) FILTER (WHERE po.production_code IS NULL)::INT AS new_rows,
			COUNT(*) FILTER (WHERE po.production_code IS NOT NULL AND (po.row_hash <> sr.row_hash OR po.present_in_latest_snapshot = FALSE))::INT AS updated_rows,
			COUNT(*) FILTER (WHERE po.production_code IS NOT NULL AND po.row_hash = sr.row_hash AND po.present_in_latest_snapshot = TRUE)::INT AS unchanged_rows
		FROM import_staging_rows sr
		LEFT JOIN production_orders po ON po.production_code = sr.production_code
		WHERE sr.import_batch_id = $1 AND sr.is_valid = TRUE`, batchID).
		Scan(&diff.NewRows, &diff.UpdatedRows, &diff.UnchangedRows)
	if err != nil {
		return DiffCounts{}, fmt.Errorf("compute staging diff: %w", err)
	}

	err = tx.QueryRow(ctx, `
		SELECT COUNT(*)::INT
		FROM production_orders po
		WHERE po.present_in_latest_snapshot = TRUE
		  AND NOT EXISTS (
		      SELECT 1 FROM import_staging_rows sr
		      WHERE sr.import_batch_id = $1 AND sr.is_valid = TRUE AND sr.production_code = po.production_code
		  )`, batchID).Scan(&diff.MissingRows)
	if err != nil {
		return DiffCounts{}, fmt.Errorf("compute missing diff: %w", err)
	}

	return diff, nil
}

func mapBatch(row sqlcgen.ImportBatch) ImportBatch {
	var warnings, errs []ValidationIssue
	_ = json.Unmarshal(row.Warnings, &warnings)
	_ = json.Unmarshal(row.ErrorSummary, &errs)
	if warnings == nil {
		warnings = []ValidationIssue{}
	}
	if errs == nil {
		errs = []ValidationIssue{}
	}

	return ImportBatch{
		ID:                    row.ID,
		OriginalFilename:      row.OriginalFilename,
		ObjectStorageKey:      row.ObjectStorageKey,
		FileSHA256:            row.FileSha256,
		UploadedBy:            row.UploadedBy,
		SourceExportedAt:      timestamptzPtr(row.SourceExportedAt),
		LatestExportConfirmed: row.LatestExportConfirmed,
		ConfirmedBy:           row.ConfirmedBy,
		ConfirmedAt:           timestamptzPtr(row.ConfirmedAt),
		State:                 ImportStatus(row.State),
		DuplicateOfBatchID:    row.DuplicateOfBatchID,
		TotalRows:             int(row.TotalRows),
		ValidRows:             int(row.ValidRows),
		InvalidRows:           int(row.InvalidRows),
		NewRows:               int(row.NewRows),
		UpdatedRows:           int(row.UpdatedRows),
		UnchangedRows:         int(row.UnchangedRows),
		MissingRows:           int(row.MissingRows),
		Warnings:              warnings,
		ErrorSummary:          errs,
		RejectionReason:       row.RejectionReason,
		UploadedAt:            row.UploadedAt.Time,
		ProcessedAt:           timestamptzPtr(row.ProcessedAt),
		AppliedAt:             timestamptzPtr(row.AppliedAt),
	}
}

func timestamptzPtr(ts pgtype.Timestamptz) *time.Time {
	if !ts.Valid {
		return nil
	}
	t := ts.Time
	return &t
}

func nilIfEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func capIssues(issues []ValidationIssue, max int) []ValidationIssue {
	if len(issues) <= max {
		return issues
	}
	return issues[:max]
}
