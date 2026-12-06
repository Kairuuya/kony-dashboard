-- +goose Up
ALTER TABLE repacking_activity_standards
    ADD COLUMN work_center_id BIGINT REFERENCES work_centers(id) ON DELETE SET NULL;

-- +goose Down
ALTER TABLE repacking_activity_standards DROP COLUMN work_center_id;
