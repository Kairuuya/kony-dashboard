package repacking

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func (r *PostgresRepository) DeleteOrder(ctx context.Context, id uuid.UUID) error {
	result, err := r.pool.Exec(ctx, `DELETE FROM repacking_entries WHERE id = $1`, id)
	return deleteResult(result, err)
}

func (r *PostgresRepository) RemoveSourceOrder(ctx context.Context, rawID int64, userID uuid.UUID) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var center string
	err = tx.QueryRow(ctx, `SELECT work_center FROM raw_ax WHERE id=$1 FOR UPDATE`, rawID).Scan(&center)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if !isRepackingCenter(center, true) {
		return fmt.Errorf("%w: order di luar cakupan Repacking", ErrInvalidInput)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO repacking_removed_orders (raw_ax_id, removed_by)
		VALUES ($1, $2) ON CONFLICT (raw_ax_id) DO NOTHING
	`, rawID, userID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM repacking_entries WHERE raw_ax_id=$1`, rawID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *PostgresRepository) DeleteEmployee(ctx context.Context, id string) error {
	result, err := r.pool.Exec(ctx, `DELETE FROM employees WHERE id = $1`, id)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		return fmt.Errorf("%w: employee %q masih dipakai pada aktual Repacking", ErrInUse, id)
	}
	return deleteResult(result, err)
}

func (r *PostgresRepository) DeleteWorkCenter(ctx context.Context, id int64) error {
	var found, deleted bool
	err := r.pool.QueryRow(ctx, `
		WITH target AS (
			SELECT id, work_center, machine_type,
				ltrim(repacking_work_center_key(work_center), 'ABCDEFGHIJKLMNOPQRSTUVWXYZ') AS center_number
			FROM work_centers WHERE id = $1
		), removed AS (
			DELETE FROM work_centers wc USING target t
			WHERE wc.id = t.id
			  AND (
				t.machine_type <> 'packing'
				OR NOT (t.center_number = ANY($2::text[]) OR t.center_number = ANY($3::text[]))
				OR NOT EXISTS (
					SELECT 1 FROM raw_ax ra
					WHERE repacking_work_center_key(ra.work_center) = repacking_work_center_key(t.work_center)
				)
			  )
			  AND NOT EXISTS (
				SELECT 1 FROM repacking_entries re
				WHERE repacking_work_center_key(re.work_center) = repacking_work_center_key(t.work_center)
			  )
			  AND NOT EXISTS (
				SELECT 1 FROM repacking_activity_logs al WHERE al.work_center_id=t.id
			  )
			RETURNING wc.id
		)
		SELECT EXISTS (SELECT 1 FROM target), EXISTS (SELECT 1 FROM removed)
	`, id, repackingCenterNumbers, optionalRepackingCenterNumbers).Scan(&found, &deleted)
	var pgErr *pgconn.PgError
	switch {
	case errors.As(err, &pgErr) && pgErr.Code == "23503":
		return fmt.Errorf("%w: work center masih digunakan oleh aktivitas Repacking", ErrInUse)
	case err != nil:
		return fmt.Errorf("delete work center: %w", err)
	case !found:
		return ErrNotFound
	case !deleted:
		return fmt.Errorf("%w: work center masih digunakan oleh order ERP dalam cakupan Repacking, aktual, atau aktivitas", ErrInUse)
	default:
		return nil
	}
}

func (r *PostgresRepository) DeleteCycleTime(ctx context.Context, id int64) error {
	result, err := r.pool.Exec(ctx, `DELETE FROM master_cycletime WHERE id = $1`, id)
	return deleteResult(result, err)
}

func deleteResult(result pgconn.CommandTag, err error) error {
	if err != nil {
		return fmt.Errorf("delete repacking record: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
