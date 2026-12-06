-- +goose Up
ALTER TABLE repacking_entries
    ALTER COLUMN aktual_qty_kemasan DROP NOT NULL,
    ALTER COLUMN loss_kemasan DROP NOT NULL,
    ALTER COLUMN loss_kemasan DROP DEFAULT;

-- +goose Down
ALTER TABLE repacking_entries
    ALTER COLUMN aktual_qty_kemasan SET NOT NULL,
    ALTER COLUMN loss_kemasan SET NOT NULL,
    ALTER COLUMN loss_kemasan SET DEFAULT 0;
