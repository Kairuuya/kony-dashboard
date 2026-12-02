-- name: ListStagingErrorsByBatch :many
SELECT row_number, production_code, validation_messages
FROM import_staging_rows
WHERE import_batch_id = sqlc.arg(import_batch_id)
  AND is_valid = FALSE
ORDER BY row_number ASC
LIMIT sqlc.arg(limit_rows) OFFSET sqlc.arg(offset_rows);

-- name: SupersedeOlderReadyBatches :exec
UPDATE import_batches
SET state = 'superseded'
WHERE id <> sqlc.arg(applied_batch_id)
  AND state = 'ready_for_review'
  AND uploaded_at < sqlc.arg(applied_uploaded_at);

-- name: MarkBatchApplied :exec
UPDATE import_batches
SET state = 'applied',
    new_rows = sqlc.arg(new_rows),
    updated_rows = sqlc.arg(updated_rows),
    unchanged_rows = sqlc.arg(unchanged_rows),
    missing_rows = sqlc.arg(missing_rows),
    worker_lease_until = NULL,
    applied_at = NOW()
WHERE id = sqlc.arg(id);

-- name: GetProductionOrderByCode :one
SELECT production_code, item_number, text_description, quantity::TEXT AS quantity,
    status, remain_status, pool, work_center_raw, work_center_key,
    work_center_casefold_key, production_batch, schedule_date, module_id,
    item_name, row_hash, last_seen_import_batch_id, present_in_latest_snapshot,
    created_at, updated_at
FROM production_orders
WHERE production_code = sqlc.arg(production_code)
LIMIT 1;

-- name: ListProductionOrderHistory :many
SELECT id, production_code, import_batch_id, action, before_payload, after_payload, recorded_at
FROM production_order_history
WHERE production_code = sqlc.arg(production_code)
ORDER BY recorded_at DESC
LIMIT sqlc.arg(limit_rows) OFFSET sqlc.arg(offset_rows);

-- name: CountProductionOrderHistory :one
SELECT COUNT(*)
FROM production_order_history
WHERE production_code = sqlc.arg(production_code);
