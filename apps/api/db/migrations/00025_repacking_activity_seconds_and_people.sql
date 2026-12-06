-- +goose Up
ALTER TABLE repacking_activity_standards RENAME COLUMN minutes TO duration_seconds;
UPDATE repacking_activity_standards SET duration_seconds = duration_seconds * 60;

ALTER TABLE repacking_activity_logs RENAME COLUMN standard_minutes TO standard_duration_seconds;
UPDATE repacking_activity_logs SET standard_duration_seconds = standard_duration_seconds * 60;
ALTER TABLE repacking_activity_logs ADD COLUMN employee_names TEXT[] NOT NULL DEFAULT '{}';

-- +goose Down
ALTER TABLE repacking_activity_logs DROP COLUMN employee_names;
UPDATE repacking_activity_logs SET standard_duration_seconds = standard_duration_seconds / 60;
ALTER TABLE repacking_activity_logs RENAME COLUMN standard_duration_seconds TO standard_minutes;

UPDATE repacking_activity_standards SET duration_seconds = duration_seconds / 60;
ALTER TABLE repacking_activity_standards RENAME COLUMN duration_seconds TO minutes;
