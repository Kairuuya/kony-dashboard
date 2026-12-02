# Excel Import and Snapshot Synchronization Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `superpowers:subagent-driven-development` (recommended) or `superpowers:executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Securely import the factory's full `.xlsx` export, validate and preview changes, then atomically synchronize the latest production-order snapshot without duplicates or destructive deletion.

**Architecture:** The API stores the original workbook in private object storage and enqueues an import batch in PostgreSQL. A separate Go worker parses the workbook, stages normalized rows, calculates a diff, and waits for an authorized user to apply the batch. Applying a snapshot is serialized and transactional.

**Tech Stack:** Go 1.27.x, Chi, pgx, SQLC, Goose, Excelize, PostgreSQL 18, S3-compatible object storage, React, TypeScript, TanStack Query, React Hook Form, Zod.

**Spec:** `docs/superpowers/specs/TECH.md`, `docs/superpowers/specs/PRODUCT.md`, and `docs/reference/source-workbook-profile.md`

## Global Constraints

- The uploaded file is a **full export**, not an incremental feed.
- Candidate business key: `Production`; the supplied workbook has 16,377 non-empty unique values, but every future import must be checked again.
- The initial workbook has 12 source headers in worksheet `Sheet1`; match by header name, not column position.
- `Remain status` and `ModuleID` are nullable; preserve their blanks as SQL `NULL`.
- `Production`, `Item number`, and `Production Batch` are text identifiers. Do not cast them to numeric types.
- Preserve `Text` and `Item name` as separate source fields.
- Store `Quantity` as numeric without a physical unit label.
- Convert `Schedule date` to SQL `DATE`; do not infer a time of day.
- A failed/invalid batch cannot partially mutate the current production snapshot.
- Missing records are marked absent from the latest snapshot, not hard-deleted.
- Original workbooks are stored in private object storage; the browser never receives storage credentials.
- An authorized user must confirm that the file is the latest complete export before applying it.

## Review Focus

- Duplicate `Production` identifiers within one workbook must reject the batch.
- Re-importing an identical file must be a no-op.
- A workbook with reordered columns must still parse; missing required headers must fail clearly.
- Blank nullable fields must not become the literal string `"<nil>"` or cause rejection.
- A failure during snapshot application must roll back all row mutations and history writes.
- Two users attempting to apply different batches concurrently must not create mixed snapshots.

---

### Task 1: Define import schema and persistent batch/staging tables

**Files:**
- Create: `apps/api/db/migrations/00004_create_import_batches.sql`
- Create: `apps/api/db/migrations/00005_create_import_staging_rows.sql`
- Create: `apps/api/db/migrations/00006_create_production_orders.sql`
- Create: `apps/api/db/migrations/00007_create_production_order_history.sql`
- Create: `apps/api/db/query/imports.sql`
- Create: `apps/api/db/query/production_orders.sql`
- Modify: `apps/api/sqlc.yaml`

**Interfaces:**
- `ImportBatchID` is a UUID.
- `ImportStatus` values: `uploaded`, `queued`, `validating`, `ready_for_review`, `apply_queued`, `applied`, `rejected`, `superseded`, `failed`, `duplicate_noop`.
- `ImportBatch` exposes batch ID, original filename, uploaded by/at, state, row counts, diff counts, warning/error summary, and applied timestamp.
- `ProductionOrder` maps the 12 source columns plus row hash, last-seen import ID, latest-snapshot presence, and audit timestamps.

- [ ] **Step 1: Write migration-level schema assertions**

  Add a test that applies migrations to an empty PostgreSQL database and asserts the primary key/unique constraints, nullable columns, numeric quantity type, date type, `present_in_latest_snapshot` column, and typed snapshot columns/indexes on `import_staging_rows` exist.

- [ ] **Step 2: Run the migration test and verify failure**

  Run: `cd apps/api && go test ./internal/platform/database -run TestMigrations_ProductionImportSchema -v`

  Expected: FAIL until the import and production migrations exist.

- [ ] **Step 3: Create the import batch and staging migrations**

  Add `import_batches`, `import_staging_rows`, `production_orders`, and `production_order_history`. Enforce `(import_batch_id, row_number)` uniqueness and `production_orders.production_code` primary key. Store typed normalized snapshot columns (`item_number`, `text_description`, `quantity`, `status`, `remain_status`, `pool`, `work_center_raw`, `work_center_key`, `work_center_casefold_key`, `production_batch`, `schedule_date`, `module_id`, `item_name`) on `import_staging_rows` alongside `raw_payload` JSONB, and add indexes on `(import_batch_id, schedule_date)`, `(import_batch_id, status)`, and `(import_batch_id, production_code)` to serve per-file Dashboard queries efficiently. Use JSONB for before/after history snapshots in `production_order_history`.

- [ ] **Step 4: Add SQLC query definitions**

  Add queries to create/get/list batches, transition batch states, insert staging rows, query staged rows, and read the latest applied snapshot metadata.

- [ ] **Step 5: Run migrations and generated query compilation**

  Run: `make db-up && cd apps/api && sqlc generate && go test ./internal/platform/database ./...`

  Expected: all migrations apply, SQLC generation succeeds, and tests compile.

- [ ] **Step 6: Commit import persistence schema**

  ```bash
  git add apps/api/db apps/api/sqlc.yaml
  git commit -m "feat: add production import and snapshot schema"
  ```

### Task 2: Implement secure workbook parsing and deterministic validation

**Files:**
- Create: `apps/api/internal/imports/source_columns.go`
- Create: `apps/api/internal/imports/source_columns_test.go`
- Create: `apps/api/internal/imports/parser.go`
- Create: `apps/api/internal/imports/parser_test.go`
- Create: `apps/api/internal/imports/normalize.go`
- Create: `apps/api/internal/imports/normalize_test.go`
- Create: `apps/api/internal/imports/validate.go`
- Create: `apps/api/internal/imports/validate_test.go`
- Create: `apps/api/internal/imports/testdata/valid-minimal.xlsx`
- Create: `apps/api/internal/imports/testdata/reordered-columns.xlsx`
- Create: `apps/api/internal/imports/testdata/duplicate-production.xlsx`
- Create: `apps/api/internal/imports/testdata/missing-header.xlsx`

**Interfaces:**
- `type SourceRow struct` contains the 12 source columns with pointers for nullable `RemainStatus` and `ModuleID`.
- `type ValidationIssue struct { RowNumber int; Field string; Code string; Message string; Severity Severity }`.
- `type ValidationReport struct { TotalRows int; ValidRows int; InvalidRows int; Warnings []ValidationIssue; Errors []ValidationIssue }`.
- `ParseWorkbook(ctx context.Context, r io.Reader) (ParsedWorkbook, error)` parses the sheet and header map.
- `ValidateWorkbook(parsed ParsedWorkbook) (NormalizedWorkbook, ValidationReport)` validates all rows and computes normalized values and row hashes.

- [ ] **Step 1: Write parser tests using minimal generated XLSX fixtures**

  Assert the valid fixture returns the expected source values; the reordered-column fixture maps values by header; a missing required header reports the exact header name; duplicate `Production` reports both source row numbers.

- [ ] **Step 2: Run parser tests and verify failure**

  Run: `cd apps/api && go test ./internal/imports -run 'TestParseWorkbook|TestValidateWorkbook' -v`

  Expected: FAIL until parser and validator exist.

- [ ] **Step 3: Implement header mapping**

  Require these exact headers after trimming outer whitespace: `Production`, `Item number`, `Text`, `Quantity`, `Status`, `Remain status`, `Pool`, `Work center`, `Production Batch`, `Schedule date`, `ModuleID`, `Item name`. Column order may vary. Unknown extra columns produce warnings and are ignored.

- [ ] **Step 4: Implement typed cell normalization**

  Preserve identifier fields as strings; parse quantity as decimal numeric; convert Excel serial/date cells to calendar date; map empty nullable cells to nil. Preserve `Text` and `Item name` separately. Build `work_center_key` as `strings.TrimSpace(work_center_raw)` and `work_center_casefold_key` as `strings.ToUpper(strings.TrimSpace(work_center_raw))`; retain raw value and do not merge case variants by default.

- [ ] **Step 5: Implement validation and row hashing**

  Reject missing required values, invalid dates, non-numeric quantities, empty production keys, and duplicate production keys. Retain unknown status values with warnings. Compute SHA-256 row hash from a documented stable ordering of normalized source columns, using canonical date and decimal representations.

- [ ] **Step 6: Verify edge cases**

  Run: `cd apps/api && go test ./internal/imports -v`

  Expected: tests cover reordered columns, nullable fields, leading-zero identifiers, duplicate key, invalid date, non-numeric quantity, unknown status, extra columns, and case-only work-center variants.

- [ ] **Step 7: Commit parser and validation**

  ```bash
  git add apps/api/internal/imports
  git commit -m "feat: parse and validate production xlsx exports"
  ```

### Task 3: Implement object storage, checksum, and import creation endpoint

**Files:**
- Create: `apps/api/internal/storage/object_store.go`
- Create: `apps/api/internal/storage/s3_store.go`
- Create: `apps/api/internal/storage/s3_store_test.go`
- Create: `apps/api/internal/imports/service.go`
- Create: `apps/api/internal/imports/service_test.go`
- Create: `apps/api/internal/imports/handler.go`
- Create: `apps/api/internal/imports/handler_test.go`
- Modify: `apps/api/internal/platform/config/config.go`
- Modify: `apps/api/internal/platform/httpserver/server.go`
- Modify: `apps/api/db/query/imports.sql`

**Interfaces:**
- `type ObjectStore interface { Put(ctx context.Context, key string, body io.Reader, size int64, contentType string) error; Get(ctx context.Context, key string) (io.ReadCloser, error); Delete(ctx context.Context, key string) error }`.
- `type CreateImportInput struct { Filename string; ContentType string; Body io.Reader; UploadedBy uuid.UUID; SourceExportedAt *time.Time; LatestExportConfirmed bool }`.
- `type ImportService interface { Create(ctx context.Context, input CreateImportInput) (ImportBatch, error); Get(ctx context.Context, id uuid.UUID) (ImportBatch, error); List(ctx context.Context, page, pageSize int) (ImportBatchPage, error) }`.

- [ ] **Step 1: Write object-store and upload tests**

  Assert an uploaded file is stored under an opaque generated object key, the original filename is retained only as metadata, file size above 25 MiB is rejected, and invalid file content is not accepted solely because its name ends in `.xlsx`.

- [ ] **Step 2: Implement S3-compatible private object storage**

  Use AWS SDK for Go v2 with configurable endpoint, region, bucket, and credentials. Never expose storage credentials to the browser. Add tests against an S3-compatible test service or a fake `ObjectStore`.

- [ ] **Step 3: Implement streaming SHA-256 and batch creation**

  Compute SHA-256 while streaming to storage. Check for a previously applied identical checksum; return a `duplicate_noop` result linked to the existing batch instead of creating new production mutations. Create an import batch and queue state only after the object is stored successfully; clean up the object if database creation fails.

- [ ] **Step 4: Write endpoint tests**

  Assert `POST /api/v1/imports` accepts multipart `file`, rejects missing/oversized files and unauthorized roles, stores the upload, and returns `202` with batch ID and `queued` state.

- [ ] **Step 5: Implement import create/list/get/download handlers**

  Protect upload and original-file download with `admin` and `production_manager` roles. Add `GET /api/v1/imports`, `GET /api/v1/imports/{importId}`, and `GET /api/v1/imports/{importId}/file` (streams the original `.xlsx` from private S3 with safe `Content-Disposition` filename sanitization, never exposing object-storage credentials). Use server-side pagination and access checks.

- [ ] **Step 6: Verify API integration**

  Run: `cd apps/api && go test ./internal/storage ./internal/imports -v`

  Expected: upload lifecycle tests pass, including storage failure cleanup and checksum duplicate no-op.

- [ ] **Step 7: Commit upload and storage support**

  ```bash
  git add apps/api
  git commit -m "feat: add secure production workbook uploads"
  ```

### Task 4: Build the background worker and staging workflow

**Files:**
- Create: `apps/api/cmd/worker/main.go`
- Create: `apps/api/internal/imports/worker.go`
- Create: `apps/api/internal/imports/worker_test.go`
- Create: `apps/api/internal/imports/repository.go`
- Create: `apps/api/internal/imports/repository_test.go`
- Modify: `apps/api/internal/platform/config/config.go`
- Modify: `deploy/compose.yaml`
- Modify: `deploy/README.md`

**Interfaces:**
- `type Worker interface { Run(ctx context.Context) error }`.
- `ClaimNextImport(ctx context.Context) (ImportBatch, bool, error)` claims one eligible batch using `FOR UPDATE SKIP LOCKED` and a bounded lease.
- `ProcessImport(ctx context.Context, batchID uuid.UUID) error` downloads, parses, validates, and stages one workbook.

- [ ] **Step 1: Write worker state-transition tests**

  Assert a queued batch transitions through `validating` to `ready_for_review` when valid; invalid workbook transitions to `failed` with row/field error summary; worker crash/expired lease allows safe retry without duplicate staging rows.

- [ ] **Step 2: Implement atomic job claiming**

  Use PostgreSQL row locking (`FOR UPDATE SKIP LOCKED`) to claim one batch at a time. Record worker lease and attempt count. Make staging inserts idempotent by batch/row unique key.

- [ ] **Step 3: Implement parse, validate, and stage via PostgreSQL COPY**

  Download the private object, call `ParseWorkbook`, call `ValidateWorkbook`, bulk insert typed staged rows using `pgx.CopyFrom` (into a temp/staging batch or conflict-safe transaction so 16k+ rows load rapidly), then compute diff counts against the latest applied snapshot. Do not apply production data in this worker stage.

- [ ] **Step 4: Implement diff calculation**

  For each valid staged `Production` key classify `new`, `updated`, or `unchanged` using row hash. Count existing latest-snapshot records absent from staging as `missing_from_export`. Any invalid rows prevent applying the entire batch.

- [ ] **Step 5: Add worker process health and graceful shutdown**

  Use `signal.NotifyContext`, bounded DB operations, retry with backoff, and structured logs containing batch IDs but no workbook row secrets or credentials.

- [ ] **Step 6: Run worker integration tests**

  Run: `cd apps/api && go test ./internal/imports ./cmd/worker -v`

  Expected: valid, invalid, duplicate, retry, and lease-expiry tests pass.

- [ ] **Step 7: Add worker container to Compose**

  Run: `docker compose -f deploy/compose.yaml config`

  Expected: worker has the same configuration and storage permissions as API but no public port.

- [ ] **Step 8: Commit background import processing**

  ```bash
  git add apps/api deploy
  git commit -m "feat: process production imports in background worker"
  ```

### Task 5: Add import preview, approval, and import-history UI

**Files:**
- Create: `apps/api/internal/imports/preview.go`
- Create: `apps/api/internal/imports/preview_test.go`
- Create: `apps/api/internal/imports/handler_preview.go`
- Create: `apps/web/src/features/imports/types.ts`
- Create: `apps/web/src/features/imports/api.ts`
- Create: `apps/web/src/features/imports/import-page.tsx`
- Create: `apps/web/src/features/imports/import-preview-page.tsx`
- Create: `apps/web/src/features/imports/import-history-page.tsx`
- Create: `apps/web/src/features/imports/components/import-dropzone.tsx`
- Create: `apps/web/src/features/imports/components/import-diff-summary.tsx`
- Create: `apps/web/src/features/imports/*.test.tsx`
- Modify: `apps/web/src/app/router.tsx`

**Interfaces:**
- `ImportPreview` returns batch metadata, `totalRows`, `validRows`, `invalidRows`, `newRows`, `updatedRows`, `unchangedRows`, `missingRows`, `warnings`, and `errors`.
- `GET /api/v1/imports/{importId}/preview` returns the saved preview summary.
- `POST /api/v1/imports/{importId}/recalculate` recomputes diff counts for stale/superseded batches against the current latest snapshot.
- `POST /api/v1/imports/{importId}/reject` records an authorized rejection and reason.

- [ ] **Step 1: Write preview API tests**

  Assert preview is unavailable before validation completes, counts reconcile to staged/current rows, invalid rows block apply, and only authorized roles can view or reject a batch.

- [ ] **Step 2: Implement preview repository and handler**

  Build a stable preview DTO. Return row-level errors with Excel row number and field; paginate detailed errors rather than returning an unbounded payload.

- [ ] **Step 3: Write import UI tests**

  Assert the page accepts `.xlsx`, displays upload state, shows new/updated/unchanged/missing/invalid totals, requires an explicit checkbox confirming latest complete export before enabling Apply, and displays the latest successful import date.

- [ ] **Step 4: Implement upload and import-history pages**

  Use React Hook Form and Zod for client-side input checks; server-side validation remains authoritative. Poll import status with bounded intervals while a batch is `queued`, `validating`, or `apply_queued`.

- [ ] **Step 5: Implement import preview, dashboard-preview link, and reject flow**

  Display filename, uploader, upload time, row counts, warnings, and validation errors. Include a **"Download Original (.xlsx)"** button and a **"Preview on Dashboard"** link (`/dashboard?snapshotId={importId}`) for `ready_for_review` batches, plus a **"Recalculate Diff"** action if the batch became `superseded`. Require a reason when rejecting a batch. Never expose the private object-storage key.

- [ ] **Step 6: Verify web and API tests**

  Run: `pnpm --dir apps/web test -- --run && pnpm --dir apps/web lint && pnpm --dir apps/web typecheck && cd apps/api && go test ./internal/imports -v`

  Expected: import workflow tests pass for authorized and unauthorized roles.

- [ ] **Step 7: Commit import user experience**

  ```bash
  git add apps/web apps/api
  git commit -m "feat: add import preview and history screens"
  ```

### Task 6: Implement transactional snapshot apply and full-export reconciliation

**Files:**
- Create: `apps/api/internal/imports/apply.go`
- Create: `apps/api/internal/imports/apply_test.go`
- Create: `apps/api/internal/imports/apply_repository.go`
- Create: `apps/api/db/query/snapshot_apply.sql`
- Modify: `apps/api/internal/imports/worker.go`
- Modify: `apps/api/internal/imports/handler_preview.go`
- Modify: `apps/api/db/migrations/00008_add_snapshot_metadata.sql`

**Interfaces:**
- `ApplySnapshot(ctx context.Context, batchID uuid.UUID, actorID uuid.UUID) (ApplyResult, error)`.
- `ApplyResult` returns inserted, updated, unchanged, marked-missing counts and latest import timestamp.
- `POST /api/v1/imports/{importId}/apply` requires `admin` or `production_manager`, a valid preview, zero invalid rows, and explicit latest-export confirmation.

- [ ] **Step 1: Write transaction rollback and idempotency tests**

  Starting from a fixture snapshot, assert new rows insert, changed rows update, unchanged rows keep their `updated_at`, missing rows are soft-marked, and repeated apply of the same batch is a no-op. Inject a failure between the upsert and history write and assert the entire transaction rolls back.

- [ ] **Step 2: Implement a serialized transactional apply with supersede handling**

  Acquire a transaction-scoped PostgreSQL advisory lock for snapshot application. Revalidate batch state (`ready_for_review` and not `superseded`) and diff preconditions inside the transaction. Update presence flags, upsert `production_orders`, mark any older `ready_for_review` batches as `superseded`, and commit atomically.

- [ ] **Step 3: Write append-only change history**

  Write `inserted`, `updated`, and `missing_from_snapshot` entries in bulk (`pgx.CopyFrom` or batch copy) within the same transaction. Store before/after payloads for updates and source-missing transitions. Never physically delete a production order as an import side effect.

- [ ] **Step 4: Implement apply request and worker handling**

  The API moves the batch to `apply_queued`; the worker performs `ApplySnapshot`. The API returns `202`; the UI observes the final state. Replaying the request must not schedule duplicate mutations.

- [ ] **Step 5: Add stale snapshot safeguards**

  If a trusted `source_exported_at` is provided, reject a timestamp older than the latest applied source timestamp. If no trusted source timestamp exists, require the operator confirmation and record the actor/confirmation in the batch audit trail.

- [ ] **Step 6: Verify complete integration flow**

  Run: `cd apps/api && go test ./internal/imports -run 'TestApplySnapshot|TestImport' -v`

  Expected: import full-export fixture, apply, then assert DB rows and counters match the fixture; all rollback/idempotency tests pass.

- [ ] **Step 7: Commit snapshot synchronization**

  ```bash
  git add apps/api
  git commit -m "feat: apply full production snapshots transactionally"
  ```

## Plan self-review

- [ ] The supplied workbook's 12 headers are all mapped; nullable and text fields are handled exactly as defined in the spec.
- [ ] `Production` uniqueness is revalidated on every file, not assumed from the sample.
- [ ] Identical-file no-op, changed-row diff, missing-row soft marking, and transaction rollback are tested.
- [ ] The UI cannot apply invalid batches and must record explicit latest-export confirmation.
- [ ] Original workbooks remain private and traceable to their import batch.
