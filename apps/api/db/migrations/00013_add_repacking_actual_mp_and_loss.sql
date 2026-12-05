-- +goose Up
ALTER TABLE repacking_entries
    ADD COLUMN IF NOT EXISTS actual_employee_count DOUBLE PRECISION NOT NULL DEFAULT 1,
    ADD COLUMN IF NOT EXISTS employee_ids TEXT[] NOT NULL DEFAULT '{}',
    ADD COLUMN IF NOT EXISTS loss_kemasan DOUBLE PRECISION NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE repacking_entries
    DROP COLUMN IF EXISTS loss_kemasan,
    DROP COLUMN IF EXISTS employee_ids,
    DROP COLUMN IF EXISTS actual_employee_count;
