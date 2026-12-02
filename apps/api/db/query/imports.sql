-- name: FindAppliedBatchBySHA256 :one
SELECT id, original_filename, file_sha256, state, total_rows, applied_at
FROM import_batches
WHERE file_sha256 = sqlc.arg(file_sha256)
  AND state = 'applied'
LIMIT 1;

-- name: CreateImportBatch :one
INSERT INTO import_batches (
    id, original_filename, object_storage_key, file_sha256, uploaded_by,
    source_exported_at, latest_export_confirmed, state, duplicate_of_batch_id
)
VALUES (
    sqlc.arg(id), sqlc.arg(original_filename), sqlc.arg(object_storage_key),
    sqlc.arg(file_sha256), sqlc.arg(uploaded_by), sqlc.narg(source_exported_at),
    sqlc.arg(latest_export_confirmed), sqlc.arg(state), sqlc.narg(duplicate_of_batch_id)
)
RETURNING id, original_filename, object_storage_key, file_sha256, uploaded_by,
    source_exported_at, latest_export_confirmed, confirmed_by, confirmed_at, state,
    duplicate_of_batch_id, total_rows, valid_rows, invalid_rows, new_rows,
    updated_rows, unchanged_rows, missing_rows, warnings, error_summary,
    rejection_reason, worker_lease_until, attempt_count, uploaded_at, processed_at, applied_at;

-- name: GetImportBatchByID :one
SELECT id, original_filename, object_storage_key, file_sha256, uploaded_by,
    source_exported_at, latest_export_confirmed, confirmed_by, confirmed_at, state,
    duplicate_of_batch_id, total_rows, valid_rows, invalid_rows, new_rows,
    updated_rows, unchanged_rows, missing_rows, warnings, error_summary,
    rejection_reason, worker_lease_until, attempt_count, uploaded_at, processed_at, applied_at
FROM import_batches
WHERE id = sqlc.arg(id)
LIMIT 1;

-- name: ListImportBatches :many
SELECT id, original_filename, file_sha256, uploaded_by,
    source_exported_at, latest_export_confirmed, state,
    duplicate_of_batch_id, total_rows, valid_rows, invalid_rows, new_rows,
    updated_rows, unchanged_rows, missing_rows, rejection_reason,
    uploaded_at, processed_at, applied_at
FROM import_batches
ORDER BY uploaded_at DESC
LIMIT sqlc.arg(limit_rows) OFFSET sqlc.arg(offset_rows);

-- name: CountImportBatches :one
SELECT COUNT(*) FROM import_batches;

-- name: GetLatestAppliedBatch :one
SELECT id, original_filename, file_sha256, source_exported_at, total_rows, applied_at
FROM import_batches
WHERE state = 'applied'
ORDER BY applied_at DESC
LIMIT 1;

-- name: ClaimNextImportJob :one
WITH candidate AS (
    SELECT id
    FROM import_batches
    WHERE state IN ('queued', 'apply_queued')
       OR (state = 'validating' AND worker_lease_until < NOW())
    ORDER BY uploaded_at ASC
    LIMIT 1
    FOR UPDATE SKIP LOCKED
)
UPDATE import_batches b
SET state = CASE
        WHEN b.state = 'apply_queued' THEN 'apply_queued'
        ELSE 'validating'
    END,
    worker_lease_until = NOW() + INTERVAL '5 minutes',
    attempt_count = b.attempt_count + 1
FROM candidate
WHERE b.id = candidate.id
RETURNING b.id, b.original_filename, b.object_storage_key, b.file_sha256, b.uploaded_by,
    b.source_exported_at, b.latest_export_confirmed, b.confirmed_by, b.confirmed_at, b.state,
    b.duplicate_of_batch_id, b.total_rows, b.valid_rows, b.invalid_rows, b.new_rows,
    b.updated_rows, b.unchanged_rows, b.missing_rows, b.warnings, b.error_summary,
    b.rejection_reason, b.worker_lease_until, b.attempt_count, b.uploaded_at, b.processed_at, b.applied_at;

-- name: MarkImportBatchReadyForReview :exec
UPDATE import_batches
SET state = 'ready_for_review',
    total_rows = sqlc.arg(total_rows),
    valid_rows = sqlc.arg(valid_rows),
    invalid_rows = sqlc.arg(invalid_rows),
    new_rows = sqlc.arg(new_rows),
    updated_rows = sqlc.arg(updated_rows),
    unchanged_rows = sqlc.arg(unchanged_rows),
    missing_rows = sqlc.arg(missing_rows),
    warnings = sqlc.arg(warnings),
    error_summary = sqlc.arg(error_summary),
    worker_lease_until = NULL,
    processed_at = NOW()
WHERE id = sqlc.arg(id);

-- name: MarkImportBatchFailed :exec
UPDATE import_batches
SET state = 'failed',
    total_rows = sqlc.arg(total_rows),
    valid_rows = sqlc.arg(valid_rows),
    invalid_rows = sqlc.arg(invalid_rows),
    warnings = sqlc.arg(warnings),
    error_summary = sqlc.arg(error_summary),
    worker_lease_until = NULL,
    processed_at = NOW()
WHERE id = sqlc.arg(id);

-- name: QueueImportApply :one
UPDATE import_batches
SET state = 'apply_queued',
    latest_export_confirmed = TRUE,
    confirmed_by = sqlc.arg(confirmed_by),
    confirmed_at = NOW()
WHERE id = sqlc.arg(id)
  AND state = 'ready_for_review'
  AND invalid_rows = 0
RETURNING id, state;

-- name: RejectImportBatch :one
UPDATE import_batches
SET state = 'rejected',
    rejection_reason = sqlc.arg(rejection_reason),
    worker_lease_until = NULL
WHERE id = sqlc.arg(id)
  AND state IN ('ready_for_review', 'superseded', 'failed')
RETURNING id, state;
