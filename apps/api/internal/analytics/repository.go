package analytics

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"kony-dashboard/apps/api/internal/analytics/engine"
	"kony-dashboard/apps/api/internal/production"
)

type Repository interface {
	GetDashboardSummary(ctx context.Context, filters production.ProductionFilters) (DashboardSummary, error)
	GetProductionTrend(ctx context.Context, filters production.ProductionFilters, granularity Granularity) ([]TrendPoint, error)
	GetStatusDistribution(ctx context.Context, filters production.ProductionFilters) ([]CategoryValue, error)
	GetQuantityByWorkCenter(ctx context.Context, filters production.ProductionFilters, limit int) ([]CategoryValue, error)
	GetQuantityByModule(ctx context.Context, filters production.ProductionFilters) ([]CategoryValue, error)
	GetTopItems(ctx context.Context, filters production.ProductionFilters, limit int) ([]TopItem, error)
	GetBatchDistribution(ctx context.Context, filters production.ProductionFilters) ([]CategoryValue, error)
	CompareSnapshots(ctx context.Context, baseID, targetID uuid.UUID, filters production.ProductionFilters) (SnapshotComparison, error)
	GetOpenBacklogByWorkCenter(ctx context.Context, filters production.ProductionFilters, limit int) ([]WorkCenterBacklog, error)
	GetOpenOrderAging(ctx context.Context, filters production.ProductionFilters) (OpenOrderAging, error)
	GetWorkCenterModuleMatrix(ctx context.Context, filters production.ProductionFilters, limit int) (WorkCenterModuleMatrix, error)
	GetModuleTrend(ctx context.Context, filters production.ProductionFilters, granularity Granularity) (ModuleTrend, error)
	GetAxDashboard(ctx context.Context, snapshotID *uuid.UUID, startDate, endDate string) (engine.DashboardPeriodMetrics, error)
}

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) GetDashboardSummary(ctx context.Context, filters production.ProductionFilters) (DashboardSummary, error) {
	fromSQL, whereSQL, args := production.BuildSnapshotQuery(filters)

	var summary DashboardSummary
	aggQuery := fmt.Sprintf(`
		SELECT
			COUNT(*)::BIGINT,
			COUNT(*) FILTER (WHERE base.status <> 'Ended' OR base.remain_status = 'Material consumption')::BIGINT,
			COALESCE(SUM(base.quantity), 0)::TEXT,
			COUNT(DISTINCT base.item_number)::BIGINT,
			COUNT(DISTINCT COALESCE(wca.canonical_work_center_key, base.work_center_key))::BIGINT,
			MIN(TO_CHAR(base.schedule_date, 'YYYY-MM-DD')),
			MAX(TO_CHAR(base.schedule_date, 'YYYY-MM-DD'))
		%s
		%s`, fromSQL, whereSQL)

	if err := r.pool.QueryRow(ctx, aggQuery, args...).Scan(
		&summary.ProductionOrderCount,
		&summary.OpenOrderCount,
		&summary.QuantitySum,
		&summary.DistinctItemCount,
		&summary.WorkCenterCount,
		&summary.MinScheduleDate,
		&summary.MaxScheduleDate,
	); err != nil {
		return DashboardSummary{}, fmt.Errorf("dashboard summary query: %w", err)
	}

	// Count casefold collisions (e.g., KONY-41 vs Kony-41) where canonical alias is not yet unifying them.
	collisionQuery := fmt.Sprintf(`
		SELECT COUNT(*)::BIGINT FROM (
			SELECT UPPER(COALESCE(wca.canonical_work_center_key, base.work_center_key)) AS cf
			%s
			%s
			GROUP BY 1
			HAVING COUNT(DISTINCT COALESCE(wca.canonical_work_center_key, base.work_center_key)) > 1
		) sub`, fromSQL, whereSQL)
	_ = r.pool.QueryRow(ctx, collisionQuery, args...).Scan(&summary.CasefoldVariantGroups)

	// Latest applied snapshot metadata
	var latestID, latestName string
	var latestAt time.Time
	err := r.pool.QueryRow(ctx, `
		SELECT id::TEXT, original_filename, applied_at
		FROM import_batches
		WHERE state = 'applied'
		ORDER BY applied_at DESC
		LIMIT 1`).Scan(&latestID, &latestName, &latestAt)
	if err == nil {
		summary.LatestImportBatchID = &latestID
		summary.LatestImportFilename = &latestName
		summary.LatestAppliedAt = &latestAt
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return DashboardSummary{}, err
	}

	if filters.SnapshotID != nil {
		var sID, sState, sName string
		if err := r.pool.QueryRow(ctx, `
			SELECT id::TEXT, state, original_filename
			FROM import_batches
			WHERE id = $1`, *filters.SnapshotID).Scan(&sID, &sState, &sName); err == nil {
			summary.ActiveSnapshotID = &sID
			summary.ActiveSnapshotState = &sState
			summary.ActiveSnapshotFilename = &sName
		}
	} else if summary.LatestImportBatchID != nil {
		sState := "applied"
		summary.ActiveSnapshotID = summary.LatestImportBatchID
		summary.ActiveSnapshotState = &sState
		summary.ActiveSnapshotFilename = summary.LatestImportFilename
	}

	return summary, nil
}

func (r *PostgresRepository) GetProductionTrend(ctx context.Context, filters production.ProductionFilters, granularity Granularity) ([]TrendPoint, error) {
	fromSQL, whereSQL, args := production.BuildSnapshotQuery(filters)
	truncUnit := "day"
	formatExpr := "TO_CHAR(DATE_TRUNC('day', base.schedule_date), 'YYYY-MM-DD')"
	switch granularity {
	case GranularityWeek:
		truncUnit = "week"
		formatExpr = "TO_CHAR(DATE_TRUNC('week', base.schedule_date), 'YYYY-MM-DD')"
	case GranularityMonth:
		truncUnit = "month"
		formatExpr = "TO_CHAR(DATE_TRUNC('month', base.schedule_date), 'YYYY-MM')"
	}

	query := fmt.Sprintf(`
		SELECT
			%s AS period_label,
			COUNT(*)::BIGINT,
			COALESCE(SUM(base.quantity), 0)::TEXT,
			COUNT(*) FILTER (WHERE NOT %s)::BIGINT,
			COUNT(*) FILTER (WHERE %s)::BIGINT,
			COALESCE(SUM(base.quantity) FILTER (WHERE NOT %s), 0)::TEXT,
			COALESCE(SUM(base.quantity) FILTER (WHERE %s), 0)::TEXT
		%s
		%s
		GROUP BY DATE_TRUNC('%s', base.schedule_date), period_label
		ORDER BY DATE_TRUNC('%s', base.schedule_date) ASC`,
		formatExpr, openOrderCondition, openOrderCondition, openOrderCondition, openOrderCondition, fromSQL, whereSQL, truncUnit, truncUnit)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	points := []TrendPoint{}
	for rows.Next() {
		var pt TrendPoint
		if err := rows.Scan(
			&pt.Period,
			&pt.OrderCount,
			&pt.QuantitySum,
			&pt.EndedCount,
			&pt.OpenCount,
			&pt.EndedQuantitySum,
			&pt.OpenQuantitySum,
		); err != nil {
			return nil, err
		}
		points = append(points, pt)
	}
	return points, nil
}

func (r *PostgresRepository) GetStatusDistribution(ctx context.Context, filters production.ProductionFilters) ([]CategoryValue, error) {
	fromSQL, whereSQL, args := production.BuildSnapshotQuery(filters)
	query := fmt.Sprintf(`
		SELECT
			base.status,
			FALSE,
			COUNT(*)::BIGINT,
			COALESCE(SUM(base.quantity), 0)::TEXT
		%s
		%s
		GROUP BY base.status
		ORDER BY COUNT(*) DESC, base.status ASC`, fromSQL, whereSQL)

	return scanCategoryValues(ctx, r.pool, query, args)
}

func (r *PostgresRepository) GetQuantityByWorkCenter(ctx context.Context, filters production.ProductionFilters, limit int) ([]CategoryValue, error) {
	if limit <= 0 || limit > 20 {
		limit = 20
	}
	fromSQL, whereSQL, args := production.BuildSnapshotQuery(filters)
	query := fmt.Sprintf(`
		SELECT
			COALESCE(wca.canonical_work_center_key, base.work_center_key) AS wc_key,
			FALSE,
			COUNT(*)::BIGINT,
			COALESCE(SUM(base.quantity), 0)::TEXT
		%s
		%s
		GROUP BY 1
		ORDER BY SUM(base.quantity) DESC, 1 ASC
		LIMIT $%d`, fromSQL, whereSQL, len(args)+1)

	return scanCategoryValues(ctx, r.pool, query, append(append([]any{}, args...), limit))
}

func (r *PostgresRepository) GetQuantityByModule(ctx context.Context, filters production.ProductionFilters) ([]CategoryValue, error) {
	fromSQL, whereSQL, args := production.BuildSnapshotQuery(filters)
	query := fmt.Sprintf(`
		SELECT
			COALESCE(base.module_id, '(missing)') AS mod_label,
			(base.module_id IS NULL) AS is_missing,
			COUNT(*)::BIGINT,
			COALESCE(SUM(base.quantity), 0)::TEXT
		%s
		%s
		GROUP BY base.module_id
		ORDER BY SUM(base.quantity) DESC, mod_label ASC`, fromSQL, whereSQL)

	return scanCategoryValues(ctx, r.pool, query, args)
}

func (r *PostgresRepository) GetTopItems(ctx context.Context, filters production.ProductionFilters, limit int) ([]TopItem, error) {
	if limit <= 0 || limit > 20 {
		limit = 20
	}
	fromSQL, whereSQL, args := production.BuildSnapshotQuery(filters)
	query := fmt.Sprintf(`
		SELECT
			base.item_number,
			MIN(base.item_name),
			COUNT(*)::BIGINT,
			COALESCE(SUM(base.quantity), 0)::TEXT
		%s
		%s
		GROUP BY base.item_number
		ORDER BY SUM(base.quantity) DESC, base.item_number ASC
		LIMIT $%d`, fromSQL, whereSQL, len(args)+1)

	rows, err := r.pool.Query(ctx, query, append(append([]any{}, args...), limit)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []TopItem{}
	for rows.Next() {
		var item TopItem
		if err := rows.Scan(&item.ItemNumber, &item.ItemName, &item.OrderCount, &item.QuantitySum); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (r *PostgresRepository) GetBatchDistribution(ctx context.Context, filters production.ProductionFilters) ([]CategoryValue, error) {
	fromSQL, whereSQL, args := production.BuildSnapshotQuery(filters)
	query := fmt.Sprintf(`
		SELECT
			base.production_batch,
			FALSE,
			COUNT(*)::BIGINT,
			COALESCE(SUM(base.quantity), 0)::TEXT
		%s
		%s
		GROUP BY base.production_batch
		ORDER BY base.production_batch ASC`, fromSQL, whereSQL)

	return scanCategoryValues(ctx, r.pool, query, args)
}

func (r *PostgresRepository) CompareSnapshots(ctx context.Context, baseID, targetID uuid.UUID, filters production.ProductionFilters) (SnapshotComparison, error) {
	baseFilters := filters
	baseFilters.SnapshotID = &baseID
	targetFilters := filters
	targetFilters.SnapshotID = &targetID

	baseSummary, err := r.GetDashboardSummary(ctx, baseFilters)
	if err != nil {
		return SnapshotComparison{}, err
	}
	targetSummary, err := r.GetDashboardSummary(ctx, targetFilters)
	if err != nil {
		return SnapshotComparison{}, err
	}
	baseStatus, err := r.GetStatusDistribution(ctx, baseFilters)
	if err != nil {
		return SnapshotComparison{}, err
	}
	targetStatus, err := r.GetStatusDistribution(ctx, targetFilters)
	if err != nil {
		return SnapshotComparison{}, err
	}

	return SnapshotComparison{
		BaseSummary:   baseSummary,
		TargetSummary: targetSummary,
		BaseStatus:    baseStatus,
		TargetStatus:  targetStatus,
	}, nil
}

func scanCategoryValues(ctx context.Context, pool *pgxpool.Pool, query string, args []any) ([]CategoryValue, error) {
	rows, err := pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []CategoryValue{}
	for rows.Next() {
		var c CategoryValue
		if err := rows.Scan(&c.Label, &c.IsMissing, &c.OrderCount, &c.QuantitySum); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, nil
}

func appendWhereClause(whereSQL, cond string) string {
	if whereSQL == "" {
		return "WHERE " + cond
	}
	return whereSQL + " AND " + cond
}

const openOrderCondition = `(base.status <> 'Ended' OR base.remain_status = 'Material consumption')`

func (r *PostgresRepository) GetOpenBacklogByWorkCenter(ctx context.Context, filters production.ProductionFilters, limit int) ([]WorkCenterBacklog, error) {
	if limit <= 0 || limit > 20 {
		limit = 12
	}
	fromSQL, whereSQL, args := production.BuildSnapshotQuery(filters)
	openWhere := appendWhereClause(whereSQL, openOrderCondition)

	query := fmt.Sprintf(`
		SELECT
			COALESCE(wca.canonical_work_center_key, base.work_center_key) AS wc_key,
			COUNT(*) FILTER (WHERE base.status = 'Created')::BIGINT,
			COUNT(*) FILTER (WHERE base.status = 'Estimated')::BIGINT,
			COUNT(*) FILTER (WHERE base.status = 'Reported as finished')::BIGINT,
			COUNT(*) FILTER (WHERE base.status NOT IN ('Created', 'Estimated', 'Reported as finished'))::BIGINT,
			COUNT(*)::BIGINT,
			COALESCE(SUM(base.quantity), 0)::TEXT
		%s
		%s
		GROUP BY 1
		ORDER BY COUNT(*) DESC, SUM(base.quantity) DESC, 1 ASC
		LIMIT $%d`, fromSQL, openWhere, len(args)+1)

	rows, err := r.pool.Query(ctx, query, append(append([]any{}, args...), limit)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []WorkCenterBacklog{}
	for rows.Next() {
		var row WorkCenterBacklog
		if err := rows.Scan(
			&row.WorkCenter,
			&row.CreatedCount,
			&row.EstimatedCount,
			&row.ReportedCount,
			&row.OtherOpenCount,
			&row.TotalOpenCount,
			&row.OpenQuantitySum,
		); err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, nil
}

func (r *PostgresRepository) GetOpenOrderAging(ctx context.Context, filters production.ProductionFilters) (OpenOrderAging, error) {
	fromSQL, whereSQL, args := production.BuildSnapshotQuery(filters)

	var asOfDate string
	refQuery := fmt.Sprintf(`
		SELECT TO_CHAR(COALESCE(MAX(base.schedule_date), CURRENT_DATE), 'YYYY-MM-DD')
		%s
		%s`, fromSQL, whereSQL)
	if err := r.pool.QueryRow(ctx, refQuery, args...).Scan(&asOfDate); err != nil {
		return OpenOrderAging{}, err
	}

	openWhere := appendWhereClause(whereSQL, openOrderCondition)
	refParam := len(args) + 1
	agingQuery := fmt.Sprintf(`
		SELECT
			CASE
				WHEN ($%d::DATE - base.schedule_date) <= 0 THEN 'On-Track (<=0d)'
				WHEN ($%d::DATE - base.schedule_date) <= 7 THEN '1-7d Overdue'
				WHEN ($%d::DATE - base.schedule_date) <= 30 THEN '8-30d Overdue'
				WHEN ($%d::DATE - base.schedule_date) <= 60 THEN '31-60d Overdue'
				ELSE '>60d Ghost WIP'
			END AS bucket,
			COUNT(*) FILTER (WHERE base.status = 'Created')::BIGINT,
			COUNT(*) FILTER (WHERE base.status = 'Estimated')::BIGINT,
			COUNT(*) FILTER (WHERE base.status = 'Reported as finished')::BIGINT,
			COUNT(*) FILTER (WHERE base.status NOT IN ('Created', 'Estimated', 'Reported as finished'))::BIGINT,
			COUNT(*)::BIGINT,
			COALESCE(SUM(base.quantity), 0)::TEXT
		%s
		%s
		GROUP BY 1`, refParam, refParam, refParam, refParam, fromSQL, openWhere)

	rows, err := r.pool.Query(ctx, agingQuery, append(append([]any{}, args...), asOfDate)...)
	if err != nil {
		return OpenOrderAging{}, err
	}
	defer rows.Close()

	byBucket := map[string]AgingBucket{}
	for rows.Next() {
		var b AgingBucket
		if err := rows.Scan(
			&b.Bucket,
			&b.CreatedCount,
			&b.EstimatedCount,
			&b.ReportedCount,
			&b.OtherOpenCount,
			&b.TotalOpenCount,
			&b.OpenQuantitySum,
		); err != nil {
			return OpenOrderAging{}, err
		}
		byBucket[b.Bucket] = b
	}

	orderedBuckets := []string{
		"On-Track (<=0d)",
		"1-7d Overdue",
		"8-30d Overdue",
		"31-60d Overdue",
		">60d Ghost WIP",
	}
	result := make([]AgingBucket, 0, len(orderedBuckets))
	for _, key := range orderedBuckets {
		if b, ok := byBucket[key]; ok {
			result = append(result, b)
		} else {
			result = append(result, AgingBucket{Bucket: key, OpenQuantitySum: "0"})
		}
	}

	return OpenOrderAging{
		AsOfDate: asOfDate,
		Data:     result,
	}, nil
}

func (r *PostgresRepository) GetWorkCenterModuleMatrix(ctx context.Context, filters production.ProductionFilters, limit int) (WorkCenterModuleMatrix, error) {
	if limit <= 0 || limit > 20 {
		limit = 12
	}
	fromSQL, whereSQL, args := production.BuildSnapshotQuery(filters)

	topWCs, err := r.GetQuantityByWorkCenter(ctx, filters, limit)
	if err != nil {
		return WorkCenterModuleMatrix{}, err
	}
	modulesList, err := r.GetQuantityByModule(ctx, filters)
	if err != nil {
		return WorkCenterModuleMatrix{}, err
	}

	wcNames := make([]string, 0, len(topWCs))
	for _, wc := range topWCs {
		wcNames = append(wcNames, wc.Label)
	}
	modNames := make([]string, 0, len(modulesList))
	for _, m := range modulesList {
		modNames = append(modNames, m.Label)
	}
	if len(wcNames) == 0 || len(modNames) == 0 {
		return WorkCenterModuleMatrix{
			WorkCenters: wcNames,
			Modules:     modNames,
			Cells:       []WorkCenterModuleCell{},
		}, nil
	}

	wcFilter := appendWhereClause(whereSQL, fmt.Sprintf("COALESCE(wca.canonical_work_center_key, base.work_center_key) = ANY($%d)", len(args)+1))
	query := fmt.Sprintf(`
		SELECT
			COALESCE(wca.canonical_work_center_key, base.work_center_key) AS wc_key,
			COALESCE(base.module_id, '(missing)') AS mod_label,
			(base.module_id IS NULL) AS is_missing,
			COUNT(*)::BIGINT,
			COALESCE(SUM(base.quantity), 0)::TEXT
		%s
		%s
		GROUP BY 1, base.module_id`, fromSQL, wcFilter)

	rows, err := r.pool.Query(ctx, query, append(append([]any{}, args...), wcNames)...)
	if err != nil {
		return WorkCenterModuleMatrix{}, err
	}
	defer rows.Close()

	cells := []WorkCenterModuleCell{}
	for rows.Next() {
		var c WorkCenterModuleCell
		if err := rows.Scan(&c.WorkCenter, &c.ModuleID, &c.IsMissing, &c.OrderCount, &c.QuantitySum); err != nil {
			return WorkCenterModuleMatrix{}, err
		}
		cells = append(cells, c)
	}

	return WorkCenterModuleMatrix{
		WorkCenters: wcNames,
		Modules:     modNames,
		Cells:       cells,
	}, nil
}

func (r *PostgresRepository) GetModuleTrend(ctx context.Context, filters production.ProductionFilters, granularity Granularity) (ModuleTrend, error) {
	truncUnit := "day"
	formatExpr := "TO_CHAR(DATE_TRUNC('day', base.schedule_date), 'YYYY-MM-DD')"
	switch granularity {
	case GranularityWeek:
		truncUnit = "week"
		formatExpr = "TO_CHAR(DATE_TRUNC('week', base.schedule_date), 'YYYY-MM-DD')"
	case GranularityMonth:
		truncUnit = "month"
		formatExpr = "TO_CHAR(DATE_TRUNC('month', base.schedule_date), 'YYYY-MM')"
	}

	modulesList, err := r.GetQuantityByModule(ctx, filters)
	if err != nil {
		return ModuleTrend{}, err
	}
	if len(modulesList) == 0 {
		return ModuleTrend{
			Granularity: granularity,
			Periods:     []string{},
			Series:      []ModuleTrendSeries{},
		}, nil
	}

	const maxTopModules = 6
	topNames := make([]string, 0, maxTopModules)
	hasMissing := false
	namedCount := 0
	for _, m := range modulesList {
		if m.IsMissing {
			hasMissing = true
			continue
		}
		namedCount++
		if len(topNames) < maxTopModules {
			topNames = append(topNames, m.Label)
		}
	}
	hasOthers := namedCount > maxTopModules

	fromSQL, whereSQL, args := production.BuildSnapshotQuery(filters)
	topParam := len(args) + 1
	query := fmt.Sprintf(`
		SELECT
			%s AS period_label,
			CASE
				WHEN base.module_id IS NULL THEN '(missing)'
				WHEN base.module_id = ANY($%d) THEN base.module_id
				ELSE 'Others'
			END AS series_label,
			COALESCE(SUM(base.quantity), 0)::TEXT
		%s
		%s
		GROUP BY DATE_TRUNC('%s', base.schedule_date), period_label, series_label
		ORDER BY DATE_TRUNC('%s', base.schedule_date) ASC`,
		formatExpr, topParam, fromSQL, whereSQL, truncUnit, truncUnit)

	rows, err := r.pool.Query(ctx, query, append(append([]any{}, args...), topNames)...)
	if err != nil {
		return ModuleTrend{}, err
	}
	defer rows.Close()

	periods := []string{}
	periodIndex := map[string]int{}
	valuesBySeries := map[string]map[string]string{}

	for rows.Next() {
		var period, label, qty string
		if err := rows.Scan(&period, &label, &qty); err != nil {
			return ModuleTrend{}, err
		}
		if _, exists := periodIndex[period]; !exists {
			periodIndex[period] = len(periods)
			periods = append(periods, period)
		}
		if valuesBySeries[label] == nil {
			valuesBySeries[label] = map[string]string{}
		}
		valuesBySeries[label][period] = qty
	}

	seriesOrder := append([]string{}, topNames...)
	if hasOthers {
		seriesOrder = append(seriesOrder, "Others")
	}
	if hasMissing {
		seriesOrder = append(seriesOrder, "(missing)")
	}

	series := make([]ModuleTrendSeries, 0, len(seriesOrder))
	for _, label := range seriesOrder {
		pts := make([]string, len(periods))
		perMap := valuesBySeries[label]
		for i, p := range periods {
			if v, ok := perMap[p]; ok {
				pts[i] = v
			} else {
				pts[i] = "0"
			}
		}
		series = append(series, ModuleTrendSeries{
			ModuleID:  label,
			IsMissing: label == "(missing)",
			Data:      pts,
		})
	}

	return ModuleTrend{
		Granularity: granularity,
		Periods:     periods,
		Series:      series,
	}, nil
}
