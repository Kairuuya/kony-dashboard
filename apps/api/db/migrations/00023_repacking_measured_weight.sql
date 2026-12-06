-- +goose Up
ALTER TABLE repacking_entries ADD COLUMN actual_weight_kg DOUBLE PRECISION
    CHECK (actual_weight_kg >= 0 AND actual_weight_kg < 'Infinity');

-- +goose Down
ALTER TABLE repacking_entries DROP COLUMN actual_weight_kg;
