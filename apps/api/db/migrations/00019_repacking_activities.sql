-- +goose Up
CREATE TABLE repacking_activity_standards (
    id BIGSERIAL PRIMARY KEY,
    name TEXT NOT NULL CHECK (btrim(name) <> ''),
    minutes DOUBLE PRECISION NOT NULL CHECK (minutes > 0 AND minutes < 'Infinity'),
    mp INTEGER NOT NULL CHECK (mp > 0)
);
CREATE UNIQUE INDEX repacking_activity_standard_name ON repacking_activity_standards (lower(btrim(name)));

CREATE TABLE repacking_activity_logs (
    id BIGSERIAL PRIMARY KEY,
    activity_date DATE NOT NULL,
    work_center_id BIGINT NOT NULL REFERENCES work_centers(id) ON DELETE RESTRICT,
    mode TEXT NOT NULL CHECK (mode IN ('packing', 'proses')),
    standard_id BIGINT NOT NULL REFERENCES repacking_activity_standards(id) ON DELETE RESTRICT,
    standard_name TEXT NOT NULL,
    standard_minutes DOUBLE PRECISION NOT NULL CHECK (standard_minutes > 0 AND standard_minutes < 'Infinity'),
    standard_mp INTEGER NOT NULL CHECK (standard_mp > 0),
    occurrences INTEGER NOT NULL CHECK (occurrences > 0),
    raw_ax_id BIGINT REFERENCES raw_ax(id) ON DELETE SET NULL
);
CREATE INDEX repacking_activity_logs_date ON repacking_activity_logs (activity_date);

-- +goose Down
DROP TABLE repacking_activity_logs;
DROP TABLE repacking_activity_standards;
