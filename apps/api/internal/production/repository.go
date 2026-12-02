package production

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	ListProductionOrders(ctx context.Context, input ListOrdersInput) (ProductionOrderPage, error)
	GetProductionOrder(ctx context.Context, productionCode string) (ProductionOrder, error)
	GetProductionOrderHistory(ctx context.Context, productionCode string, page, pageSize int) (OrderHistoryPage, error)
	ListWorkCenters(ctx context.Context, filters ProductionFilters) ([]WorkCenterSummary, error)
	ListItems(ctx context.Context, filters ProductionFilters, page, pageSize int) ([]ItemSummary, PaginationMeta, error)
	ListBatches(ctx context.Context, filters ProductionFilters) ([]BatchSummary, error)
}

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

// BuildSnapshotQuery returns the FROM clause and WHERE conditions + args shared across
// production orders, analytics, and report exports.
func BuildSnapshotQuery(filters ProductionFilters) (fromSQL string, whereSQL string, args []any) {
	var conds []string
	argPos := 1

	if filters.SnapshotID != nil {
		fromSQL = `
			FROM import_staging_rows base
			JOIN import_batches ib ON ib.id = base.import_batch_id
			LEFT JOIN work_center_aliases wca ON wca.work_center_raw = base.work_center_key
		`
		conds = append(conds, fmt.Sprintf("base.import_batch_id = $%d", argPos))
		args = append(args, *filters.SnapshotID)
		argPos++
		conds = append(conds, "base.is_valid = TRUE")
		conds = append(conds, "ib.state IN ('applied', 'ready_for_review', 'superseded')")
	} else {
		fromSQL = `
			FROM production_orders base
			LEFT JOIN work_center_aliases wca ON wca.work_center_raw = base.work_center_key
		`
		switch filters.SnapshotScope {
		case ScopeMissing:
			conds = append(conds, "base.present_in_latest_snapshot = FALSE")
		case ScopeAll:
			// include both present and missing
		default:
			conds = append(conds, "base.present_in_latest_snapshot = TRUE")
		}
	}

	if filters.From != nil {
		conds = append(conds, fmt.Sprintf("base.schedule_date >= $%d", argPos))
		args = append(args, *filters.From)
		argPos++
	}
	if filters.To != nil {
		conds = append(conds, fmt.Sprintf("base.schedule_date <= $%d", argPos))
		args = append(args, *filters.To)
		argPos++
	}
	if filters.Status != nil {
		conds = append(conds, fmt.Sprintf("base.status = $%d", argPos))
		args = append(args, *filters.Status)
		argPos++
	}
	if filters.RemainStatus != nil {
		if *filters.RemainStatus == "__MISSING__" {
			conds = append(conds, "base.remain_status IS NULL")
		} else {
			conds = append(conds, fmt.Sprintf("base.remain_status = $%d", argPos))
			args = append(args, *filters.RemainStatus)
			argPos++
		}
	}
	if filters.WorkCenter != nil {
		conds = append(conds, fmt.Sprintf("COALESCE(wca.canonical_work_center_key, base.work_center_key) = $%d", argPos))
		args = append(args, *filters.WorkCenter)
		argPos++
	}
	if filters.ModuleID != nil {
		if *filters.ModuleID == "__MISSING__" {
			conds = append(conds, "base.module_id IS NULL")
		} else {
			conds = append(conds, fmt.Sprintf("base.module_id = $%d", argPos))
			args = append(args, *filters.ModuleID)
			argPos++
		}
	}
	if filters.Batch != nil {
		conds = append(conds, fmt.Sprintf("base.production_batch = $%d", argPos))
		args = append(args, *filters.Batch)
		argPos++
	}
	if filters.ItemNumber != nil {
		conds = append(conds, fmt.Sprintf("base.item_number ILIKE $%d", argPos))
		args = append(args, "%"+*filters.ItemNumber+"%")
		argPos++
	}
	if filters.ItemName != nil {
		conds = append(conds, fmt.Sprintf("base.item_name ILIKE $%d", argPos))
		args = append(args, "%"+*filters.ItemName+"%")
		argPos++
	}
	if filters.Production != nil {
		conds = append(conds, fmt.Sprintf("base.production_code ILIKE $%d", argPos))
		args = append(args, "%"+*filters.Production+"%")
		argPos++
	}
	if filters.ActiveOnly {
		conds = append(conds, "(base.status <> 'Ended' OR base.remain_status = 'Material consumption')")
	}

	if len(conds) == 0 {
		whereSQL = "WHERE TRUE"
	} else {
		whereSQL = "WHERE " + strings.Join(conds, " AND ")
	}
	return fromSQL, whereSQL, args
}

func (r *PostgresRepository) ListProductionOrders(ctx context.Context, input ListOrdersInput) (ProductionOrderPage, error) {
	fromSQL, whereSQL, args := BuildSnapshotQuery(input.Filters)

	var total int64
	countQuery := "SELECT COUNT(*) " + fromSQL + " " + whereSQL
	if err := r.pool.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return ProductionOrderPage{}, fmt.Errorf("count production orders: %w", err)
	}

	batchIDExpr := "base.last_seen_import_batch_id"
	presentExpr := "base.present_in_latest_snapshot"
	updatedAtExpr := "base.updated_at"
	if input.Filters.SnapshotID != nil {
		batchIDExpr = "base.import_batch_id"
		presentExpr = "TRUE"
		updatedAtExpr = "ib.uploaded_at"
	}

	sortCol := SQLSortColumn(input.SortBy)
	if sortCol == "effective_work_center" {
		sortCol = "COALESCE(wca.canonical_work_center_key, base.work_center_key)"
	} else {
		sortCol = "base." + sortCol
	}

	offset := (input.Page - 1) * input.PageSize
	limitPos := len(args) + 1
	offsetPos := len(args) + 2

	listQuery := fmt.Sprintf(`
		SELECT
			base.production_code,
			base.item_number,
			base.text_description,
			base.quantity::TEXT,
			base.status,
			base.remain_status,
			base.pool,
			base.work_center_raw,
			base.work_center_key,
			base.work_center_casefold_key,
			COALESCE(wca.canonical_work_center_key, base.work_center_key) AS effective_work_center,
			base.production_batch,
			TO_CHAR(base.schedule_date, 'YYYY-MM-DD') AS schedule_date,
			base.module_id,
			base.item_name,
			%s AS batch_id,
			%s AS present_flag,
			%s AS updated_ts
		%s
		%s
		ORDER BY %s %s, base.production_code ASC
		LIMIT $%d OFFSET $%d`,
		batchIDExpr, presentExpr, updatedAtExpr,
		fromSQL, whereSQL,
		sortCol, input.SortDirection, limitPos, offsetPos,
	)

	queryArgs := append(append([]any{}, args...), input.PageSize, offset)
	rows, err := r.pool.Query(ctx, listQuery, queryArgs...)
	if err != nil {
		return ProductionOrderPage{}, fmt.Errorf("query production orders: %w", err)
	}
	defer rows.Close()

	items := make([]ProductionOrder, 0, input.PageSize)
	for rows.Next() {
		var o ProductionOrder
		if err := rows.Scan(
			&o.ProductionCode,
			&o.ItemNumber,
			&o.TextDescription,
			&o.Quantity,
			&o.Status,
			&o.RemainStatus,
			&o.Pool,
			&o.WorkCenterRaw,
			&o.WorkCenterKey,
			&o.WorkCenterCasefoldKey,
			&o.EffectiveWorkCenter,
			&o.ProductionBatch,
			&o.ScheduleDate,
			&o.ModuleID,
			&o.ItemName,
			&o.LastSeenImportBatchID,
			&o.PresentInLatestSnapshot,
			&o.UpdatedAt,
		); err != nil {
			return ProductionOrderPage{}, err
		}
		items = append(items, o)
	}

	var out ProductionOrderPage
	out.Data = items
	out.Meta.Pagination = buildPaginationMeta(input.Page, input.PageSize, total)
	return out, nil
}

func (r *PostgresRepository) GetProductionOrder(ctx context.Context, productionCode string) (ProductionOrder, error) {
	var o ProductionOrder
	err := r.pool.QueryRow(ctx, `
		SELECT
			po.production_code,
			po.item_number,
			po.text_description,
			po.quantity::TEXT,
			po.status,
			po.remain_status,
			po.pool,
			po.work_center_raw,
			po.work_center_key,
			po.work_center_casefold_key,
			COALESCE(wca.canonical_work_center_key, po.work_center_key) AS effective_work_center,
			po.production_batch,
			TO_CHAR(po.schedule_date, 'YYYY-MM-DD') AS schedule_date,
			po.module_id,
			po.item_name,
			po.last_seen_import_batch_id,
			po.present_in_latest_snapshot,
			po.updated_at
		FROM production_orders po
		LEFT JOIN work_center_aliases wca ON wca.work_center_raw = po.work_center_key
		WHERE po.production_code = $1
		LIMIT 1`, productionCode).Scan(
		&o.ProductionCode,
		&o.ItemNumber,
		&o.TextDescription,
		&o.Quantity,
		&o.Status,
		&o.RemainStatus,
		&o.Pool,
		&o.WorkCenterRaw,
		&o.WorkCenterKey,
		&o.WorkCenterCasefoldKey,
		&o.EffectiveWorkCenter,
		&o.ProductionBatch,
		&o.ScheduleDate,
		&o.ModuleID,
		&o.ItemName,
		&o.LastSeenImportBatchID,
		&o.PresentInLatestSnapshot,
		&o.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ProductionOrder{}, ErrOrderNotFound
		}
		return ProductionOrder{}, err
	}
	return o, nil
}

func (r *PostgresRepository) GetProductionOrderHistory(ctx context.Context, productionCode string, page, pageSize int) (OrderHistoryPage, error) {
	var total int64
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM production_order_history WHERE production_code = $1`, productionCode).Scan(&total); err != nil {
		return OrderHistoryPage{}, err
	}

	offset := (page - 1) * pageSize
	rows, err := r.pool.Query(ctx, `
		SELECT id, import_batch_id, action, before_payload, after_payload, recorded_at
		FROM production_order_history
		WHERE production_code = $1
		ORDER BY recorded_at DESC
		LIMIT $2 OFFSET $3`, productionCode, pageSize, offset)
	if err != nil {
		return OrderHistoryPage{}, err
	}
	defer rows.Close()

	entries := make([]OrderHistoryEntry, 0, pageSize)
	for rows.Next() {
		var e OrderHistoryEntry
		var beforeRaw, afterRaw []byte
		if err := rows.Scan(&e.ID, &e.ImportBatchID, &e.Action, &beforeRaw, &afterRaw, &e.RecordedAt); err != nil {
			return OrderHistoryPage{}, err
		}
		if len(beforeRaw) > 0 {
			e.BeforePayload = json.RawMessage(beforeRaw)
		}
		if len(afterRaw) > 0 {
			e.AfterPayload = json.RawMessage(afterRaw)
		}
		entries = append(entries, e)
	}

	var out OrderHistoryPage
	out.Data = entries
	out.Meta.Pagination = buildPaginationMeta(page, pageSize, total)
	return out, nil
}

func (r *PostgresRepository) ListWorkCenters(ctx context.Context, filters ProductionFilters) ([]WorkCenterSummary, error) {
	fromSQL, whereSQL, args := BuildSnapshotQuery(filters)
	query := fmt.Sprintf(`
		SELECT
			COALESCE(wca.canonical_work_center_key, base.work_center_key) AS effective_wc,
			UPPER(COALESCE(wca.canonical_work_center_key, base.work_center_key)) AS casefold_wc,
			ARRAY_AGG(DISTINCT base.work_center_raw ORDER BY base.work_center_raw) AS variants,
			COUNT(*)::BIGINT AS order_count,
			COALESCE(SUM(base.quantity), 0)::TEXT AS quantity_sum
		%s
		%s
		GROUP BY 1, 2
		ORDER BY SUM(base.quantity) DESC, 1 ASC`, fromSQL, whereSQL)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []WorkCenterSummary
	for rows.Next() {
		var s WorkCenterSummary
		if err := rows.Scan(&s.WorkCenterKey, &s.CasefoldKey, &s.RawVariants, &s.OrderCount, &s.QuantitySum); err != nil {
			return nil, err
		}
		result = append(result, s)
	}
	if result == nil {
		result = []WorkCenterSummary{}
	}
	return result, nil
}

func (r *PostgresRepository) ListItems(ctx context.Context, filters ProductionFilters, page, pageSize int) ([]ItemSummary, PaginationMeta, error) {
	fromSQL, whereSQL, args := BuildSnapshotQuery(filters)
	var total int64
	if err := r.pool.QueryRow(ctx, "SELECT COUNT(DISTINCT base.item_number) "+fromSQL+" "+whereSQL, args...).Scan(&total); err != nil {
		return nil, PaginationMeta{}, err
	}

	offset := (page - 1) * pageSize
	query := fmt.Sprintf(`
		SELECT
			base.item_number,
			MIN(base.item_name) AS item_name,
			COUNT(*)::BIGINT AS order_count,
			COALESCE(SUM(base.quantity), 0)::TEXT AS quantity_sum
		%s
		%s
		GROUP BY base.item_number
		ORDER BY SUM(base.quantity) DESC, base.item_number ASC
		LIMIT $%d OFFSET $%d`, fromSQL, whereSQL, len(args)+1, len(args)+2)

	rows, err := r.pool.Query(ctx, query, append(append([]any{}, args...), pageSize, offset)...)
	if err != nil {
		return nil, PaginationMeta{}, err
	}
	defer rows.Close()

	items := make([]ItemSummary, 0, pageSize)
	for rows.Next() {
		var item ItemSummary
		if err := rows.Scan(&item.ItemNumber, &item.ItemName, &item.OrderCount, &item.QuantitySum); err != nil {
			return nil, PaginationMeta{}, err
		}
		items = append(items, item)
	}
	return items, buildPaginationMeta(page, pageSize, total), nil
}

func (r *PostgresRepository) ListBatches(ctx context.Context, filters ProductionFilters) ([]BatchSummary, error) {
	fromSQL, whereSQL, args := BuildSnapshotQuery(filters)
	query := fmt.Sprintf(`
		SELECT
			base.production_batch,
			COUNT(*)::BIGINT AS order_count,
			COALESCE(SUM(base.quantity), 0)::TEXT AS quantity_sum
		%s
		%s
		GROUP BY base.production_batch
		ORDER BY base.production_batch ASC`, fromSQL, whereSQL)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	batches := []BatchSummary{}
	for rows.Next() {
		var b BatchSummary
		if err := rows.Scan(&b.ProductionBatch, &b.OrderCount, &b.QuantitySum); err != nil {
			return nil, err
		}
		batches = append(batches, b)
	}
	return batches, nil
}

func buildPaginationMeta(page, pageSize int, total int64) PaginationMeta {
	totalPages := 0
	if total > 0 && pageSize > 0 {
		totalPages = int(math.Ceil(float64(total) / float64(pageSize)))
	}
	return PaginationMeta{
		Page:       page,
		PageSize:   pageSize,
		TotalItems: total,
		TotalPages: totalPages,
	}
}
