package repacking

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	ImportWorkbook(ctx context.Context, parsed *ParsedWorkbook) (*ImportSummary, error)
	ListOrders(ctx context.Context) ([]RepackingOrderView, error)
	GetDashboard(ctx context.Context) (*DashboardSummary, error)
	CreateOrder(ctx context.Context, userID uuid.UUID, in CreateOrderInput) (*RepackingEntry, error)
	UpdateOrder(ctx context.Context, userID uuid.UUID, id string, in UpdateOrderInput) (*RepackingEntry, error)

	ListEmployees(ctx context.Context) ([]Employee, error)
	UpsertEmployee(ctx context.Context, emp Employee) (*Employee, error)

	ListWorkCenters(ctx context.Context) ([]WorkCenter, error)
	UpsertWorkCenter(ctx context.Context, wc WorkCenter) (*WorkCenter, error)

	ListCycleTimes(ctx context.Context) ([]MasterCycleTime, error)
	UpsertCycleTime(ctx context.Context, ct MasterCycleTime) (*MasterCycleTime, error)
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

	for _, wc := range parsed.WorkCenters {
		_, err := tx.Exec(ctx, `
			INSERT INTO work_centers (work_center, machine_type, pairing_work_center, status, updated_at)
			VALUES ($1, $2, $3, $4, NOW())
			ON CONFLICT (work_center) DO UPDATE SET
				machine_type = EXCLUDED.machine_type,
				pairing_work_center = EXCLUDED.pairing_work_center,
				status = EXCLUDED.status,
				updated_at = NOW()
		`, wc.WorkCenter, wc.MachineType, wc.PairingWorkCenter, wc.Status)
		if err != nil {
			return nil, fmt.Errorf("upsert work_center %s: %w", wc.WorkCenter, err)
		}
		summary.WorkCentersCount++
	}

	for _, ct := range parsed.CycleTimes {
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
	rows, err := r.pool.Query(ctx, `
		SELECT
			ra.id AS raw_ax_id,
			re.id::text AS entry_id,
			COALESCE(ra.production, re.production) AS production,
			COALESCE(ra.item_number, re.item_number) AS item_number,
			COALESCE(ra.text, '') AS text,
			COALESCE(ra.quantity, re.quantity) AS quantity,
			COALESCE(ra.status, '') AS status,
			COALESCE(ra.remain_status, '') AS remain_status,
			COALESCE(ra.pool, '') AS pool,
			COALESCE(ra.work_center, re.work_center) AS work_center,
			COALESCE(ra.production_batch, '') AS production_batch,
			TO_CHAR(ra.schedule_date, 'YYYY-MM-DD') AS schedule_date,
			COALESCE(ra.module_id, '') AS module_id,
			COALESCE(ra.item_name, re.item_name) AS item_name,
			COALESCE(re.employee_id, '') AS employee_id,
			COALESCE(re.employee_ids, '{}') AS employee_ids,
			COALESCE(e.name, re.employee_name, '') AS employee_name,
			COALESCE(re.cycle_time_sec, mc.cycle_time_sec, 0) AS cycle_time_sec,
			COALESCE(re.man_power, mc.mp, 0) AS man_power,
			COALESCE(re.actual_employee_count, re.man_power, mc.mp, 0) AS actual_employee_count,
			COALESCE(re.work_hours_per_person, 8) AS work_hours_per_person,
			COALESCE(re.berat_per_kemasan, mc.berat_per_kemasan, 0) AS berat_per_kemasan,
			re.aktual_qty_kemasan,
			COALESCE(re.loss_kemasan, 0) AS loss_kemasan,
			wc.work_center AS wc_exists,
			wc.status AS wc_status,
			mc.id AS mc_exists
		FROM raw_ax ra
		FULL OUTER JOIN repacking_entries re ON re.raw_ax_id = ra.id
		LEFT JOIN work_centers wc ON wc.work_center = COALESCE(ra.work_center, re.work_center)
		LEFT JOIN master_cycletime mc
			ON (
				mc.item_number = COALESCE(ra.item_number, re.item_number)
				OR regexp_replace(TRIM(mc.item_number), '^([A-Za-z]{1,4})\s+(\d+)', '\1-\2') = regexp_replace(TRIM(COALESCE(ra.item_name, re.item_name)), '^([A-Za-z]{1,4})\s+(\d+)', '\1-\2')
			)
			AND mc.work_center = COALESCE(ra.work_center, re.work_center)
		LEFT JOIN employees e ON e.id = re.employee_id
		ORDER BY ra.schedule_date DESC NULLS LAST, COALESCE(ra.production, re.production) DESC
	`)
	if err != nil {
		return nil, fmt.Errorf("list repacking orders: %w", err)
	}
	defer rows.Close()

	var result []RepackingOrderView
	for rows.Next() {
		var (
			item      RepackingOrderView
			wcExists  *string
			wcStatus  *string
			mcExists  *int64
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
			&item.LossKemasan,
			&wcExists,
			&wcStatus,
			&mcExists,
		)
		if err != nil {
			return nil, fmt.Errorf("scan repacking order: %w", err)
		}

		// Strict no-fallback master checks
		var missing []string
		if wcExists == nil || (wcStatus != nil && strings.EqualFold(*wcStatus, "non")) {
			missing = append(missing, "MISSING_WORK_CENTER")
		}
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
				LossKemasan:         item.LossKemasan,
			})
			item.Metrics = &metrics
		}

		result = append(result, item)
	}
	return result, rows.Err()
}

func (r *PostgresRepository) GetDashboard(ctx context.Context) (*DashboardSummary, error) {
	orders, err := r.ListOrders(ctx)
	if err != nil {
		return nil, err
	}
	return AggregateDashboard(orders), nil
}

func AggregateDashboard(orders []RepackingOrderView) *DashboardSummary {
	summary := &DashboardSummary{
		TotalOrders: len(orders),
	}
	byWC := make(map[string]*WorkCenterWHE)
	var wcOrder []string

	for _, o := range orders {
		if len(o.MissingMasters) > 0 {
			summary.UnresolvedMasterOrders++
			continue
		}
		if o.Metrics == nil {
			continue
		}
		summary.ResolvedOrders++
		summary.TotalLoadingHours += o.Metrics.LoadingHours
		summary.TotalWorkingHours += o.Metrics.WorkingHours
		summary.TotalPlanningKemasanKg += o.Metrics.PlanningKemasanKg
		summary.TotalAktualBeratKg += o.Metrics.AktualBeratKg

		wcName := o.WorkCenter
		if wcName == "" {
			wcName = "UNASSIGNED"
		}
		grp, ok := byWC[wcName]
		if !ok {
			grp = &WorkCenterWHE{WorkCenter: wcName}
			byWC[wcName] = grp
			wcOrder = append(wcOrder, wcName)
		}
		grp.OrderCount++
		grp.LoadingHours += o.Metrics.LoadingHours
		grp.WorkingHours += o.Metrics.WorkingHours
		grp.PlanningKemasanKg += o.Metrics.PlanningKemasanKg
		grp.AktualBeratKg += o.Metrics.AktualBeratKg
	}

	if summary.TotalWorkingHours > 0 {
		summary.AverageWHEPercent = (summary.TotalLoadingHours / summary.TotalWorkingHours) * 100.0
	}
	for _, name := range wcOrder {
		grp := byWC[name]
		if grp.WorkingHours > 0 {
			grp.WHEPercent = (grp.LoadingHours / grp.WorkingHours) * 100.0
		}
		summary.ByWorkCenter = append(summary.ByWorkCenter, *grp)
	}
	return summary
}

func (r *PostgresRepository) CreateOrder(ctx context.Context, userID uuid.UUID, in CreateOrderInput) (*RepackingEntry, error) {
	if strings.TrimSpace(in.EmployeeID) == "" || in.ManPower <= 0 || in.AktualQtyKemasan == nil || *in.AktualQtyKemasan < 0 {
		return nil, fmt.Errorf("%w: employeeId, manPower (> 0), and aktualQtyKemasan (>= 0) are required", ErrInvalidInput)
	}

	var empName string
	err := r.pool.QueryRow(ctx, `SELECT name FROM employees WHERE id = $1`, strings.TrimSpace(in.EmployeeID)).Scan(&empName)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("%w: employee %q not found; add employee in Master Employee first", ErrMissingMasterData, in.EmployeeID)
	}
	if err != nil {
		return nil, fmt.Errorf("lookup employee: %w", err)
	}

	prod := strings.TrimSpace(in.Production)
	itemNo := strings.TrimSpace(in.ItemNumber)
	itemName := strings.TrimSpace(in.ItemName)
	wc := strings.TrimSpace(in.WorkCenter)
	qty := in.Quantity

	if in.RawAXID != nil {
		err := r.pool.QueryRow(ctx, `
			SELECT production, item_number, item_name, work_center, quantity
			FROM raw_ax WHERE id = $1
		`, *in.RawAXID).Scan(&prod, &itemNo, &itemName, &wc, &qty)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("%w: raw_ax id %d not found", ErrNotFound, *in.RawAXID)
		}
		if err != nil {
			return nil, fmt.Errorf("lookup raw_ax: %w", err)
		}
	}

	if wc == "" || itemNo == "" {
		return nil, fmt.Errorf("%w: itemNumber and workCenter are required", ErrInvalidInput)
	}

	var wcStatus string
	err = r.pool.QueryRow(ctx, `SELECT status FROM work_centers WHERE work_center = $1`, wc).Scan(&wcStatus)
	if errors.Is(err, pgx.ErrNoRows) || strings.EqualFold(wcStatus, "non") {
		return nil, fmt.Errorf("%w: active work center %q not found; add/activate it in Master Work Center first", ErrMissingMasterData, wc)
	}
	if err != nil {
		return nil, fmt.Errorf("lookup work_center: %w", err)
	}

	// Strict master_cycletime lookup (no fallback)
	var masterCT, masterBerat float64
	err = r.pool.QueryRow(ctx, `
		SELECT cycle_time_sec, berat_per_kemasan
		FROM master_cycletime
		WHERE (item_number = $1 OR regexp_replace(TRIM(item_number), '^([A-Za-z]{1,4})\s+(\d+)', '\1-\2') = $2) AND work_center = $3
	`, itemNo, NormalizeItemName(itemName), wc).Scan(&masterCT, &masterBerat)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("%w: master_cycletime for (%s, %s) not found; add it in Master Cycle Time first", ErrMissingMasterData, itemNo, wc)
	}
	if err != nil {
		return nil, fmt.Errorf("lookup master_cycletime: %w", err)
	}

	ct := masterCT
	if in.CycleTimeSec != nil && *in.CycleTimeSec > 0 {
		ct = *in.CycleTimeSec
	}
	berat := masterBerat
	if in.BeratPerKemasan != nil && *in.BeratPerKemasan > 0 {
		berat = *in.BeratPerKemasan
	}
	workHours := DefaultWorkHoursPerPerson
	if in.WorkHoursPerPerson != nil && *in.WorkHoursPerPerson > 0 {
		workHours = *in.WorkHoursPerPerson
	}
	actualEmpCount := in.ManPower
	if in.ActualEmployeeCount != nil && *in.ActualEmployeeCount > 0 {
		actualEmpCount = *in.ActualEmployeeCount
	} else if len(in.EmployeeIDs) > 0 {
		actualEmpCount = float64(len(in.EmployeeIDs))
	}
	lossKemasan := 0.0
	if in.LossKemasan != nil && *in.LossKemasan >= 0 {
		lossKemasan = *in.LossKemasan
	}
	empIDs := in.EmployeeIDs
	if len(empIDs) == 0 {
		empIDs = []string{strings.TrimSpace(in.EmployeeID)}
	}

	var entry RepackingEntry
	err = r.pool.QueryRow(ctx, `
		INSERT INTO repacking_entries (
			raw_ax_id, production, item_number, item_name, work_center, quantity,
			employee_id, employee_ids, employee_name, cycle_time_sec, man_power,
			actual_employee_count, work_hours_per_person, berat_per_kemasan,
			aktual_qty_kemasan, loss_kemasan, updated_by
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17)
		RETURNING id::text, raw_ax_id, production, item_number, item_name, work_center, quantity,
			employee_id, employee_ids, employee_name, cycle_time_sec, man_power,
			actual_employee_count, work_hours_per_person, berat_per_kemasan,
			aktual_qty_kemasan, loss_kemasan, updated_at
	`, in.RawAXID, prod, itemNo, itemName, wc, qty,
		strings.TrimSpace(in.EmployeeID), empIDs, empName, ct, in.ManPower,
		actualEmpCount, workHours, berat, *in.AktualQtyKemasan, lossKemasan, userID).Scan(
		&entry.ID, &entry.RawAXID, &entry.Production, &entry.ItemNumber, &entry.ItemName,
		&entry.WorkCenter, &entry.Quantity, &entry.EmployeeID, &entry.EmployeeIDs, &entry.EmployeeName,
		&entry.CycleTimeSec, &entry.ManPower, &entry.ActualEmployeeCount, &entry.WorkHoursPerPerson,
		&entry.BeratPerKemasan, &entry.AktualQtyKemasan, &entry.LossKemasan, &entry.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("insert repacking_entry: %w", err)
	}
	return &entry, nil
}

func (r *PostgresRepository) UpdateOrder(ctx context.Context, userID uuid.UUID, id string, in UpdateOrderInput) (*RepackingEntry, error) {
	var current RepackingEntry
	err := r.pool.QueryRow(ctx, `
		SELECT id::text, raw_ax_id, production, item_number, item_name, work_center, quantity,
			employee_id, employee_ids, employee_name, cycle_time_sec, man_power,
			actual_employee_count, work_hours_per_person, berat_per_kemasan,
			aktual_qty_kemasan, loss_kemasan, updated_at
		FROM repacking_entries WHERE id = $1::uuid
	`, id).Scan(
		&current.ID, &current.RawAXID, &current.Production, &current.ItemNumber, &current.ItemName,
		&current.WorkCenter, &current.Quantity, &current.EmployeeID, &current.EmployeeIDs, &current.EmployeeName,
		&current.CycleTimeSec, &current.ManPower, &current.ActualEmployeeCount, &current.WorkHoursPerPerson,
		&current.BeratPerKemasan, &current.AktualQtyKemasan, &current.LossKemasan, &current.UpdatedAt,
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
	if in.CycleTimeSec != nil {
		if *in.CycleTimeSec <= 0 {
			return nil, fmt.Errorf("%w: cycleTimeSec must be > 0", ErrInvalidInput)
		}
		current.CycleTimeSec = *in.CycleTimeSec
	}
	if in.ManPower != nil {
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
	if in.BeratPerKemasan != nil {
		if *in.BeratPerKemasan <= 0 {
			return nil, fmt.Errorf("%w: beratPerKemasan must be > 0", ErrInvalidInput)
		}
		current.BeratPerKemasan = *in.BeratPerKemasan
	}
	if in.AktualQtyKemasan != nil {
		if *in.AktualQtyKemasan < 0 {
			return nil, fmt.Errorf("%w: aktualQtyKemasan must be >= 0", ErrInvalidInput)
		}
		current.AktualQtyKemasan = *in.AktualQtyKemasan
	}

	if len(in.EmployeeIDs) > 0 {
		current.EmployeeIDs = in.EmployeeIDs
	}
	if in.ActualEmployeeCount != nil {
		if *in.ActualEmployeeCount <= 0 {
			return nil, fmt.Errorf("%w: actualEmployeeCount must be > 0", ErrInvalidInput)
		}
		current.ActualEmployeeCount = *in.ActualEmployeeCount
	}
	if in.LossKemasan != nil {
		if *in.LossKemasan < 0 {
			return nil, fmt.Errorf("%w: lossKemasan must be >= 0", ErrInvalidInput)
		}
		current.LossKemasan = *in.LossKemasan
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
			loss_kemasan = $11,
			updated_by = $12,
			updated_at = NOW()
		WHERE id = $1::uuid
		RETURNING updated_at
	`, id, current.EmployeeID, current.EmployeeIDs, current.EmployeeName, current.CycleTimeSec,
		current.ManPower, current.ActualEmployeeCount, current.WorkHoursPerPerson, current.BeratPerKemasan,
		current.AktualQtyKemasan, current.LossKemasan, userID).Scan(&current.UpdatedAt)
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
	rows, err := r.pool.Query(ctx, `SELECT id, work_center, machine_type, pairing_work_center, status, updated_at FROM work_centers ORDER BY work_center`)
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
	wc.PairingWorkCenter = strings.TrimSpace(wc.PairingWorkCenter)
	wc.Status = normalizeStatus(wc.Status)
	if wc.WorkCenter == "" || wc.MachineType == "" {
		return nil, fmt.Errorf("%w: workCenter and machineType (proses|packing) are required", ErrInvalidInput)
	}
	err := r.pool.QueryRow(ctx, `
		INSERT INTO work_centers (work_center, machine_type, pairing_work_center, status, updated_at)
		VALUES ($1, $2, $3, $4, NOW())
		ON CONFLICT (work_center) DO UPDATE SET
			machine_type = EXCLUDED.machine_type,
			pairing_work_center = EXCLUDED.pairing_work_center,
			status = EXCLUDED.status,
			updated_at = NOW()
		RETURNING id, updated_at
	`, wc.WorkCenter, wc.MachineType, wc.PairingWorkCenter, wc.Status).Scan(&wc.ID, &wc.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("upsert work_center: %w", err)
	}
	return &wc, nil
}

func (r *PostgresRepository) ListCycleTimes(ctx context.Context) ([]MasterCycleTime, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, item_number, work_center, cycle_time_sec, mp, berat_per_kemasan, updated_at FROM master_cycletime ORDER BY item_number, work_center`)
	if err != nil {
		return nil, fmt.Errorf("list master_cycletime: %w", err)
	}
	defer rows.Close()
	var list []MasterCycleTime
	for rows.Next() {
		var ct MasterCycleTime
		if err := rows.Scan(&ct.ID, &ct.ItemNumber, &ct.WorkCenter, &ct.CycleTimeSec, &ct.MP, &ct.BeratPerKemasan, &ct.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, ct)
	}
	return list, rows.Err()
}

func (r *PostgresRepository) UpsertCycleTime(ctx context.Context, ct MasterCycleTime) (*MasterCycleTime, error) {
	ct.ItemNumber = strings.TrimSpace(ct.ItemNumber)
	ct.WorkCenter = strings.TrimSpace(ct.WorkCenter)
	if ct.ItemNumber == "" || ct.WorkCenter == "" || ct.CycleTimeSec <= 0 || ct.MP <= 0 || ct.BeratPerKemasan <= 0 {
		return nil, fmt.Errorf("%w: itemNumber, workCenter, cycleTimeSec (> 0), mp (> 0), and beratPerKemasan (> 0) are required", ErrInvalidInput)
	}
	err := r.pool.QueryRow(ctx, `
		INSERT INTO master_cycletime (item_number, work_center, cycle_time_sec, mp, berat_per_kemasan, updated_at)
		VALUES ($1, $2, $3, $4, $5, NOW())
		ON CONFLICT (item_number, work_center) DO UPDATE SET
			cycle_time_sec = EXCLUDED.cycle_time_sec,
			mp = EXCLUDED.mp,
			berat_per_kemasan = EXCLUDED.berat_per_kemasan,
			updated_at = NOW()
		RETURNING id, updated_at
	`, ct.ItemNumber, ct.WorkCenter, ct.CycleTimeSec, ct.MP, ct.BeratPerKemasan).Scan(&ct.ID, &ct.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("upsert master_cycletime: %w", err)
	}
	return &ct, nil
}
