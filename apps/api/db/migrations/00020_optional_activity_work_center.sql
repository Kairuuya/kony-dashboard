-- +goose Up
ALTER TABLE repacking_activity_logs ALTER COLUMN work_center_id DROP NOT NULL;
ALTER TABLE repacking_activity_logs ADD CONSTRAINT activity_without_center_check
    CHECK (work_center_id IS NOT NULL OR (mode = 'packing' AND raw_ax_id IS NULL));

-- +goose Down
ALTER TABLE repacking_activity_logs ALTER COLUMN work_center_id SET NOT NULL;
ALTER TABLE repacking_activity_logs DROP CONSTRAINT activity_without_center_check;
