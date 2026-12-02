-- +goose Up
CREATE TABLE import_staging_rows (
    import_batch_id UUID NOT NULL REFERENCES import_batches(id) ON DELETE CASCADE,
    row_number INT NOT NULL,
    production_code TEXT NULL,
    item_number TEXT NULL,
    text_description TEXT NULL,
    quantity NUMERIC(18,3) NULL,
    status TEXT NULL,
    remain_status TEXT NULL,
    pool TEXT NULL,
    work_center_raw TEXT NULL,
    work_center_key TEXT NULL,
    work_center_casefold_key TEXT NULL,
    production_batch TEXT NULL,
    schedule_date DATE NULL,
    module_id TEXT NULL,
    item_name TEXT NULL,
    row_hash CHAR(64) NULL,
    is_valid BOOLEAN NOT NULL DEFAULT TRUE,
    raw_payload JSONB NOT NULL,
    validation_messages JSONB NOT NULL DEFAULT '[]'::jsonb,
    PRIMARY KEY (import_batch_id, row_number)
);

CREATE INDEX import_staging_rows_batch_prod_idx ON import_staging_rows (import_batch_id, production_code) WHERE is_valid = TRUE;
CREATE INDEX import_staging_rows_batch_date_idx ON import_staging_rows (import_batch_id, schedule_date) WHERE is_valid = TRUE;
CREATE INDEX import_staging_rows_batch_status_idx ON import_staging_rows (import_batch_id, status) WHERE is_valid = TRUE;

-- +goose Down
DROP TABLE IF EXISTS import_staging_rows;
