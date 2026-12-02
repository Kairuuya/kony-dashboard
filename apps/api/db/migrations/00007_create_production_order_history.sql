-- +goose Up
CREATE TABLE production_order_history (
    id UUID PRIMARY KEY,
    production_code TEXT NOT NULL,
    import_batch_id UUID NOT NULL REFERENCES import_batches(id),
    action TEXT NOT NULL CHECK (action IN ('inserted', 'updated', 'missing_from_snapshot')),
    before_payload JSONB NULL,
    after_payload JSONB NULL,
    recorded_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX production_order_history_code_idx ON production_order_history (production_code, recorded_at DESC);
CREATE INDEX production_order_history_batch_idx ON production_order_history (import_batch_id);

-- +goose Down
DROP TABLE IF EXISTS production_order_history;
