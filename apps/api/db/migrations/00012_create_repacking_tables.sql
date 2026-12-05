-- +goose Up
CREATE TABLE employees (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    position TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'non')),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE work_centers (
    id BIGSERIAL PRIMARY KEY,
    work_center TEXT NOT NULL UNIQUE,
    machine_type TEXT NOT NULL CHECK (machine_type IN ('proses', 'packing')),
    pairing_work_center TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'non')),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE raw_ax (
    id BIGSERIAL PRIMARY KEY,
    import_batch_id UUID NULL REFERENCES import_batches(id) ON DELETE SET NULL,
    production TEXT NOT NULL,
    item_number TEXT NOT NULL DEFAULT '',
    text TEXT NOT NULL DEFAULT '',
    quantity DOUBLE PRECISION NOT NULL DEFAULT 0,
    status TEXT NOT NULL DEFAULT '',
    remain_status TEXT NOT NULL DEFAULT '',
    pool TEXT NOT NULL DEFAULT '',
    work_center TEXT NOT NULL DEFAULT '',
    production_batch TEXT NOT NULL DEFAULT '',
    schedule_date DATE NULL,
    module_id TEXT NOT NULL DEFAULT '',
    item_name TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (production, production_batch, work_center)
);
CREATE INDEX idx_raw_ax_prod ON raw_ax (production);
CREATE INDEX idx_raw_ax_wc ON raw_ax (work_center);

CREATE TABLE master_cycletime (
    id BIGSERIAL PRIMARY KEY,
    item_number TEXT NOT NULL,
    work_center TEXT NOT NULL,
    cycle_time_sec DOUBLE PRECISION NOT NULL CHECK (cycle_time_sec > 0),
    mp DOUBLE PRECISION NOT NULL CHECK (mp > 0),
    berat_per_kemasan DOUBLE PRECISION NOT NULL CHECK (berat_per_kemasan > 0),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (item_number, work_center)
);

CREATE TABLE repacking_entries (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    raw_ax_id BIGINT NULL REFERENCES raw_ax(id) ON DELETE SET NULL,
    production TEXT NOT NULL DEFAULT '',
    item_number TEXT NOT NULL DEFAULT '',
    item_name TEXT NOT NULL DEFAULT '',
    work_center TEXT NOT NULL DEFAULT '',
    quantity DOUBLE PRECISION NOT NULL DEFAULT 0,
    employee_id TEXT NOT NULL REFERENCES employees(id) ON DELETE RESTRICT,
    employee_name TEXT NOT NULL,
    cycle_time_sec DOUBLE PRECISION NOT NULL CHECK (cycle_time_sec > 0),
    man_power DOUBLE PRECISION NOT NULL CHECK (man_power > 0),
    work_hours_per_person DOUBLE PRECISION NOT NULL DEFAULT 8 CHECK (work_hours_per_person > 0),
    berat_per_kemasan DOUBLE PRECISION NOT NULL CHECK (berat_per_kemasan > 0),
    aktual_qty_kemasan DOUBLE PRECISION NOT NULL CHECK (aktual_qty_kemasan >= 0),
    updated_by UUID NULL REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_repacking_entries_raw_ax ON repacking_entries (raw_ax_id);
CREATE INDEX idx_repacking_entries_emp ON repacking_entries (employee_id);

-- +goose Down
DROP TABLE IF EXISTS repacking_entries;
DROP TABLE IF EXISTS master_cycletime;
DROP TABLE IF EXISTS raw_ax;
DROP TABLE IF EXISTS work_centers;
DROP TABLE IF EXISTS employees;
