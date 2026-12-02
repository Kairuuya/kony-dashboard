-- +goose Up
CREATE TABLE import_batches (
    id UUID PRIMARY KEY,
    original_filename TEXT NOT NULL,
    object_storage_key TEXT NOT NULL,
    file_sha256 CHAR(64) NOT NULL,
    uploaded_by UUID NOT NULL REFERENCES users(id),
    source_exported_at TIMESTAMPTZ NULL,
    latest_export_confirmed BOOLEAN NOT NULL DEFAULT FALSE,
    confirmed_by UUID NULL REFERENCES users(id),
    confirmed_at TIMESTAMPTZ NULL,
    state TEXT NOT NULL CHECK (state IN (
        'uploaded',
        'queued',
        'validating',
        'ready_for_review',
        'apply_queued',
        'applied',
        'rejected',
        'superseded',
        'failed',
        'duplicate_noop'
    )),
    duplicate_of_batch_id UUID NULL REFERENCES import_batches(id),
    total_rows INT NOT NULL DEFAULT 0,
    valid_rows INT NOT NULL DEFAULT 0,
    invalid_rows INT NOT NULL DEFAULT 0,
    new_rows INT NOT NULL DEFAULT 0,
    updated_rows INT NOT NULL DEFAULT 0,
    unchanged_rows INT NOT NULL DEFAULT 0,
    missing_rows INT NOT NULL DEFAULT 0,
    warnings JSONB NOT NULL DEFAULT '[]'::jsonb,
    error_summary JSONB NOT NULL DEFAULT '[]'::jsonb,
    rejection_reason TEXT NULL,
    worker_lease_until TIMESTAMPTZ NULL,
    attempt_count INT NOT NULL DEFAULT 0,
    uploaded_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    processed_at TIMESTAMPTZ NULL,
    applied_at TIMESTAMPTZ NULL
);

CREATE INDEX import_batches_state_idx ON import_batches (state, uploaded_at ASC);
CREATE INDEX import_batches_sha256_idx ON import_batches (file_sha256);
CREATE INDEX import_batches_applied_at_idx ON import_batches (applied_at DESC) WHERE state = 'applied';

-- +goose Down
DROP TABLE IF EXISTS import_batches;
