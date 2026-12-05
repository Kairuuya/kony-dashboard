package analytics

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"kony-dashboard/apps/api/internal/analytics/engine"
	"kony-dashboard/apps/api/internal/imports"
)

// GetAxDashboard loads snapshot rows, master/input tables, and active formula rules from PostgreSQL.
func (r *PostgresRepository) GetAxDashboard(
	ctx context.Context,
	snapshotID *uuid.UUID,
	startDate, endDate string,
) (engine.DashboardPeriodMetrics, error) {
	var batchID uuid.UUID
	if snapshotID != nil {
		batchID = *snapshotID
	} else {
		err := r.pool.QueryRow(ctx, `
			SELECT id FROM import_batches
			WHERE state = 'applied'
			ORDER BY applied_at DESC NULLS LAST, uploaded_at DESC
			LIMIT 1
		`).Scan(&batchID)
		if err != nil {
			return engine.DashboardPeriodMetrics{
				PeriodStatus:       engine.PeriodNoData,
				Trends:             []engine.TrendSeriesPoint{},
				MachinePerformance: []engine.MachinePerformanceRow{},
				DataCompleteness:   engine.DataCompletenessSummary{UnresolvedIssues: []engine.RowValidationIssue{}},
			}, nil
		}
	}

	input := engine.EngineInput{SecondsPerHour: r.loadSecondsPerHour(ctx)}

	// Load raw_ax rows from import_staging_rows (snapshot-isolated)
	rows, err := r.pool.Query(ctx, `
		SELECT production_code, item_number, COALESCE(text_description, ''), quantity::float8,
		       work_center_raw, production_batch, schedule_date, COALESCE(item_name, '')
		FROM import_staging_rows
		WHERE import_batch_id = $1 AND is_valid = TRUE
		ORDER BY row_number ASC
	`, batchID)
	if err != nil {
		return engine.DashboardPeriodMetrics{}, fmt.Errorf("query import_staging_rows: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var rItem engine.AxRowInput
		var sched *time.Time
		if err := rows.Scan(
			&rItem.Production, &rItem.ItemNumber, &rItem.Text, &rItem.Quantity,
			&rItem.WorkCenter, &rItem.ProductionBatch, &sched, &rItem.ItemName,
		); err != nil {
			return engine.DashboardPeriodMetrics{}, fmt.Errorf("scan import_staging_rows: %w", err)
		}
		if sched != nil {
			rItem.ScheduleDate = *sched
			input.AxRows = append(input.AxRows, rItem)
		}
	}
	if err := rows.Err(); err != nil {
		return engine.DashboardPeriodMetrics{}, err
	}

	// Load master_work_center
	wcRows, err := r.pool.Query(ctx, `SELECT row_no, work_center, machine_type, pairing_work_center, status FROM snapshot_master_work_centers WHERE import_batch_id = $1 ORDER BY id ASC`, batchID)
	if err != nil {
		return engine.DashboardPeriodMetrics{}, fmt.Errorf("query snapshot_master_work_centers: %w", err)
	}
	defer wcRows.Close()
	for wcRows.Next() {
		var m imports.MasterWorkCenterRow
		if err := wcRows.Scan(&m.RowNo, &m.WorkCenter, &m.MachineType, &m.PairingWorkCenter, &m.Status); err != nil {
			return engine.DashboardPeriodMetrics{}, err
		}
		input.MasterWorkCenters = append(input.MasterWorkCenters, m)
	}

	// Load master_activity
	actRows, err := r.pool.Query(ctx, `SELECT activity_id, activity_name, activity_scope, machine_type, work_center, packaging_type, calculation_basis, item_number, default_ct_sec, default_mp, status FROM snapshot_master_activities WHERE import_batch_id = $1 ORDER BY id ASC`, batchID)
	if err != nil {
		return engine.DashboardPeriodMetrics{}, fmt.Errorf("query snapshot_master_activities: %w", err)
	}
	defer actRows.Close()
	for actRows.Next() {
		var m imports.MasterActivityRow
		if err := actRows.Scan(&m.ActivityID, &m.ActivityName, &m.ActivityScope, &m.MachineType, &m.WorkCenter, &m.PackagingType, &m.CalculationBasis, &m.ItemNumber, &m.DefaultCTSec, &m.DefaultMP, &m.Status); err != nil {
			return engine.DashboardPeriodMetrics{}, err
		}
		input.MasterActivities = append(input.MasterActivities, m)
	}

	// Load master_loading_rule
	lrRows, err := r.pool.Query(ctx, `SELECT item_number, product_name, loading_type, activity_id, status FROM snapshot_master_loading_rules WHERE import_batch_id = $1 ORDER BY id ASC`, batchID)
	if err != nil {
		return engine.DashboardPeriodMetrics{}, fmt.Errorf("query snapshot_master_loading_rules: %w", err)
	}
	defer lrRows.Close()
	for lrRows.Next() {
		var m imports.MasterLoadingRuleRow
		if err := lrRows.Scan(&m.ItemNumber, &m.ProductName, &m.LoadingType, &m.ActivityID, &m.Status); err != nil {
			return engine.DashboardPeriodMetrics{}, err
		}
		input.MasterLoadingRules = append(input.MasterLoadingRules, m)
	}

	// Load master_process_rule
	prRows, err := r.pool.Query(ctx, `SELECT rule_id, from_item_number, from_product, to_item_number, to_product, work_center, process_type, additional_cycle, status FROM snapshot_master_process_rules WHERE import_batch_id = $1 ORDER BY id ASC`, batchID)
	if err != nil {
		return engine.DashboardPeriodMetrics{}, fmt.Errorf("query snapshot_master_process_rules: %w", err)
	}
	defer prRows.Close()
	for prRows.Next() {
		var m imports.MasterProcessRuleRow
		if err := prRows.Scan(&m.RuleID, &m.FromItemNumber, &m.FromProduct, &m.ToItemNumber, &m.ToProduct, &m.WorkCenter, &m.ProcessType, &m.AdditionalCycle, &m.Status); err != nil {
			return engine.DashboardPeriodMetrics{}, err
		}
		input.MasterProcessRules = append(input.MasterProcessRules, m)
	}

	// Load master_pouring
	pRows, err := r.pool.Query(ctx, `SELECT item_number, product_name, basis_quantity_kg, sak_per_basis, drum_per_basis, status, mapping_status FROM snapshot_master_pouring WHERE import_batch_id = $1 ORDER BY id ASC`, batchID)
	if err != nil {
		return engine.DashboardPeriodMetrics{}, fmt.Errorf("query snapshot_master_pouring: %w", err)
	}
	defer pRows.Close()
	for pRows.Next() {
		var m imports.MasterPouringRow
		if err := pRows.Scan(&m.ItemNumber, &m.ProductName, &m.BasisQuantityKg, &m.SakPerBasis, &m.DrumPerBasis, &m.Status, &m.MappingStatus); err != nil {
			return engine.DashboardPeriodMetrics{}, err
		}
		input.MasterPouring = append(input.MasterPouring, m)
	}

	// Load production_override_input
	ovRows, err := r.pool.Query(ctx, `SELECT production_order, production_batch, override_ct_sec, override_mp, override_cycle, override_pouring_sak, override_pouring_drum, data_status FROM snapshot_production_overrides WHERE import_batch_id = $1 ORDER BY id ASC`, batchID)
	if err != nil {
		return engine.DashboardPeriodMetrics{}, fmt.Errorf("query snapshot_production_overrides: %w", err)
	}
	defer ovRows.Close()
	for ovRows.Next() {
		var m imports.ProductionOverrideRow
		if err := ovRows.Scan(&m.ProductionOrder, &m.ProductionBatch, &m.OverrideCTSec, &m.OverrideMP, &m.OverrideCycle, &m.OverridePouringSak, &m.OverridePouringDrum, &m.DataStatus); err != nil {
			return engine.DashboardPeriodMetrics{}, err
		}
		input.ProductionOverrides = append(input.ProductionOverrides, m)
	}

	// Load production_actual_input
	paRows, err := r.pool.Query(ctx, `SELECT production_order, production_batch, schedule_date, actual_production_date, item_number, product_name, work_center, planning_quantity_kg, actual_material_input_kg, actual_output_kg, loss_kg, data_status FROM snapshot_production_actuals WHERE import_batch_id = $1 ORDER BY id ASC`, batchID)
	if err != nil {
		return engine.DashboardPeriodMetrics{}, fmt.Errorf("query snapshot_production_actuals: %w", err)
	}
	defer paRows.Close()
	for paRows.Next() {
		var m imports.ProductionActualRow
		if err := paRows.Scan(&m.ProductionOrder, &m.ProductionBatch, &m.ScheduleDate, &m.ActualProductionDate, &m.ItemNumber, &m.ProductName, &m.WorkCenter, &m.PlanningQuantityKg, &m.ActualMaterialInputKg, &m.ActualOutputKg, &m.LossKg, &m.DataStatus); err != nil {
			return engine.DashboardPeriodMetrics{}, err
		}
		input.ProductionActuals = append(input.ProductionActuals, m)
	}

	// Load working_hours_input
	whRows, err := r.pool.Query(ctx, `SELECT work_date, shift, actual_mp, working_hours, overtime_mh, total_working_hours_mh, remarks FROM snapshot_working_hours WHERE import_batch_id = $1 ORDER BY id ASC`, batchID)
	if err != nil {
		return engine.DashboardPeriodMetrics{}, fmt.Errorf("query snapshot_working_hours: %w", err)
	}
	defer whRows.Close()
	for whRows.Next() {
		var m imports.WorkingHoursRow
		if err := whRows.Scan(&m.WorkDate, &m.Shift, &m.ActualMP, &m.WorkingHours, &m.OvertimeMH, &m.TotalWorkingHoursMH, &m.Remarks); err != nil {
			return engine.DashboardPeriodMetrics{}, err
		}
		input.WorkingHours = append(input.WorkingHours, m)
	}

	// Load daily_activity + daily_activity_input
	daRows, err := r.pool.Query(ctx, `SELECT activity_date, activity_id, activity_name, activity_type, loading_hours_mh, data_status FROM snapshot_daily_activities WHERE import_batch_id = $1 ORDER BY id ASC`, batchID)
	if err != nil {
		return engine.DashboardPeriodMetrics{}, fmt.Errorf("query snapshot_daily_activities: %w", err)
	}
	defer daRows.Close()
	for daRows.Next() {
		var m imports.DailyActivityRow
		if err := daRows.Scan(&m.ActivityDate, &m.ActivityID, &m.ActivityName, &m.ActivityType, &m.LoadingHoursMH, &m.DataStatus); err != nil {
			return engine.DashboardPeriodMetrics{}, err
		}
		input.DailyActivities = append(input.DailyActivities, m)
	}

	// Load schedule_additional_input
	asRows, err := r.pool.Query(ctx, `SELECT schedule_date, work_center, activity_name, activity_id, cycle, ct_sec, mp, loading_hours_mh, data_status FROM snapshot_additional_schedules WHERE import_batch_id = $1 ORDER BY id ASC`, batchID)
	if err != nil {
		return engine.DashboardPeriodMetrics{}, fmt.Errorf("query snapshot_additional_schedules: %w", err)
	}
	defer asRows.Close()
	for asRows.Next() {
		var m imports.AdditionalScheduleRow
		if err := asRows.Scan(&m.ScheduleDate, &m.WorkCenter, &m.ActivityName, &m.ActivityID, &m.Cycle, &m.CTSec, &m.MP, &m.LoadingHoursMH, &m.DataStatus); err != nil {
			return engine.DashboardPeriodMetrics{}, err
		}
		input.AdditionalSchedules = append(input.AdditionalSchedules, m)
	}

	return engine.ComputeDashboardMetrics(input, startDate, endDate), nil
}

func (r *PostgresRepository) loadSecondsPerHour(ctx context.Context) float64 {
	var rawCfg json.RawMessage
	err := r.pool.QueryRow(ctx, `
		SELECT structured_config FROM formula_rules WHERE rule_key = 'packing_loading_hours'
	`).Scan(&rawCfg)
	if err != nil {
		return 3600
	}
	var cfg struct {
		SecondsPerHour float64 `json:"secondsPerHour"`
	}
	if err := json.Unmarshal(rawCfg, &cfg); err == nil && cfg.SecondsPerHour > 0 {
		return cfg.SecondsPerHour
	}
	return 3600
}
