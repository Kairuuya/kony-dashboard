package imports

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type MultiSheetSaver interface {
	SaveMultiSheetData(ctx context.Context, batchID uuid.UUID, data MultiSheetWorkbook) error
}

// SaveMultiSheetData persists all parsed master and operational input sheets for a batch.
func (r *PostgresRepository) SaveMultiSheetData(ctx context.Context, batchID uuid.UUID, data MultiSheetWorkbook) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	tables := []string{
		"snapshot_master_work_centers",
		"snapshot_master_activities",
		"snapshot_master_loading_rules",
		"snapshot_master_process_rules",
		"snapshot_master_pouring",
		"snapshot_production_overrides",
		"snapshot_production_actuals",
		"snapshot_working_hours",
		"snapshot_daily_activities",
		"snapshot_additional_schedules",
	}
	for _, tbl := range tables {
		if _, err := tx.Exec(ctx, "DELETE FROM "+tbl+" WHERE import_batch_id = $1", batchID); err != nil {
			return err
		}
	}

	for _, m := range data.MasterWorkCenters {
		if _, err := tx.Exec(ctx, `
			INSERT INTO snapshot_master_work_centers (import_batch_id, row_no, work_center, machine_type, pairing_work_center, status)
			VALUES ($1, $2, $3, $4, $5, $6)
		`, batchID, m.RowNo, m.WorkCenter, m.MachineType, m.PairingWorkCenter, m.Status); err != nil {
			return err
		}
	}

	for _, m := range data.MasterActivities {
		if _, err := tx.Exec(ctx, `
			INSERT INTO snapshot_master_activities (import_batch_id, activity_id, activity_name, activity_scope, machine_type, work_center, packaging_type, calculation_basis, item_number, default_ct_sec, default_mp, status)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		`, batchID, m.ActivityID, m.ActivityName, m.ActivityScope, m.MachineType, m.WorkCenter, m.PackagingType, m.CalculationBasis, m.ItemNumber, m.DefaultCTSec, m.DefaultMP, m.Status); err != nil {
			return err
		}
	}

	for _, m := range data.MasterLoadingRules {
		if _, err := tx.Exec(ctx, `
			INSERT INTO snapshot_master_loading_rules (import_batch_id, item_number, product_name, loading_type, activity_id, status)
			VALUES ($1, $2, $3, $4, $5, $6)
		`, batchID, m.ItemNumber, m.ProductName, m.LoadingType, m.ActivityID, m.Status); err != nil {
			return err
		}
	}

	for _, m := range data.MasterProcessRules {
		if _, err := tx.Exec(ctx, `
			INSERT INTO snapshot_master_process_rules (import_batch_id, rule_id, from_item_number, from_product, to_item_number, to_product, work_center, process_type, additional_cycle, status)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		`, batchID, m.RuleID, m.FromItemNumber, m.FromProduct, m.ToItemNumber, m.ToProduct, m.WorkCenter, m.ProcessType, m.AdditionalCycle, m.Status); err != nil {
			return err
		}
	}

	for _, m := range data.MasterPouring {
		if _, err := tx.Exec(ctx, `
			INSERT INTO snapshot_master_pouring (import_batch_id, item_number, product_name, basis_quantity_kg, sak_per_basis, drum_per_basis, status, mapping_status)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		`, batchID, m.ItemNumber, m.ProductName, m.BasisQuantityKg, m.SakPerBasis, m.DrumPerBasis, m.Status, m.MappingStatus); err != nil {
			return err
		}
	}

	for _, m := range data.ProductionOverrides {
		if _, err := tx.Exec(ctx, `
			INSERT INTO snapshot_production_overrides (import_batch_id, production_order, production_batch, override_ct_sec, override_mp, override_cycle, override_pouring_sak, override_pouring_drum, data_status)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		`, batchID, m.ProductionOrder, m.ProductionBatch, m.OverrideCTSec, m.OverrideMP, m.OverrideCycle, m.OverridePouringSak, m.OverridePouringDrum, m.DataStatus); err != nil {
			return err
		}
	}

	for _, m := range data.ProductionActuals {
		if _, err := tx.Exec(ctx, `
			INSERT INTO snapshot_production_actuals (import_batch_id, production_order, production_batch, schedule_date, actual_production_date, item_number, product_name, work_center, planning_quantity_kg, actual_material_input_kg, actual_output_kg, loss_kg, data_status)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		`, batchID, m.ProductionOrder, m.ProductionBatch, m.ScheduleDate, m.ActualProductionDate, m.ItemNumber, m.ProductName, m.WorkCenter, m.PlanningQuantityKg, m.ActualMaterialInputKg, m.ActualOutputKg, m.LossKg, m.DataStatus); err != nil {
			return err
		}
	}

	for _, m := range data.WorkingHours {
		if _, err := tx.Exec(ctx, `
			INSERT INTO snapshot_working_hours (import_batch_id, work_date, shift, actual_mp, working_hours, overtime_mh, total_working_hours_mh, remarks)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		`, batchID, m.WorkDate, m.Shift, m.ActualMP, m.WorkingHours, m.OvertimeMH, m.TotalWorkingHoursMH, m.Remarks); err != nil {
			return err
		}
	}

	for _, m := range data.DailyActivities {
		if _, err := tx.Exec(ctx, `
			INSERT INTO snapshot_daily_activities (import_batch_id, activity_date, activity_id, activity_name, activity_type, loading_hours_mh, data_status)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
		`, batchID, m.ActivityDate, m.ActivityID, m.ActivityName, m.ActivityType, m.LoadingHoursMH, m.DataStatus); err != nil {
			return err
		}
	}

	for _, m := range data.AdditionalSchedules {
		if _, err := tx.Exec(ctx, `
			INSERT INTO snapshot_additional_schedules (import_batch_id, schedule_date, work_center, activity_name, activity_id, cycle, ct_sec, mp, loading_hours_mh, data_status)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		`, batchID, m.ScheduleDate, m.WorkCenter, m.ActivityName, m.ActivityID, m.Cycle, m.CTSec, m.MP, m.LoadingHoursMH, m.DataStatus); err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

var _ *pgxpool.Pool
