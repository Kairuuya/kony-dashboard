-- +goose Up
CREATE TABLE snapshot_master_process_rules (
    id BIGSERIAL PRIMARY KEY,
    import_batch_id UUID NOT NULL REFERENCES import_batches(id) ON DELETE CASCADE,
    rule_id TEXT NOT NULL,
    from_item_number TEXT NOT NULL DEFAULT '',
    from_product TEXT NOT NULL DEFAULT '',
    to_item_number TEXT NOT NULL DEFAULT '',
    to_product TEXT NOT NULL DEFAULT '',
    work_center TEXT NOT NULL DEFAULT '',
    process_type TEXT NOT NULL DEFAULT '',
    additional_cycle DOUBLE PRECISION NOT NULL DEFAULT 0,
    status TEXT NOT NULL DEFAULT 'Active'
);
CREATE INDEX idx_smpr_batch ON snapshot_master_process_rules (import_batch_id);

-- +goose Down
DROP TABLE IF EXISTS snapshot_master_process_rules;
