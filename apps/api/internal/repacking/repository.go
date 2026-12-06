package repacking

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	ImportWorkbook(ctx context.Context, parsed *ParsedWorkbook) (*ImportSummary, error)
	ListOrders(ctx context.Context) ([]RepackingOrderView, error)
	GetDashboard(ctx context.Context, filter DashboardFilter) (*DashboardSummary, error)
	CreateOrder(ctx context.Context, userID uuid.UUID, in CreateOrderInput) (*RepackingEntry, error)
	UpdateOrder(ctx context.Context, userID uuid.UUID, id string, in UpdateOrderInput) (*RepackingEntry, error)
	DeleteOrder(ctx context.Context, id uuid.UUID) error
	RemoveSourceOrder(ctx context.Context, rawID int64, userID uuid.UUID) error

	ListEmployees(ctx context.Context) ([]Employee, error)
	UpsertEmployee(ctx context.Context, emp Employee) (*Employee, error)
	DeleteEmployee(ctx context.Context, id string) error

	ListWorkCenters(ctx context.Context) ([]WorkCenter, error)
	UpsertWorkCenter(ctx context.Context, wc WorkCenter) (*WorkCenter, error)
	DeleteWorkCenter(ctx context.Context, id int64) error

	ListCycleTimes(ctx context.Context) ([]MasterCycleTime, error)
	ListCycleNameAliases(ctx context.Context) ([]CycleNameAlias, error)
	SaveCycleNameAlias(ctx context.Context, alias CycleNameAlias) error
	UpsertCycleTime(ctx context.Context, ct MasterCycleTime) (*MasterCycleTime, error)
	CreateCycleTime(ctx context.Context, ct MasterCycleTime) (*MasterCycleTime, error)
	DeleteCycleTime(ctx context.Context, id int64) error
	ListActivityStandards(ctx context.Context) ([]ActivityStandard, error)
	SaveActivityStandard(ctx context.Context, item ActivityStandard) (*ActivityStandard, error)
	DeleteActivityStandard(ctx context.Context, id int64) error
	ListActivityLogs(ctx context.Context) ([]ActivityLog, error)
	SaveActivityLog(ctx context.Context, item ActivityLog) (*ActivityLog, error)
	DeleteActivityLog(ctx context.Context, id int64) error
}

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) ImportWorkbook(ctx context.Context, parsed *ParsedWorkbook) (*ImportSummary, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	summary := &ImportSummary{SkippedOrEmptyCount: parsed.SkippedCount}

	for _, emp := range parsed.Employees {
		_, err := tx.Exec(ctx, `
			INSERT INTO employees (id, name, position, status, updated_at)
			VALUES ($1, $2, $3, $4, NOW())
			ON CONFLICT (id) DO UPDATE SET
				name = EXCLUDED.name,
				position = EXCLUDED.position,
				status = EXCLUDED.status,
				updated_at = NOW()
		`, emp.ID, emp.Name, emp.Position, emp.Status)
		if err != nil {
			return nil, fmt.Errorf("upsert employee %s: %w", emp.ID, err)
		}
		summary.EmployeesCount++
	}

	centers, err := listWorkCenters(ctx, tx)
	if err != nil {
		return nil, err
	}
	validCycles, rejected := validateWorkbookCycles(parsed.CycleTimes, indexWorkCenters(centers))
	summary.RejectedCycleTimes = len(rejected)

	for _, ct := range validCycles {
		_, err := tx.Exec(ctx, `
			INSERT INTO master_cycletime (item_number, work_center, cycle_time_sec, mp, berat_per_kemasan, updated_at)
			VALUES ($1, $2, $3, $4, $5, NOW())
			ON CONFLICT (item_number, work_center) DO UPDATE SET
				cycle_time_sec = EXCLUDED.cycle_time_sec,
				mp = EXCLUDED.mp,
				berat_per_kemasan = EXCLUDED.berat_per_kemasan,
				updated_at = NOW()
		`, ct.ItemNumber, ct.WorkCenter, ct.CycleTimeSec, ct.MP, ct.BeratPerKemasan)
		if err != nil {
			return nil, fmt.Errorf("upsert master_cycletime (%s,%s): %w", ct.ItemNumber, ct.WorkCenter, err)
		}
		summary.CycleTimesCount++
	}

	for _, row := range parsed.RawAX {
		_, err := tx.Exec(ctx, `
			INSERT INTO raw_ax (
				production, item_number, text, quantity, status, remain_status,
				pool, work_center, production_batch, schedule_date, module_id, item_name
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
			ON CONFLICT (production, production_batch, work_center) DO UPDATE SET
				item_number = EXCLUDED.item_number,
				text = EXCLUDED.text,
				quantity = EXCLUDED.quantity,
				status = EXCLUDED.status,
				remain_status = EXCLUDED.remain_status,
				pool = EXCLUDED.pool,
				schedule_date = EXCLUDED.schedule_date,
				module_id = EXCLUDED.module_id,
				item_name = EXCLUDED.item_name
		`, row.Production, row.ItemNumber, row.Text, row.Quantity, row.Status, row.RemainStatus,
			row.Pool, row.WorkCenter, row.ProductionBatch, row.ScheduleDate, row.ModuleID, row.ItemName)
		if err != nil {
			return nil, fmt.Errorf("upsert raw_ax %s: %w", row.Production, err)
		}
		summary.RawAXCount++
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit repacking import: %w", err)
	}
	return summary, nil
}

func (r *PostgresRepository) ListOrders(ctx context.Context) ([]RepackingOrderView, error) {
	result, err := r.listOrders(ctx)
	if err != nil {
		return nil, err
	}
	activities, err := r.ListActivityLogs(ctx)
	if err != nil {
		return nil, err
	}
	days := calculateDailyMetrics(result, false, false)
	addActivityLoading(days, activities, false, DashboardFilter{})
	extendedDays := calculateDailyMetrics(result, false, true)
	addActivityLoading(extendedDays, activities, false, DashboardFilter{IncludeOptional: true})
	for i := range result {
		if result[i].ScheduleDate != nil {
			result[i].DailyMetrics = days[*result[i].ScheduleDate]
			result[i].ExtendedDailyMetrics = extendedDays[*result[i].ScheduleDate]
		}
	}
	return result, nil
}

func (r *PostgresRepository) listOrders(ctx context.Context) ([]RepackingOrderView, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT
			ra.id AS raw_ax_id,
			re.id::text AS entry_id,
			ra.production, ra.item_number, ra.text, ra.quantity, ra.status,
			ra.remain_status, ra.pool, ra.work_center, ra.production_batch,
			TO_CHAR(ra.schedule_date, 'YYYY-MM-DD') AS schedule_date,
			ra.module_id, ra.item_name,
			COALESCE(re.employee_id, '') AS employee_id,
			COALESCE(re.employee_ids, '{}') AS employee_ids,
			COALESCE(e.name, re.employee_name, '') AS employee_name,
			COALESCE(re.cycle_time_sec, mc.cycle_time_sec, 0) AS cycle_time_sec,
			COALESCE(re.man_power, mc.mp, 0) AS man_power,
			COALESCE(re.actual_employee_count, re.man_power, mc.mp, 0) AS actual_employee_count,
			COALESCE(re.work_hours_per_person, 8) AS work_hours_per_person,
			COALESCE(re.berat_per_kemasan, mc.berat_per_kemasan, 0) AS berat_per_kemasan,
			re.aktual_qty_kemasan,
			re.actual_weight_kg,
			wc.work_center AS wc_exists,
			wc.status AS wc_status,
			COALESCE(wc.machine_type, '') AS machine_type,
			mc.id AS mc_exists
		FROM raw_ax ra
		LEFT JOIN repacking_entries re ON re.raw_ax_id = ra.id
		LEFT JOIN LATERAL (
			SELECT candidate.work_center, candidate.status, candidate.machine_type
			FROM work_centers candidate
			WHERE repacking_work_center_key(candidate.work_center) = repacking_work_center_key(ra.work_center)
			ORDER BY (candidate.work_center = regexp_replace(repacking_work_center_key(ra.work_center), '^([A-Z]+)([0-9]+)$', '\1-\2')) DESC, candidate.id
			LIMIT 1
		) wc ON TRUE
		LEFT JOIN LATERAL repacking_resolve_standard(ra.item_number, ra.item_name, ra.work_center) mc ON TRUE
		LEFT JOIN employees e ON e.id = re.employee_id
		WHERE NOT EXISTS (SELECT 1 FROM repacking_removed_orders removed WHERE removed.raw_ax_id=ra.id)
		ORDER BY ra.schedule_date DESC NULLS LAST, ra.production DESC
	`)
	if err != nil {
		return nil, fmt.Errorf("list repacking orders: %w", err)
	}
	defer rows.Close()

	var result []RepackingOrderView
	for rows.Next() {
		var (
			item     RepackingOrderView
			wcExists *string
			wcStatus *string
			mcExists *int64
		)
		err := rows.Scan(
			&item.RawAXID,
			&item.EntryID,
			&item.Production,
			&item.ItemNumber,
			&item.Text,
			&item.Quantity,
			&item.Status,
			&item.RemainStatus,
			&item.Pool,
			&item.WorkCenter,
			&item.ProductionBatch,
			&item.ScheduleDate,
			&item.ModuleID,
			&item.ItemName,
			&item.EmployeeID,
			&item.EmployeeIDs,
			&item.EmployeeName,
			&item.CycleTimeSec,
			&item.ManPower,
			&item.ActualEmployeeCount,
			&item.WorkHoursPerPerson,
			&item.BeratPerKemasan,
			&item.AktualQtyKemasan,
			&item.ActualWeightKg,
			&wcExists,
			&wcStatus,
			&item.MachineType,
			&mcExists,
		)
		if err != nil {
			return nil, fmt.Errorf("scan repacking order: %w", err)
		}
		if !isRepackingOrder(item, true) || wcExists == nil || wcStatus == nil || *wcStatus != "active" {
			continue
		}

		item.WorkCenter = workCenterLabel(lookupWorkCenterKey(item.WorkCenter))

		// Strict no-fallback master checks
		missing := make([]string, 0, 3)
		if mcExists == nil && item.EntryID == nil {
			missing = append(missing, "MISSING_MASTER_CYCLETIME")
		}
		if item.EntryID != nil && strings.TrimSpace(item.EmployeeID) == "" {
			missing = append(missing, "MISSING_EMPLOYEE")
		}
		item.MissingMasters = missing

		if len(missing) == 0 && item.CycleTimeSec > 0 && item.ManPower > 0 && item.BeratPerKemasan > 0 && item.AktualQtyKemasan != nil {
			metrics := CalculateMetrics(MetricInput{
				Quantity:            item.Quantity,
				CycleTimeSec:        item.CycleTimeSec,
				ManPower:            item.ManPower,
				ActualEmployeeCount: item.ActualEmployeeCount,
				WorkHoursPerPerson:  item.WorkHoursPerPerson,
				BeratPerKemasan:     item.BeratPerKemasan,
				AktualQtyKemasan:    *item.AktualQtyKemasan,
				ActualWeightKg:      item.ActualWeightKg,
			})
			item.Metrics = &metrics
		}

		result = append(result, item)
	}
	return result, rows.Err()
}

func isRepackingOrder(o RepackingOrderView, includeOptional bool) bool {
	return o.MachineType == "packing" && isRepackingCenter(o.WorkCenter, includeOptional)
}

func workCenterKey(value string) string {
	return strings.ToUpper(strings.Join(strings.Fields(strings.ReplaceAll(value, "-", "")), ""))
}

var repackingCenterNumbers = []string{"80", "81", "82", "92", "29"}
var optionalRepackingCenterNumbers = []string{"73", "79"}

func isRepackingCenter(value string, includeOptional bool) bool {
	number := workCenterNumber(workCenterKey(value))
	return slices.Contains(repackingCenterNumbers, number) ||
		includeOptional && slices.Contains(optionalRepackingCenterNumbers, number)
}

func workCenterNumber(key string) string {
	return strings.TrimLeftFunc(key, func(r rune) bool { return r >= 'A' && r <= 'Z' })
}

func calculateDailyMetrics(orders []RepackingOrderView, byCenter, extended bool) map[string]*DailyMetrics {
	type day struct {
		metrics         DailyMetrics
		hoursByEmployee map[string]float64
		loadedRawOrders map[int64]bool
	}
	days := make(map[string]*day)
	for _, o := range orders {
		center := lookupWorkCenterKey(o.WorkCenter)
		if o.ScheduleDate == nil || !isRepackingOrder(o, extended) {
			continue
		}
		key := *o.ScheduleDate
		if byCenter {
			key += "/" + center
		}
		d := days[key]
		if d == nil {
			d = &day{hoursByEmployee: make(map[string]float64), loadedRawOrders: make(map[int64]bool)}
			days[key] = d
		}
		if len(o.MissingMasters) == 0 && (o.RawAXID == nil || !d.loadedRawOrders[*o.RawAXID]) {
			d.metrics.LoadingHours += standardLoadingHours(o.CycleTimeSec, o.ManPower, o.Quantity)
			if o.RawAXID != nil {
				d.loadedRawOrders[*o.RawAXID] = true
			}
		}
		if o.EntryID == nil {
			continue
		}
		hours := o.WorkHoursPerPerson
		if hours <= 0 {
			hours = DefaultWorkHoursPerPerson
		}
		for _, employee := range append([]string{o.EmployeeID}, o.EmployeeIDs...) {
			if employee != "" {
				d.hoursByEmployee[employee] = max(d.hoursByEmployee[employee], hours)
			}
		}
	}
	result := make(map[string]*DailyMetrics, len(days))
	for key, d := range days {
		for _, hours := range d.hoursByEmployee {
			d.metrics.WorkingHours += hours
		}
		if d.metrics.WorkingHours > 0 {
			d.metrics.WHEPercent = 100 * d.metrics.LoadingHours / d.metrics.WorkingHours
		}
		result[key] = &d.metrics
	}
	return result
}

func (r *PostgresRepository) GetDashboard(ctx context.Context, filter DashboardFilter) (*DashboardSummary, error) {
	orders, err := r.listOrders(ctx)
	if err != nil {
		return nil, err
	}
	activities, err := r.ListActivityLogs(ctx)
	if err != nil {
		return nil, err
	}
	return AggregateDashboard(orders, activities, filter), nil
}

func AggregateDashboard(orders []RepackingOrderView, activities []ActivityLog, filter DashboardFilter) *DashboardSummary {
	summary := &DashboardSummary{Daily: []DailyPackingMetrics{}, ByWorkCenter: []WorkCenterWHE{}}
	byCenter := make(map[string]*WorkCenterWHE)
	byDate := make(map[string]*DailyPackingMetrics)
	countedOrders := make(map[int64]bool)
	countedMissing := make(map[int64]bool)
	plannedOrders := make(map[int64]bool)
	actualOrders := make(map[int64]bool)
	inScope := make([]RepackingOrderView, 0, len(orders))

	for _, order := range orders {
		if !isRepackingOrder(order, filter.IncludeOptional) || !filter.includesDate(order.ScheduleDate) ||
			(filter.WorkCenter != "" && lookupWorkCenterKey(filter.WorkCenter) != lookupWorkCenterKey(order.WorkCenter)) {
			continue
		}
		inScope = append(inScope, order)
		center := lookupWorkCenterKey(order.WorkCenter)
		group := byCenter[center]
		if group == nil {
			group = &WorkCenterWHE{WorkCenter: workCenterLabel(center)}
			byCenter[center] = group
		}
		var day *DailyPackingMetrics
		if order.ScheduleDate != nil {
			date := *order.ScheduleDate
			day = byDate[date]
			if day == nil {
				day = &DailyPackingMetrics{Date: date}
				byDate[date] = day
			}
		}
		if countDashboardOrder(countedOrders, order.RawAXID) {
			summary.TotalOrders++
			group.OrderCount++
		}
		if len(order.MissingMasters) > 0 {
			if countDashboardOrder(countedMissing, order.RawAXID) {
				summary.UnresolvedMasterOrders++
			}
			continue
		}
		if order.BeratPerKemasan > 0 && countDashboardOrder(plannedOrders, order.RawAXID) {
			planning := order.BeratPerKemasan * order.Quantity
			summary.TotalPlanningKemasanKg += planning
			summary.PlanningOrders++
			group.PlanningKemasanKg += planning
			group.PlanningOrders++
			if day != nil {
				day.PlanningKemasanKg += planning
				day.PlanningOrders++
			}
		}
		if order.Metrics == nil {
			continue
		}
		if countDashboardOrder(actualOrders, order.RawAXID) {
			summary.ResolvedOrders++
			group.ActualOrders++
			summary.LossOrders++
			group.LossOrders++
			if day != nil {
				day.ActualOrders++
			}
		}
		summary.TotalAktualBeratKg += order.Metrics.AktualBeratKg
		summary.TotalLossPackingKg += order.Metrics.LossPacking
		summary.TotalOverPlanningKg += order.Metrics.OverPlanningKg
		summary.LossActualWeightKg += order.Metrics.AktualBeratKg
		summary.LossPlanningWeightKg += order.Metrics.PlanningKemasanKg
		group.LossPackingKg += order.Metrics.LossPacking
		if day != nil {
			day.LossPackingKg += order.Metrics.LossPacking
		}
		group.AktualBeratKg += order.Metrics.AktualBeratKg
		if day != nil {
			day.AktualBeratKg += order.Metrics.AktualBeratKg
		}
	}
	for _, activity := range activities {
		if !activity.countsForPacking(filter) {
			continue
		}
		if byDate[activity.Date] == nil {
			byDate[activity.Date] = &DailyPackingMetrics{Date: activity.Date}
		}
		center := lookupWorkCenterKey(activity.WorkCenter)
		if center != "" && byCenter[center] == nil {
			byCenter[center] = &WorkCenterWHE{WorkCenter: workCenterLabel(center)}
		}
	}
	var workedDayLoading float64
	daily := calculateDailyMetrics(inScope, false, filter.IncludeOptional)
	addActivityLoading(daily, activities, false, filter)
	for date, hours := range daily {
		byDate[date].DailyMetrics = *hours
		summary.TotalLoadingHours += hours.LoadingHours
		summary.TotalActivityLoadingHours += hours.ActivityLoadingHours
		summary.TotalWorkingHours += hours.WorkingHours
		if hours.WorkingHours > 0 {
			workedDayLoading += hours.LoadingHours
		}
	}
	for _, day := range byDate {
		summary.Daily = append(summary.Daily, *day)
	}
	sort.Slice(summary.Daily, func(i, j int) bool { return summary.Daily[i].Date < summary.Daily[j].Date })

	loadingByWorkedCenter := make(map[string]float64)
	centerDays := calculateDailyMetrics(inScope, true, filter.IncludeOptional)
	addActivityLoading(centerDays, activities, true, filter)
	for key, day := range centerDays {
		_, center, _ := strings.Cut(key, "/")
		group := byCenter[center]
		group.LoadingHours += day.LoadingHours
		group.ActivityLoadingHours += day.ActivityLoadingHours
		group.WorkingHours += day.WorkingHours
		if day.WorkingHours > 0 {
			loadingByWorkedCenter[center] += day.LoadingHours
		}
	}
	if summary.TotalWorkingHours > 0 {
		summary.AverageWHEPercent = 100 * workedDayLoading / summary.TotalWorkingHours
	}
	for center, group := range byCenter {
		if group.WorkingHours > 0 {
			group.WHEPercent = 100 * loadingByWorkedCenter[center] / group.WorkingHours
		}
		summary.ByWorkCenter = append(summary.ByWorkCenter, *group)
	}
	sort.Slice(summary.ByWorkCenter, func(i, j int) bool {
		return summary.ByWorkCenter[i].WorkCenter < summary.ByWorkCenter[j].WorkCenter
	})
	return summary
}

func addActivityLoading(days map[string]*DailyMetrics, activities []ActivityLog, byCenter bool, filter DashboardFilter) {
	for _, activity := range activities {
		if !activity.countsForPacking(filter) {
			continue
		}
		key := activity.Date
		if byCenter {
			if activity.WorkCenter == "" {
				continue
			}
			key += "/" + lookupWorkCenterKey(activity.WorkCenter)
		}
		day := days[key]
		if day == nil {
			day = &DailyMetrics{}
			days[key] = day
		}
		day.ActivityLoadingHours += activity.LoadingHours
		day.LoadingHours += activity.LoadingHours
		if day.WorkingHours > 0 {
			day.WHEPercent = 100 * day.LoadingHours / day.WorkingHours
		}
	}
}

func countDashboardOrder(seen map[int64]bool, id *int64) bool {
	if id == nil {
		return true
	}
	if seen[*id] {
		return false
	}
	seen[*id] = true
	return true
}

func (r *PostgresRepository) CreateOrder(ctx context.Context, userID uuid.UUID, in CreateOrderInput) (*RepackingEntry, error) {
	if in.RawAXID == nil || strings.TrimSpace(in.EmployeeID) == "" ||
		(in.AktualQtyKemasan != nil && *in.AktualQtyKemasan < 0) {
		return nil, fmt.Errorf("%w: order ERP dan employee wajib diisi, nilai aktual minimal 0", ErrInvalidInput)
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var empName string
	err = tx.QueryRow(ctx, `SELECT name FROM employees WHERE id = $1`, strings.TrimSpace(in.EmployeeID)).Scan(&empName)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("%w: employee %q not found; add employee in Master Employee first", ErrMissingMasterData, in.EmployeeID)
	}
	if err != nil {
		return nil, fmt.Errorf("lookup employee: %w", err)
	}

	var prod, itemNo, itemName, wc string
	var qty float64
	err = tx.QueryRow(ctx, `
			SELECT production, item_number, item_name, work_center, quantity
			FROM raw_ax WHERE id = $1 FOR UPDATE
		`, *in.RawAXID).Scan(&prod, &itemNo, &itemName, &wc, &qty)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("%w: raw_ax id %d not found", ErrNotFound, *in.RawAXID)
	}
	if err != nil {
		return nil, fmt.Errorf("lookup raw_ax: %w", err)
	}

	var removed bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM repacking_removed_orders WHERE raw_ax_id=$1)`, *in.RawAXID).Scan(&removed); err != nil {
		return nil, err
	}
	if removed {
		return nil, ErrNotFound
	}

	if wc == "" || itemNo == "" {
		return nil, fmt.Errorf("%w: itemNumber and workCenter are required", ErrInvalidInput)
	}

	if !isRepackingCenter(wc, true) {
		return nil, fmt.Errorf("%w: work center %q is outside the Repacking filter", ErrInvalidInput, wc)
	}
	var wcStatus, machineType string
	err = tx.QueryRow(ctx, `SELECT status, machine_type FROM work_centers
		WHERE repacking_work_center_key(work_center) = repacking_work_center_key($1)
		ORDER BY (work_center = $2) DESC, id LIMIT 1`, wc, workCenterLabel(lookupWorkCenterKey(wc))).Scan(&wcStatus, &machineType)
	if errors.Is(err, pgx.ErrNoRows) || strings.EqualFold(wcStatus, "non") {
		return nil, fmt.Errorf("%w: active work center %q not found; add/activate it in Master Work Center first", ErrMissingMasterData, wc)
	}
	if err != nil {
		return nil, fmt.Errorf("lookup work_center: %w", err)
	}
	if machineType != "packing" {
		return nil, fmt.Errorf("%w: work center %q must be a packing machine", ErrInvalidInput, wc)
	}

	var masterCT, masterBerat, masterMP float64
	err = tx.QueryRow(ctx, `
		SELECT cycle_time_sec, berat_per_kemasan, mp
		FROM repacking_resolve_standard($1, $2, $3)
	`, itemNo, itemName, wc).Scan(&masterCT, &masterBerat, &masterMP)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("%w: master_cycletime for (%s, %s) not found; add it in Master Cycle Time first", ErrMissingMasterData, itemNo, wc)
	}
	if err != nil {
		return nil, fmt.Errorf("lookup master_cycletime: %w", err)
	}

	workHours := DefaultWorkHoursPerPerson
	if in.WorkHoursPerPerson != nil {
		if *in.WorkHoursPerPerson <= 0 {
			return nil, fmt.Errorf("%w: workHoursPerPerson must be > 0", ErrInvalidInput)
		}
		workHours = *in.WorkHoursPerPerson
	}
	empIDs, err := validateEmployees(ctx, tx, in.EmployeeID, in.EmployeeIDs)
	if err != nil {
		return nil, err
	}
	if err := validateActualBalance(qty, masterBerat, in.AktualQtyKemasan, in.ActualWeightKg, in.ConfirmWeightVariance); err != nil {
		return nil, err
	}

	actualEmpCount := float64(len(empIDs))

	var entry RepackingEntry
	err = tx.QueryRow(ctx, `
		INSERT INTO repacking_entries (
			raw_ax_id, production, item_number, item_name, work_center, quantity,
			employee_id, employee_ids, employee_name, cycle_time_sec, man_power,
			actual_employee_count, work_hours_per_person, berat_per_kemasan,
			aktual_qty_kemasan, actual_weight_kg, updated_by
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17)
		RETURNING id::text, raw_ax_id, production, item_number, item_name, work_center, quantity,
			employee_id, employee_ids, employee_name, cycle_time_sec, man_power,
			actual_employee_count, work_hours_per_person, berat_per_kemasan,
			aktual_qty_kemasan, actual_weight_kg, updated_at
	`, in.RawAXID, prod, itemNo, itemName, wc, qty,
		strings.TrimSpace(in.EmployeeID), empIDs, empName, masterCT, masterMP,
		actualEmpCount, workHours, masterBerat, in.AktualQtyKemasan, in.ActualWeightKg, userID).Scan(
		&entry.ID, &entry.RawAXID, &entry.Production, &entry.ItemNumber, &entry.ItemName,
		&entry.WorkCenter, &entry.Quantity, &entry.EmployeeID, &entry.EmployeeIDs, &entry.EmployeeName,
		&entry.CycleTimeSec, &entry.ManPower, &entry.ActualEmployeeCount, &entry.WorkHoursPerPerson,
		&entry.BeratPerKemasan, &entry.AktualQtyKemasan, &entry.ActualWeightKg, &entry.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("insert repacking_entry: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &entry, nil
}

func validateActualBalance(planned, perPack float64, qty, measured *float64, confirmed bool) error {
	if measured != nil && (*measured < 0 || qty == nil || (*qty == 0 && *measured > 0)) {
		return fmt.Errorf("%w: isi kuantitas aktual yang sesuai dengan berat aktual", ErrInvalidInput)
	}
	if qty != nil && !confirmed && (packingQuantityVariance(planned, *qty) < 0 ||
		needsWeightConfirmation(planned*perPack, actualPackingWeight(*qty, perPack, measured))) {
		return fmt.Errorf("%w: konfirmasi selisih aktual terhadap planning diperlukan", ErrInvalidInput)
	}
	return nil
}

func validateEmployees(ctx context.Context, db interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, primary string, selected []string) ([]string, error) {
	ids := []string{strings.TrimSpace(primary)}
	seen := map[string]bool{ids[0]: true}
	for _, id := range selected {
		id = strings.TrimSpace(id)
		if id != "" && !seen[id] {
			ids = append(ids, id)
			seen[id] = true
		}
	}
	var active int
	err := db.QueryRow(ctx, `SELECT count(*) FROM employees WHERE id = ANY($1::text[]) AND status = 'active'`, ids).Scan(&active)
	if err != nil {
		return nil, fmt.Errorf("validate employees: %w", err)
	}
	if active != len(ids) {
		return nil, fmt.Errorf("%w: select active employees", ErrMissingMasterData)
	}
	return ids, nil
}

func (r *PostgresRepository) UpdateOrder(ctx context.Context, userID uuid.UUID, id string, in UpdateOrderInput) (*RepackingEntry, error) {
	var current RepackingEntry
	err := r.pool.QueryRow(ctx, `
		SELECT id::text, raw_ax_id, production, item_number, item_name, work_center,
			COALESCE((SELECT ra.quantity FROM raw_ax ra WHERE ra.id=repacking_entries.raw_ax_id), quantity),
			employee_id, employee_ids, employee_name, cycle_time_sec, man_power,
			actual_employee_count, work_hours_per_person, berat_per_kemasan,
			aktual_qty_kemasan, actual_weight_kg, updated_at
		FROM repacking_entries WHERE id = $1::uuid
	`, id).Scan(
		&current.ID, &current.RawAXID, &current.Production, &current.ItemNumber, &current.ItemName,
		&current.WorkCenter, &current.Quantity, &current.EmployeeID, &current.EmployeeIDs, &current.EmployeeName,
		&current.CycleTimeSec, &current.ManPower, &current.ActualEmployeeCount, &current.WorkHoursPerPerson,
		&current.BeratPerKemasan, &current.AktualQtyKemasan, &current.ActualWeightKg, &current.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get repacking_entry: %w", err)
	}

	if in.EmployeeID != nil {
		empID := strings.TrimSpace(*in.EmployeeID)
		if empID == "" {
			return nil, fmt.Errorf("%w: employeeId cannot be empty", ErrInvalidInput)
		}
		var empName string
		if err := r.pool.QueryRow(ctx, `SELECT name FROM employees WHERE id = $1`, empID).Scan(&empName); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, fmt.Errorf("%w: employee %q not found", ErrMissingMasterData, empID)
			}
			return nil, fmt.Errorf("lookup employee: %w", err)
		}
		current.EmployeeID = empID
		current.EmployeeName = empName
	}
	if current.RawAXID == nil && in.CycleTimeSec != nil {
		if *in.CycleTimeSec <= 0 {
			return nil, fmt.Errorf("%w: cycleTimeSec must be > 0", ErrInvalidInput)
		}
		current.CycleTimeSec = *in.CycleTimeSec
	}
	if current.RawAXID == nil && in.ManPower != nil {
		if *in.ManPower <= 0 {
			return nil, fmt.Errorf("%w: manPower must be > 0", ErrInvalidInput)
		}
		current.ManPower = *in.ManPower
	}
	if in.WorkHoursPerPerson != nil {
		if *in.WorkHoursPerPerson <= 0 {
			return nil, fmt.Errorf("%w: workHoursPerPerson must be > 0", ErrInvalidInput)
		}
		current.WorkHoursPerPerson = *in.WorkHoursPerPerson
	}
	if current.RawAXID == nil && in.BeratPerKemasan != nil {
		if *in.BeratPerKemasan <= 0 {
			return nil, fmt.Errorf("%w: beratPerKemasan must be > 0", ErrInvalidInput)
		}
		current.BeratPerKemasan = *in.BeratPerKemasan
	}
	if in.ClearAktualQtyKemasan {
		current.AktualQtyKemasan = nil
	} else if in.AktualQtyKemasan != nil {
		if *in.AktualQtyKemasan < 0 {
			return nil, fmt.Errorf("%w: aktualQtyKemasan must be >= 0", ErrInvalidInput)
		}
		current.AktualQtyKemasan = in.AktualQtyKemasan
	}

	if in.EmployeeID != nil || len(in.EmployeeIDs) > 0 {
		selected := in.EmployeeIDs
		if selected == nil {
			selected = current.EmployeeIDs
		}
		ids, err := validateEmployees(ctx, r.pool, current.EmployeeID, selected)
		if err != nil {
			return nil, err
		}
		current.EmployeeIDs = ids
		current.ActualEmployeeCount = float64(len(ids))
	}
	if in.ClearActualWeightKg || in.ClearAktualQtyKemasan {
		current.ActualWeightKg = nil
	} else if in.ActualWeightKg != nil {
		current.ActualWeightKg = in.ActualWeightKg
	}
	if in.AktualQtyKemasan != nil || in.ActualWeightKg != nil || in.ClearActualWeightKg {
		if err := validateActualBalance(current.Quantity, current.BeratPerKemasan, current.AktualQtyKemasan, current.ActualWeightKg, in.ConfirmWeightVariance); err != nil {
			return nil, err
		}
	}

	err = r.pool.QueryRow(ctx, `
		UPDATE repacking_entries
		SET employee_id = $2,
			employee_ids = $3,
			employee_name = $4,
			cycle_time_sec = $5,
			man_power = $6,
			actual_employee_count = $7,
			work_hours_per_person = $8,
			berat_per_kemasan = $9,
			aktual_qty_kemasan = $10,
			actual_weight_kg = $11,
			updated_by = $12,
			updated_at = NOW()
		WHERE id = $1::uuid
		RETURNING updated_at
	`, id, current.EmployeeID, current.EmployeeIDs, current.EmployeeName, current.CycleTimeSec,
		current.ManPower, current.ActualEmployeeCount, current.WorkHoursPerPerson, current.BeratPerKemasan,
		current.AktualQtyKemasan, current.ActualWeightKg, userID).Scan(&current.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("update repacking_entry: %w", err)
	}
	return &current, nil
}

func (r *PostgresRepository) ListEmployees(ctx context.Context) ([]Employee, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, name, position, status, updated_at FROM employees ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("list employees: %w", err)
	}
	defer rows.Close()
	var list []Employee
	for rows.Next() {
		var e Employee
		if err := rows.Scan(&e.ID, &e.Name, &e.Position, &e.Status, &e.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, e)
	}
	return list, rows.Err()
}

func (r *PostgresRepository) UpsertEmployee(ctx context.Context, emp Employee) (*Employee, error) {
	emp.ID = strings.TrimSpace(emp.ID)
	emp.Name = strings.TrimSpace(emp.Name)
	emp.Position = strings.TrimSpace(emp.Position)
	emp.Status = normalizeStatus(emp.Status)
	if emp.ID == "" || emp.Name == "" {
		return nil, fmt.Errorf("%w: id and name are required", ErrInvalidInput)
	}
	err := r.pool.QueryRow(ctx, `
		INSERT INTO employees (id, name, position, status, updated_at)
		VALUES ($1, $2, $3, $4, NOW())
		ON CONFLICT (id) DO UPDATE SET
			name = EXCLUDED.name,
			position = EXCLUDED.position,
			status = EXCLUDED.status,
			updated_at = NOW()
		RETURNING updated_at
	`, emp.ID, emp.Name, emp.Position, emp.Status).Scan(&emp.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("upsert employee: %w", err)
	}
	return &emp, nil
}

func (r *PostgresRepository) ListWorkCenters(ctx context.Context) ([]WorkCenter, error) {
	return listWorkCenters(ctx, r.pool)
}

func listWorkCenters(ctx context.Context, db interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}) ([]WorkCenter, error) {
	rows, err := db.Query(ctx, `SELECT id, work_center, machine_type,
		COALESCE(pairing_work_center, ''),
		status, updated_at FROM work_centers ORDER BY work_center`)
	if err != nil {
		return nil, fmt.Errorf("list work_centers: %w", err)
	}
	defer rows.Close()
	var list []WorkCenter
	for rows.Next() {
		var wc WorkCenter
		if err := rows.Scan(&wc.ID, &wc.WorkCenter, &wc.MachineType, &wc.PairingWorkCenter, &wc.Status, &wc.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, wc)
	}
	return list, rows.Err()
}

func (r *PostgresRepository) UpsertWorkCenter(ctx context.Context, wc WorkCenter) (*WorkCenter, error) {
	wc.WorkCenter = strings.TrimSpace(wc.WorkCenter)
	wc.MachineType = normalizeMachineType(wc.MachineType)
	wc.PairingWorkCenter = ""
	wc.Status = normalizeStatus(wc.Status)
	if wc.WorkCenter == "" || wc.MachineType != "packing" {
		return nil, fmt.Errorf("%w: Repacking requires a work center of type packing", ErrInvalidInput)
	}
	err := r.pool.QueryRow(ctx, `
		INSERT INTO work_centers (work_center, machine_type, pairing_work_center, status, updated_at)
		VALUES ($1, $2, NULL, $3, NOW())
		ON CONFLICT (work_center) DO UPDATE SET
			machine_type = EXCLUDED.machine_type,
			pairing_work_center = EXCLUDED.pairing_work_center,
			status = EXCLUDED.status,
			updated_at = NOW()
		RETURNING id, updated_at
	`, wc.WorkCenter, wc.MachineType, wc.Status).Scan(&wc.ID, &wc.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("upsert work_center: %w", err)
	}
	return &wc, nil
}

func (r *PostgresRepository) ListCycleTimes(ctx context.Context) ([]MasterCycleTime, error) {
	rows, err := r.pool.Query(ctx, `SELECT ct.id, ct.item_number, ct.work_center, ct.cycle_time_sec, ct.mp, ct.berat_per_kemasan, ct.updated_at,
		       COALESCE(erp.item_name, '')
		FROM master_cycletime ct
		LEFT JOIN LATERAL (
			SELECT ra.item_name FROM raw_ax ra
			WHERE ra.item_number=ct.item_number AND btrim(ra.item_name)<>''
			ORDER BY ra.schedule_date DESC NULLS LAST, ra.id DESC LIMIT 1
		) erp ON TRUE
		ORDER BY ct.item_number, ct.work_center`)
	if err != nil {
		return nil, fmt.Errorf("list master_cycletime: %w", err)
	}
	defer rows.Close()
	var list []MasterCycleTime
	for rows.Next() {
		var ct MasterCycleTime
		if err := rows.Scan(&ct.ID, &ct.ItemNumber, &ct.WorkCenter, &ct.CycleTimeSec, &ct.MP, &ct.BeratPerKemasan, &ct.UpdatedAt, &ct.ItemName); err != nil {
			return nil, err
		}
		list = append(list, ct)
	}
	return list, rows.Err()
}

func (r *PostgresRepository) ListCycleNameAliases(ctx context.Context) ([]CycleNameAlias, error) {
	rows, err := r.pool.Query(ctx, `SELECT item_number, work_center, legacy_name FROM repacking_cycle_name_aliases`)
	if err != nil {
		return nil, fmt.Errorf("list cycle time aliases: %w", err)
	}
	defer rows.Close()
	var aliases []CycleNameAlias
	for rows.Next() {
		var alias CycleNameAlias
		if err := rows.Scan(&alias.ItemNumber, &alias.WorkCenter, &alias.LegacyName); err != nil {
			return nil, err
		}
		aliases = append(aliases, alias)
	}
	return aliases, rows.Err()
}

func (r *PostgresRepository) SaveCycleNameAlias(ctx context.Context, alias CycleNameAlias) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO repacking_cycle_name_aliases (item_number, work_center, legacy_name)
		VALUES ($1, $2, $3)
		ON CONFLICT (item_number, repacking_work_center_key(work_center))
		DO UPDATE SET legacy_name = EXCLUDED.legacy_name
	`, alias.ItemNumber, alias.WorkCenter, alias.LegacyName)
	if err != nil {
		return fmt.Errorf("save cycle time alias: %w", err)
	}
	return nil
}

func (r *PostgresRepository) UpsertCycleTime(ctx context.Context, ct MasterCycleTime) (*MasterCycleTime, error) {
	return r.saveCycleTime(ctx, ct, true)
}

func (r *PostgresRepository) CreateCycleTime(ctx context.Context, ct MasterCycleTime) (*MasterCycleTime, error) {
	return r.saveCycleTime(ctx, ct, false)
}

func (r *PostgresRepository) saveCycleTime(ctx context.Context, ct MasterCycleTime, updateExisting bool) (*MasterCycleTime, error) {
	ct.ItemNumber = strings.TrimSpace(ct.ItemNumber)
	ct.WorkCenter = strings.TrimSpace(ct.WorkCenter)
	if ct.ItemNumber == "" || ct.WorkCenter == "" || ct.CycleTimeSec <= 0 || ct.MP <= 0 || ct.BeratPerKemasan <= 0 {
		return nil, fmt.Errorf("%w: itemNumber, workCenter, cycleTimeSec (> 0), mp (> 0), and beratPerKemasan (> 0) are required", ErrInvalidInput)
	}
	centers, err := r.ListWorkCenters(ctx)
	if err != nil {
		return nil, err
	}
	valid, _ := validateWorkbookCycles([]MasterCycleTime{ct}, indexWorkCenters(centers))
	if len(valid) == 0 {
		return nil, fmt.Errorf("%w: work center harus terdaftar sebagai Packing aktif dalam cakupan Repacking", ErrMissingMasterData)
	}
	ct = valid[0]
	err = r.pool.QueryRow(ctx, `
		INSERT INTO master_cycletime (item_number, work_center, cycle_time_sec, mp, berat_per_kemasan, updated_at)
		VALUES ($1, $2, $3, $4, $5, NOW())
		ON CONFLICT (item_number, work_center) DO UPDATE SET
			cycle_time_sec = EXCLUDED.cycle_time_sec,
			mp = EXCLUDED.mp,
			berat_per_kemasan = EXCLUDED.berat_per_kemasan,
			updated_at = NOW()
		WHERE $6
		RETURNING id, updated_at
	`, ct.ItemNumber, ct.WorkCenter, ct.CycleTimeSec, ct.MP, ct.BeratPerKemasan, updateExisting).Scan(&ct.ID, &ct.UpdatedAt)
	if !updateExisting && errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrCycleTimeExists
	}
	if err != nil {
		return nil, fmt.Errorf("upsert master_cycletime: %w", err)
	}
	return &ct, nil
}
