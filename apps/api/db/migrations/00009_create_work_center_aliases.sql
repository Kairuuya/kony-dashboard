-- +goose Up
CREATE TABLE work_center_aliases (
    work_center_raw TEXT PRIMARY KEY,
    canonical_work_center_key TEXT NOT NULL,
    updated_by UUID NOT NULL REFERENCES users(id),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- +goose Down
DROP TABLE IF EXISTS work_center_aliases;
