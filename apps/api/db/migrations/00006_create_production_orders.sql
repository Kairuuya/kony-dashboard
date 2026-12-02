-- +goose Up
CREATE TABLE production_orders (
    production_code TEXT PRIMARY KEY,
    item_number TEXT NOT NULL,
    text_description TEXT NOT NULL,
    quantity NUMERIC(18,3) NOT NULL,
    status TEXT NOT NULL,
    remain_status TEXT NULL,
    pool TEXT NOT NULL,
    work_center_raw TEXT NOT NULL,
    work_center_key TEXT NOT NULL,
    work_center_casefold_key TEXT NOT NULL,
    production_batch TEXT NOT NULL,
    schedule_date DATE NOT NULL,
    module_id TEXT NULL,
    item_name TEXT NOT NULL,
    row_hash CHAR(64) NOT NULL,
    last_seen_import_batch_id UUID NOT NULL REFERENCES import_batches(id),
    present_in_latest_snapshot BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX production_orders_snapshot_date_idx ON production_orders (present_in_latest_snapshot, schedule_date DESC);
CREATE INDEX production_orders_snapshot_status_idx ON production_orders (present_in_latest_snapshot, status);
CREATE INDEX production_orders_snapshot_wc_idx ON production_orders (present_in_latest_snapshot, work_center_key);
CREATE INDEX production_orders_snapshot_module_idx ON production_orders (present_in_latest_snapshot, module_id);
CREATE INDEX production_orders_snapshot_item_idx ON production_orders (present_in_latest_snapshot, item_number);
CREATE INDEX production_orders_snapshot_batch_idx ON production_orders (present_in_latest_snapshot, production_batch);

-- +goose Down
DROP TABLE IF EXISTS production_orders;
