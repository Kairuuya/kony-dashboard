# ADR-002: Treat Each Approved Full Export as a Snapshot

- **Status:** Proposed
- **Date:** 2026-11-29

## Context

The data source is a complete Excel export, not an incremental change feed. Re-importing the same workbook must not create duplicate records. A newer workbook can introduce new records, update existing records, or omit records present in the earlier export.

## Decision

Stage each upload, validate it, show a diff preview (plus an optional dashboard preview), and require confirmation that it is the latest complete export. Apply the snapshot transactionally using `Production` as the globally unique business key (`production_code`). Rows not present in the new snapshot are marked absent from the latest snapshot (`present_in_latest_snapshot = false`); they are retained for traceability and are not physically deleted.

Because export/import frequency is low, retain typed normalized snapshot rows per `import_batch_id` in `import_staging_rows` so the dashboard can offer a **Snapshot / File Switcher** (inspecting historical files or unapplied `ready_for_review` previews) and **Snapshot Compare Mode** without breaking the single latest-snapshot source of truth. When a newer batch is applied, older unapplied `ready_for_review` batches are marked `superseded` until their diff is recalculated against the latest snapshot.

## Consequences

- Import operations are auditable, comparable, and repeatable.
- An invalid workbook cannot partially replace the current dataset.
- Users can inspect new, updated, unchanged, missing, and invalid counts—and even preview dashboard charts per file—before applying.
- Stale diffs across concurrent unapplied uploads cannot overwrite newer snapshots silently.
- Stale-export detection is limited until the source provides a trusted export timestamp or ID; explicit operator confirmation is required in the meantime.
