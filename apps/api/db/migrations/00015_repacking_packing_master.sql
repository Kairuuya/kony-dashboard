-- +goose Up
DELETE FROM work_centers WHERE machine_type = 'proses';
ALTER TABLE work_centers
    ALTER COLUMN pairing_work_center DROP DEFAULT,
    ALTER COLUMN pairing_work_center DROP NOT NULL;
UPDATE work_centers SET pairing_work_center = NULL WHERE machine_type = 'packing';

-- +goose Down
UPDATE work_centers SET pairing_work_center = '' WHERE pairing_work_center IS NULL;
ALTER TABLE work_centers
    ALTER COLUMN pairing_work_center SET DEFAULT '',
    ALTER COLUMN pairing_work_center SET NOT NULL;
