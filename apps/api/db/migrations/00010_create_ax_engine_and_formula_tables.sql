-- +goose Up
CREATE TABLE snapshot_master_work_centers (
    id BIGSERIAL PRIMARY KEY,
    import_batch_id UUID NOT NULL REFERENCES import_batches(id) ON DELETE CASCADE,
    row_no INT NOT NULL DEFAULT 0,
    work_center TEXT NOT NULL,
    machine_type TEXT NOT NULL,
    pairing_work_center TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'Active'
);
CREATE INDEX idx_smwc_batch ON snapshot_master_work_centers (import_batch_id);

CREATE TABLE snapshot_master_activities (
    id BIGSERIAL PRIMARY KEY,
    import_batch_id UUID NOT NULL REFERENCES import_batches(id) ON DELETE CASCADE,
    activity_id TEXT NOT NULL,
    activity_name TEXT NOT NULL,
    activity_scope TEXT NOT NULL DEFAULT '',
    machine_type TEXT NOT NULL DEFAULT '',
    work_center TEXT NOT NULL DEFAULT '',
    packaging_type TEXT NOT NULL DEFAULT '',
    calculation_basis TEXT NOT NULL DEFAULT '',
    item_number TEXT NOT NULL DEFAULT '',
    default_ct_sec DOUBLE PRECISION NOT NULL DEFAULT 0,
    default_mp DOUBLE PRECISION NOT NULL DEFAULT 0,
    status TEXT NOT NULL DEFAULT 'Active'
);
CREATE INDEX idx_sma_batch ON snapshot_master_activities (import_batch_id);

CREATE TABLE snapshot_master_loading_rules (
    id BIGSERIAL PRIMARY KEY,
    import_batch_id UUID NOT NULL REFERENCES import_batches(id) ON DELETE CASCADE,
    item_number TEXT NOT NULL,
    product_name TEXT NOT NULL DEFAULT '',
    loading_type TEXT NOT NULL DEFAULT '',
    activity_id TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'Active'
);
CREATE INDEX idx_smlr_batch ON snapshot_master_loading_rules (import_batch_id);

CREATE TABLE snapshot_master_pouring (
    id BIGSERIAL PRIMARY KEY,
    import_batch_id UUID NOT NULL REFERENCES import_batches(id) ON DELETE CASCADE,
    item_number TEXT NOT NULL,
    product_name TEXT NOT NULL DEFAULT '',
    basis_quantity_kg DOUBLE PRECISION NOT NULL DEFAULT 0,
    sak_per_basis DOUBLE PRECISION NOT NULL DEFAULT 0,
    drum_per_basis DOUBLE PRECISION NOT NULL DEFAULT 0,
    status TEXT NOT NULL DEFAULT 'Active',
    mapping_status TEXT NOT NULL DEFAULT ''
);
CREATE INDEX idx_smp_batch ON snapshot_master_pouring (import_batch_id);

CREATE TABLE snapshot_production_overrides (
    id BIGSERIAL PRIMARY KEY,
    import_batch_id UUID NOT NULL REFERENCES import_batches(id) ON DELETE CASCADE,
    production_order TEXT NOT NULL,
    production_batch TEXT NOT NULL DEFAULT '',
    override_ct_sec DOUBLE PRECISION NULL,
    override_mp DOUBLE PRECISION NULL,
    override_cycle DOUBLE PRECISION NULL,
    override_pouring_sak DOUBLE PRECISION NULL,
    override_pouring_drum DOUBLE PRECISION NULL,
    data_status TEXT NOT NULL DEFAULT ''
);
CREATE INDEX idx_spo_batch ON snapshot_production_overrides (import_batch_id);

CREATE TABLE snapshot_production_actuals (
    id BIGSERIAL PRIMARY KEY,
    import_batch_id UUID NOT NULL REFERENCES import_batches(id) ON DELETE CASCADE,
    production_order TEXT NOT NULL,
    production_batch TEXT NOT NULL DEFAULT '',
    schedule_date DATE NULL,
    actual_production_date DATE NULL,
    item_number TEXT NOT NULL DEFAULT '',
    product_name TEXT NOT NULL DEFAULT '',
    work_center TEXT NOT NULL DEFAULT '',
    planning_quantity_kg DOUBLE PRECISION NOT NULL DEFAULT 0,
    actual_material_input_kg DOUBLE PRECISION NOT NULL DEFAULT 0,
    actual_output_kg DOUBLE PRECISION NOT NULL DEFAULT 0,
    loss_kg DOUBLE PRECISION NOT NULL DEFAULT 0,
    data_status TEXT NOT NULL DEFAULT ''
);
CREATE INDEX idx_spa_batch ON snapshot_production_actuals (import_batch_id);

CREATE TABLE snapshot_working_hours (
    id BIGSERIAL PRIMARY KEY,
    import_batch_id UUID NOT NULL REFERENCES import_batches(id) ON DELETE CASCADE,
    work_date DATE NOT NULL,
    shift TEXT NOT NULL DEFAULT '',
    actual_mp DOUBLE PRECISION NOT NULL DEFAULT 0,
    working_hours DOUBLE PRECISION NOT NULL DEFAULT 0,
    overtime_mh DOUBLE PRECISION NOT NULL DEFAULT 0,
    total_working_hours_mh DOUBLE PRECISION NOT NULL DEFAULT 0,
    remarks TEXT NOT NULL DEFAULT ''
);
CREATE INDEX idx_swh_batch ON snapshot_working_hours (import_batch_id);

CREATE TABLE snapshot_daily_activities (
    id BIGSERIAL PRIMARY KEY,
    import_batch_id UUID NOT NULL REFERENCES import_batches(id) ON DELETE CASCADE,
    activity_date DATE NOT NULL,
    activity_id TEXT NOT NULL DEFAULT '',
    activity_name TEXT NOT NULL DEFAULT '',
    activity_type TEXT NOT NULL DEFAULT 'DAILY',
    loading_hours_mh DOUBLE PRECISION NOT NULL DEFAULT 0,
    data_status TEXT NOT NULL DEFAULT 'READY'
);
CREATE INDEX idx_sda_batch ON snapshot_daily_activities (import_batch_id);

CREATE TABLE snapshot_additional_schedules (
    id BIGSERIAL PRIMARY KEY,
    import_batch_id UUID NOT NULL REFERENCES import_batches(id) ON DELETE CASCADE,
    schedule_date DATE NOT NULL,
    work_center TEXT NOT NULL DEFAULT '',
    activity_name TEXT NOT NULL DEFAULT '',
    activity_id TEXT NOT NULL DEFAULT '',
    cycle DOUBLE PRECISION NOT NULL DEFAULT 0,
    ct_sec DOUBLE PRECISION NOT NULL DEFAULT 0,
    mp DOUBLE PRECISION NOT NULL DEFAULT 0,
    loading_hours_mh DOUBLE PRECISION NOT NULL DEFAULT 0,
    data_status TEXT NOT NULL DEFAULT 'READY'
);
CREATE INDEX idx_sas_batch ON snapshot_additional_schedules (import_batch_id);

CREATE TABLE formula_rules (
    rule_key TEXT PRIMARY KEY,
    label TEXT NOT NULL,
    description TEXT NOT NULL,
    category TEXT NOT NULL,
    active_mode TEXT NOT NULL DEFAULT 'structured' CHECK (active_mode IN ('structured', 'dsl')),
    structured_config JSONB NOT NULL DEFAULT '{}'::jsonb,
    dsl_expression TEXT NOT NULL,
    default_dsl_expression TEXT NOT NULL,
    updated_by UUID NULL REFERENCES users(id),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO formula_rules (rule_key, label, description, category, active_mode, structured_config, dsl_expression, default_dsl_expression) VALUES
('packing_loading_hours', 'Packing Loading Hours (MH)', 'Menghitung jam kerja packing berdasarkan Quantity, Packing CT, dan Packing MP.', 'loading', 'structured', '{"secondsPerHour": 3600, "requiredMachineType": "PACKING"}'::jsonb, 'IF(@machine_type <> "PACKING", 0, IF(AND(ISNUMBER(@packing_ct), ISNUMBER(@packing_mp)), @quantity * @packing_ct * @packing_mp / 3600, 0))', 'IF(@machine_type <> "PACKING", 0, IF(AND(ISNUMBER(@packing_ct), ISNUMBER(@packing_mp)), @quantity * @packing_ct * @packing_mp / 3600, 0))'),
('prepare_loading_hours', 'Prepare Loading Hours (MH)', 'Menghitung jam persiapan packing berdasarkan Quantity, Prepare CT, dan Prepare MP.', 'loading', 'structured', '{"secondsPerHour": 3600, "requiredMachineType": "PACKING"}'::jsonb, 'IF(@machine_type <> "PACKING", 0, IF(AND(ISNUMBER(@prepare_ct), ISNUMBER(@prepare_mp)), @quantity * @prepare_ct * @prepare_mp / 3600, 0))', 'IF(@machine_type <> "PACKING", 0, IF(AND(ISNUMBER(@prepare_ct), ISNUMBER(@prepare_mp)), @quantity * @prepare_ct * @prepare_mp / 3600, 0))'),
('production_loading_hours', 'Production Loading Hours (MH)', 'Menghitung jam proses produksi berdasarkan Cycle, Final Production CT, dan Final Production MP.', 'loading', 'structured', '{"secondsPerHour": 3600, "requiredMachineType": "PROSES"}'::jsonb, 'IF(@machine_type <> "PROSES", 0, @production_cycle * @production_ct * @production_mp / 3600)', 'IF(@machine_type <> "PROSES", 0, @production_cycle * @production_ct * @production_mp / 3600)'),
('pouring_loading_hours', 'Pouring Loading Hours (MH)', 'Menghitung total jam penuangan PVA/Filler dan Drum/Sisa/Repro.', 'loading', 'structured', '{"secondsPerHour": 3600, "requiredMachineType": "PROSES"}'::jsonb, 'IF(@machine_type <> "PROSES", 0, @pva_pouring_hours + @drum_pouring_hours)', 'IF(@machine_type <> "PROSES", 0, @pva_pouring_hours + @drum_pouring_hours)'),
('spray_loading_hours', 'Spray Loading Hours (MH)', 'Menghitung jam semprot reaktor berdasarkan Spray CT, Spray MP, dan Cycle.', 'loading', 'structured', '{"secondsPerHour": 3600, "requiredMachineType": "PROSES"}'::jsonb, 'IF(@machine_type <> "PROSES", 0, @spray_ct * @spray_mp * @production_cycle / 3600)', 'IF(@machine_type <> "PROSES", 0, @spray_ct * @spray_mp * @production_cycle / 3600)'),
('whe_percent', 'Working Hours Efficiency (%)', 'Rasio Total Loading Hours terhadap Available Working Hours dalam persen.', 'kpi', 'structured', '{"targetPercent": 100, "overloadThresholdPercent": 100}'::jsonb, 'IF(@available_working_hours <= 0, 0, @total_loading_hours / @available_working_hours * 100)', 'IF(@available_working_hours <= 0, 0, @total_loading_hours / @available_working_hours * 100)'),
('productivity_index', 'Productivity Index (Kg/MH)', 'Rasio Tonnage terhadap Available Working Hours.', 'kpi', 'structured', '{"basis": "actual_material_input"}'::jsonb, 'IF(@available_working_hours <= 0, 0, @actual_material_input / @available_working_hours)', 'IF(@available_working_hours <= 0, 0, @actual_material_input / @available_working_hours)'),
('production_achievement', 'Production Achievement (%)', 'Persentase pencapaian Actual Output (COMPLETE) terhadap Planning Tonnage.', 'kpi', 'structured', '{"requireCompleteStatus": true}'::jsonb, 'IF(@planning_tonnage <= 0, 0, @actual_output / @planning_tonnage * 100)', 'IF(@planning_tonnage <= 0, 0, @actual_output / @planning_tonnage * 100)');

-- +goose Down
DROP TABLE IF EXISTS formula_rules;
DROP TABLE IF EXISTS snapshot_additional_schedules;
DROP TABLE IF EXISTS snapshot_daily_activities;
DROP TABLE IF EXISTS snapshot_working_hours;
DROP TABLE IF EXISTS snapshot_production_actuals;
DROP TABLE IF EXISTS snapshot_production_overrides;
DROP TABLE IF EXISTS snapshot_master_pouring;
DROP TABLE IF EXISTS snapshot_master_loading_rules;
DROP TABLE IF EXISTS snapshot_master_activities;
DROP TABLE IF EXISTS snapshot_master_work_centers;
