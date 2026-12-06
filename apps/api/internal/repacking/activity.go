package repacking

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type ActivityStandard struct {
	ID          int64   `json:"id"`
	Name        string  `json:"name"`
	WorkCenter  string  `json:"workCenter"`
	DurationSec float64 `json:"durationSec"`
	MP          int     `json:"mp"`
}

func (item ActivityStandard) validate() error {
	switch {
	case item.ID < 0:
		return fmt.Errorf("%w: ID master aktivitas tidak valid", ErrInvalidInput)
	case strings.TrimSpace(item.Name) == "":
		return fmt.Errorf("%w: isi nama aktivitas", ErrInvalidInput)
	case item.DurationSec <= 0 || math.IsNaN(item.DurationSec) || math.IsInf(item.DurationSec, 0):
		return fmt.Errorf("%w: isi waktu (s) per kejadian lebih dari 0", ErrInvalidInput)
	case item.MP <= 0:
		return fmt.Errorf("%w: isi MP standar dengan bilangan bulat minimal 1", ErrInvalidInput)
	default:
		return nil
	}
}

type ActivityLog struct {
	ID            int64    `json:"id"`
	Date          string   `json:"date"`
	WorkCenter    string   `json:"workCenter"`
	Mode          string   `json:"mode"`
	StandardID    int64    `json:"standardId"`
	Name          string   `json:"name"`
	DurationSec   float64  `json:"durationSec"`
	MP            int      `json:"mp"`
	Occurrences   int      `json:"occurrences"`
	EmployeeNames []string `json:"employeeNames"`
	RawAXID       *int64   `json:"rawAxId,omitempty"`
	Production    string   `json:"production,omitempty"`
	LoadingHours  float64  `json:"loadingHours"`
	activeCenter  bool
}

func (a ActivityLog) countsForPacking(filter DashboardFilter) bool {
	return (filter.WorkCenter == "" || lookupWorkCenterKey(filter.WorkCenter) == lookupWorkCenterKey(a.WorkCenter)) && a.Mode == "packing" && (a.WorkCenter == "" || a.activeCenter && isRepackingCenter(a.WorkCenter, filter.IncludeOptional)) && filter.includesDate(&a.Date)
}

func (r *PostgresRepository) ListActivityStandards(ctx context.Context) ([]ActivityStandard, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT a.id, a.name, COALESCE(wc.work_center, ''), a.duration_seconds, a.mp
		FROM repacking_activity_standards a
		LEFT JOIN work_centers wc ON wc.id=a.work_center_id
		ORDER BY a.name, a.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ActivityStandard{}
	for rows.Next() {
		var item ActivityStandard
		if err := rows.Scan(&item.ID, &item.Name, &item.WorkCenter, &item.DurationSec, &item.MP); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *PostgresRepository) SaveActivityStandard(ctx context.Context, item ActivityStandard) (*ActivityStandard, error) {
	item.Name = strings.TrimSpace(item.Name)
	item.WorkCenter = strings.TrimSpace(item.WorkCenter)
	if err := item.validate(); err != nil {
		return nil, err
	}
	var workCenterID *int64
	if item.WorkCenter != "" {
		var id int64
		err := r.pool.QueryRow(ctx, `
			SELECT id, work_center FROM work_centers
			WHERE repacking_work_center_key(work_center)=repacking_work_center_key($1)
			  AND machine_type='packing' AND status='active'
			ORDER BY (work_center=$2) DESC, id LIMIT 1`,
			item.WorkCenter, workCenterLabel(lookupWorkCenterKey(item.WorkCenter))).Scan(&id, &item.WorkCenter)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("%w: work center Packing belum aktif", ErrMissingMasterData)
		}
		if err != nil {
			return nil, err
		}
		workCenterID = &id
	}
	var err error
	if item.ID == 0 {
		err = r.pool.QueryRow(ctx, `INSERT INTO repacking_activity_standards (name, work_center_id, duration_seconds, mp) VALUES ($1,$2,$3,$4) RETURNING id`,
			item.Name, workCenterID, item.DurationSec, item.MP).Scan(&item.ID)
	} else {
		err = r.pool.QueryRow(ctx, `UPDATE repacking_activity_standards SET name=$1, work_center_id=$2, duration_seconds=$3, mp=$4 WHERE id=$5 RETURNING id`,
			item.Name, workCenterID, item.DurationSec, item.MP, item.ID).Scan(&item.ID)
	}
	var pgErr *pgconn.PgError
	switch {
	case errors.As(err, &pgErr) && pgErr.Code == "23505":
		return nil, fmt.Errorf("%w: nama aktivitas sudah terdaftar", ErrInUse)
	case errors.Is(err, pgx.ErrNoRows):
		return nil, ErrNotFound
	case err != nil:
		return nil, err
	default:
		return &item, nil
	}
}

func (r *PostgresRepository) DeleteActivityStandard(ctx context.Context, id int64) error {
	result, err := r.pool.Exec(ctx, `DELETE FROM repacking_activity_standards WHERE id=$1`, id)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		return fmt.Errorf("%w: standar masih dipakai pada catatan aktivitas", ErrInUse)
	}
	return deleteResult(result, err)
}

func (r *PostgresRepository) ListActivityLogs(ctx context.Context) ([]ActivityLog, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT a.id, a.activity_date::text, COALESCE(wc.work_center, ''), a.mode, a.standard_id, a.standard_name, a.standard_duration_seconds,
		       a.standard_mp, a.occurrences, a.employee_names, a.raw_ax_id, COALESCE(ra.production, ''), COALESCE(wc.status = 'active' AND wc.machine_type = 'packing', FALSE)
		FROM repacking_activity_logs a
		LEFT JOIN work_centers wc ON wc.id=a.work_center_id
		LEFT JOIN raw_ax ra ON ra.id=a.raw_ax_id
		ORDER BY a.activity_date DESC, a.id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ActivityLog{}
	for rows.Next() {
		var a ActivityLog
		if err := rows.Scan(&a.ID, &a.Date, &a.WorkCenter, &a.Mode, &a.StandardID, &a.Name, &a.DurationSec, &a.MP,
			&a.Occurrences, &a.EmployeeNames, &a.RawAXID, &a.Production, &a.activeCenter); err != nil {
			return nil, err
		}
		a.LoadingHours = a.DurationSec * float64(a.MP) * float64(a.Occurrences) / 3600
		items = append(items, a)
	}
	return items, rows.Err()
}

func (r *PostgresRepository) SaveActivityLog(ctx context.Context, a ActivityLog) (*ActivityLog, error) {
	a.WorkCenter = strings.TrimSpace(a.WorkCenter)
	a.EmployeeNames = normalizeActivityEmployeeNames(a.EmployeeNames)
	if a.ID < 0 || a.Date == "" || !validDashboardDate(a.Date) ||
		a.StandardID <= 0 || a.Occurrences <= 0 ||
		(a.WorkCenter != "" && !isRepackingCenter(a.WorkCenter, true)) ||
		(a.WorkCenter == "" && a.RawAXID != nil) ||
		(a.Mode != "packing" && !(a.Mode == "proses" && a.WorkCenter != "" && !isRepackingCenter(a.WorkCenter, false))) {
		return nil, fmt.Errorf("%w: isi tanggal, mode, aktivitas, dan jumlah kejadian yang valid; referensi ERP memerlukan work center", ErrInvalidInput)
	}
	var centerID *int64
	var err error
	if a.WorkCenter != "" {
		err = r.pool.QueryRow(ctx, `
		SELECT id, work_center FROM work_centers
		WHERE repacking_work_center_key(work_center)=repacking_work_center_key($1)
		  AND machine_type='packing' AND status='active'
		ORDER BY (work_center=$2) DESC, id LIMIT 1`, a.WorkCenter, workCenterLabel(lookupWorkCenterKey(a.WorkCenter))).Scan(&centerID, &a.WorkCenter)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("%w: work center Packing belum aktif", ErrMissingMasterData)
		}
		if err != nil {
			return nil, err
		}
	}
	if a.RawAXID != nil {
		err = r.pool.QueryRow(ctx, `
			SELECT production FROM raw_ax WHERE id=$1
			AND NOT EXISTS (SELECT 1 FROM repacking_removed_orders WHERE raw_ax_id=$1)
			AND repacking_work_center_key(work_center)=repacking_work_center_key($2)`,
			a.RawAXID, a.WorkCenter).Scan(&a.Production)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("%w: order harus berasal dari work center yang sama", ErrInvalidInput)
		}
		if err != nil {
			return nil, err
		}
	}
	if a.ID == 0 {
		err = r.pool.QueryRow(ctx, `
			INSERT INTO repacking_activity_logs (activity_date, work_center_id, mode, standard_id, occurrences, employee_names, raw_ax_id,
				standard_name, standard_duration_seconds, standard_mp)
			SELECT $1::text::date,$2,$3,id,$5,$6,$7,name,duration_seconds,mp FROM repacking_activity_standards WHERE id=$4
			RETURNING id, standard_name, standard_duration_seconds, standard_mp`,
			a.Date, centerID, a.Mode, a.StandardID, a.Occurrences, a.EmployeeNames, a.RawAXID).Scan(&a.ID, &a.Name, &a.DurationSec, &a.MP)
	} else {
		err = r.pool.QueryRow(ctx, `
			UPDATE repacking_activity_logs a
			SET activity_date=$1::text::date, work_center_id=$2, mode=$3, standard_id=s.id, occurrences=$5, employee_names=$6, raw_ax_id=$7,
				standard_name=CASE WHEN a.standard_id=s.id THEN a.standard_name ELSE s.name END,
				standard_duration_seconds=CASE WHEN a.standard_id=s.id THEN a.standard_duration_seconds ELSE s.duration_seconds END,
				standard_mp=CASE WHEN a.standard_id=s.id THEN a.standard_mp ELSE s.mp END
			FROM repacking_activity_standards s WHERE a.id=$8 AND s.id=$4
			RETURNING a.id, a.standard_name, a.standard_duration_seconds, a.standard_mp`,
			a.Date, centerID, a.Mode, a.StandardID, a.Occurrences, a.EmployeeNames, a.RawAXID, a.ID).Scan(&a.ID, &a.Name, &a.DurationSec, &a.MP)
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	a.LoadingHours = a.DurationSec * float64(a.MP) * float64(a.Occurrences) / 3600
	return &a, nil
}

func normalizeActivityEmployeeNames(names []string) []string {
	result := make([]string, 0, len(names))
	seen := make(map[string]struct{}, len(names))
	for _, name := range names {
		name = strings.TrimSpace(name)
		key := strings.ToLower(name)
		if name == "" {
			continue
		}
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		result = append(result, name)
	}
	return result
}

func (r *PostgresRepository) DeleteActivityLog(ctx context.Context, id int64) error {
	result, err := r.pool.Exec(ctx, `DELETE FROM repacking_activity_logs WHERE id=$1`, id)
	return deleteResult(result, err)
}
