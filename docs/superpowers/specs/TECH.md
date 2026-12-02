---
status: draft
created: 2026-11-29
---

# Production Monitoring — Technical Spec

## Architecture

Use a **modular monolith** deployed as a small set of containers:

- **Web:** React, TypeScript, Vite, Tailwind CSS, shadcn/ui, React Router, TanStack Query, TanStack Table, Apache ECharts, and OpenAPI-generated TypeScript types (`openapi-typescript`).
- **API:** Go 1.27.x, Chi, pgx, SQLC-generated query layer, Goose migrations, and `log/slog`.
- **Import worker:** a separate Go process from the same codebase. It claims queued import jobs from PostgreSQL and processes them in the background.
- **Excel:** Excelize for `.xlsx` parsing and filtered report generation.
- **Database:** managed PostgreSQL 18 (use the latest supported minor release available at deployment in Southeast Asia: `SG`, `MY`, or `ID`).
- **File storage:** private S3-compatible object storage (Southeast Asia region) for original workbooks and generated import artifacts.
- **Edge/deployment:** Cloudflare DNS/WAF/Tunnel in front of a cloud VM or approved container host in Southeast Asia (`SG`/`MY`/`ID`); Docker Compose for the initial application deployment. The database and object storage are managed services, not publicly exposed containers.

The web client and API should share one public origin. Route `/` to the web application and `/api/*` to the API through the reverse proxy. This avoids broad CORS configuration.

## Repository boundaries

- `apps/web`: pages, reusable UI, client-side API calls, charts, tables, and route guards.
- `apps/api/cmd/api`: HTTP API entry point.
- `apps/api/cmd/worker`: background import worker entry point.
- `apps/api/internal/auth`: password authentication, session lifecycle, and RBAC.
- `apps/api/internal/production`: production-order queries and analytics.
- `apps/api/internal/imports`: upload, checksum, Excel parser, validation, staging, diff, and apply workflow.
- `apps/api/internal/storage`: private object-storage adapter.
- `apps/api/internal/platform`: config, database, logging, HTTP middleware.
- `api/openapi.yaml`: HTTP contract consumed by frontend generation/tests.
- `deploy`: Dockerfiles, reverse-proxy configuration, and deployment examples.

## Source workbook contract

The inspected workbook has one worksheet named `Sheet1`, header row 1, and 16,377 data rows (row 2 through row 16,378). It contains these 12 source columns, matched by header name rather than fixed column position:

`Production`, `Item number`, `Text`, `Quantity`, `Status`, `Remain status`, `Pool`, `Work center`, `Production Batch`, `Schedule date`, `ModuleID`, `Item name`.

Required non-empty fields in the inspected export: all fields except `Remain status` and `ModuleID`, which are nullable. All 16,377 rows have a non-empty `Production` value and the current workbook has no duplicate `Production` identifiers. Treat `Production` as the candidate stable business key; verify uniqueness on every import.

Identifiers (`Production`, `Item number`, `Production Batch`) are stored as text. `Quantity` is stored as `NUMERIC(18,3)` even though the current file values are integers. `Schedule date` is converted from Excel date serial / valid date cell to SQL `DATE`, not a timestamp. `Text` and `Item name` remain separate columns because their distinct-value counts differ.

Do not coerce `Quantity` to a physical unit. The unit is not present in the workbook.

## Data model

### `production_orders`

Current normalized record keyed by `production_code` (source `Production`):

- `production_code TEXT PRIMARY KEY`
- `item_number TEXT NOT NULL`
- `text_description TEXT NOT NULL`
- `quantity NUMERIC(18,3) NOT NULL`
- `status TEXT NOT NULL`
- `remain_status TEXT NULL`
- `pool TEXT NOT NULL`
- `work_center_raw TEXT NOT NULL`
- `work_center_key TEXT NOT NULL` — `TRIM(work_center_raw)` preserving case for default grouping.
- `work_center_casefold_key TEXT NOT NULL` — `UPPER(TRIM(work_center_raw))`, used only to flag possible casing variants until the business owner approves canonical merging.
- `production_batch TEXT NOT NULL`
- `schedule_date DATE NOT NULL`
- `module_id TEXT NULL`
- `item_name TEXT NOT NULL`
- `row_hash CHAR(64) NOT NULL`
- `last_seen_import_batch_id UUID NOT NULL`
- `present_in_latest_snapshot BOOLEAN NOT NULL`
- `created_at TIMESTAMPTZ NOT NULL`
- `updated_at TIMESTAMPTZ NOT NULL`

### `import_batches`

One row per upload: UUID, original filename, object-storage key, SHA-256, upload user, optional source-export timestamp, state, source row count, valid/invalid count, new/updated/unchanged/missing counts, error summary, uploaded/processed/applied timestamps, and latest-snapshot confirmation.

States: `uploaded`, `queued`, `validating`, `ready_for_review`, `apply_queued`, `applied`, `rejected`, `superseded`, `failed`, `duplicate_noop`.

### `import_staging_rows`

Stores one parsed row per batch: batch UUID, Excel row number, source production code, typed normalized snapshot columns (`item_number`, `text_description`, `quantity`, `status`, `remain_status`, `pool`, `work_center_raw`, `work_center_key`, `work_center_casefold_key`, `production_batch`, `schedule_date`, `module_id`, `item_name`), raw payload JSONB, deterministic row hash, and row-level validation messages. Unique key: `(import_batch_id, row_number)`, plus indexes on `(import_batch_id, schedule_date)`, `(import_batch_id, status)`, and `(import_batch_id, production_code)` so Dashboard File/Snapshot Switcher & Compare queries run directly in SQL without JSONB extraction overhead. Because export frequency is low, normalized rows per batch are retained for historical file inspection and side-by-side comparison.

### `work_center_aliases`

Optional admin-managed mapping table (`work_center_raw TEXT PRIMARY KEY`, `canonical_work_center_key TEXT NOT NULL`, `updated_by UUID NOT NULL`, `updated_at TIMESTAMPTZ NOT NULL`). Empty by default until the business owner confirms D-04; analytics fall back to `work_center_key` whenever no alias exists.

### `production_order_history`

Append-only audit of `inserted`, `updated`, and `missing_from_snapshot` decisions, including production code, batch ID, before/after JSONB, action, and timestamp. Do not use this table as a substitute for the original uploaded file.

### `users`, `user_identities`, `user_sessions`, `audit_logs`

Users store unique normalized `email`, optional unique `username`, display name, nullable `password_hash` (NULL allowed for Google-only provisioned accounts), `role` (`admin`, `production_manager`, `viewer`), active flag, and timestamps. `user_identities` binds external OAuth identities (`provider`, `provider_subject`, `user_id`, `email`, unique on `(provider, provider_subject)`). Sessions store only a hash of the opaque session token, user ID, expiry, and revocation time. Audit logs store actor, action, resource type/ID, timestamp, and safe metadata (never password/token/OAuth-secret values).

## Full-export import invariants

1. Uploading a workbook creates an `import_batches` record and stores the original file in private object storage.
2. Compute SHA-256 while streaming the upload. An identical previously applied file is a no-op and must not mutate production data.
3. Parse in a background worker. Match required columns by exact header name; column order may vary. Additional columns are ignored with a warning. Missing required headers fail validation.
4. Reject the whole batch if a required field is invalid, a date cannot be parsed, quantity is non-numeric, a `Production` identifier is empty, or a duplicate `Production` identifier appears within the file. Nullable `Remain status` and `ModuleID` remain allowed.
5. Unknown status strings are retained as source values and surfaced as warnings, not silently mapped to a known status.
6. Show a preview with `new`, `updated`, `unchanged`, `missing_from_export`, and `invalid` counts. Applying a snapshot requires zero invalid rows and explicit confirmation that the export is the latest complete export.
7. Apply the snapshot in one database transaction. Serialize snapshot application so only one batch can apply at a time. When a batch succeeds, transition any older `ready_for_review` batches whose diff was computed against a prior snapshot to `superseded` (or require diff recalculation before apply).
8. Upsert by `production_code`. Compare deterministic row hashes to detect unchanged rows. Mark records absent from the new snapshot as `present_in_latest_snapshot = false`; do not physically delete them.
9. Mark every imported row as present in the latest snapshot and update its `last_seen_import_batch_id`.
10. Write history and import counters in the same transaction as the snapshot change. Any failure rolls back all production-order changes.
11. The dashboard defaults to `present_in_latest_snapshot = true` and displays the latest successful import timestamp, while allowing authorized users to switch `snapshotId` to inspect a specific `applied` or `ready_for_review` batch (File 1, File 2) or compare two snapshots.
12. A stale export must not be applied silently. If source-export timestamps are available, reject older snapshots than the latest applied source timestamp. If unavailable, require explicit latest-export confirmation at apply time and show a warning.
13. Bulk staging and history writes use PostgreSQL `COPY` (`pgx.CopyFrom`) to handle 16,000+ rows cleanly within worker timeouts.

## Validation rules

- File extension and content must be valid `.xlsx`; do not trust the filename alone.
- Enforce configurable upload size limit (initial default: 25 MiB).
- Require a worksheet containing the defined header row; initial expected worksheet is `Sheet1`. The implementation may locate the sheet by header signature and report the selected sheet.
- Match header names exactly after trimming surrounding whitespace; do not fuzzy-map unknown headers.
- Validate required text fields, numeric quantity, and valid schedule date.
- Preserve leading zeros and text formatting for identifiers wherever present in the cell value.
- Preserve `Text` and `Item name` independently.
- Preserve raw work-center values. `work_center_key` preserves case for default grouping; `work_center_casefold_key` flags possible case-only variants. Do not merge variants until the business owner confirms aliasing.
- Empty `Remain status` and `ModuleID` are warnings/nullable values, not import failures.
- Show row number and field for every validation error.

## Authentication and authorization

Support **dual authentication** over the same server-side session lifecycle:

1. **Local username/email + password:** Passwords are hashed with Argon2id. Users may log in using either `email` or `username` plus password.
2. **Google OAuth 2.0 / OIDC:** Authorization Code flow with PKCE, `state`, and `nonce` bound to short-lived `HttpOnly; SameSite=Lax` cookies. Verify ID token `iss`, `aud`, `nonce`, and `email_verified = true`. **Strict pre-provisioned allowlist:** only active users already created by an `admin` may sign in via Google (matched by `(google, sub)` in `user_identities`, or first-time auto-link to a matching pre-provisioned active user email; never auto-create arbitrary Google users).

Both login paths issue the same opaque server-side session token (only token hashes stored in PostgreSQL) via `HttpOnly`, `Secure`, `SameSite=Lax` cookies. Apply CSRF protection to state-changing cookie-authenticated routes, rate-limit login attempts, revoke sessions on logout/password reset/deactivation, and never put access tokens or Google OAuth tokens in `localStorage`.

Approved v1 roles (3 roles): `admin`, `production_manager`, `viewer`. Enforce permissions on the backend; frontend route hiding is only a usability aid.

- `admin`: all application functions, user/role provisioning, work-center alias settings, audit logs, and imports.
- `production_manager`: read all production views, snapshot comparisons, reports, upload/preview/apply/download imports.
- `viewer`: read-only dashboard, snapshot switcher/compare, order list/detail/history, analytics, and filtered `.xlsx` report downloads.

*(Note: `supervisor` is merged into `viewer` for v1 because both share read and report-export permissions.)*

## HTTP API contract

All application endpoints are under `/api/v1`. `api/openapi.yaml` is the contract source of truth and generates frontend TypeScript types (`openapi-typescript`). Use JSON except multipart file upload and file-download endpoints.

Required endpoints:

- `GET /health/live` — process liveness.
- `GET /health/ready` — database and required dependency readiness.
- `POST /api/v1/auth/login` — identifier (`username` or `email`) + password.
- `GET /api/v1/auth/google/start` — initiates Google OAuth 2.0 PKCE flow.
- `GET /api/v1/auth/google/callback` — validates callback, verifies pre-provisioned user, issues session cookie.
- `POST /api/v1/auth/logout`
- `GET /api/v1/auth/me`
- `GET /api/v1/dashboard/summary`
- `GET /api/v1/analytics/production-trend`
- `GET /api/v1/analytics/status-distribution`
- `GET /api/v1/analytics/quantity-by-work-center`
- `GET /api/v1/analytics/quantity-by-module`
- `GET /api/v1/analytics/top-items`
- `GET /api/v1/analytics/batch-distribution`
- `GET /api/v1/analytics/snapshot-compare` — side-by-side summary/diff metrics between `baseSnapshotId` and `targetSnapshotId`.
- `GET /api/v1/production-orders`
- `GET /api/v1/production-orders/{productionCode}`
- `GET /api/v1/production-orders/{productionCode}/history` — chronological changes from `production_order_history`.
- `GET /api/v1/work-centers`
- `GET /api/v1/items`
- `GET /api/v1/batches`
- `POST /api/v1/imports` — multipart upload.
- `GET /api/v1/imports`
- `GET /api/v1/imports/{importId}`
- `GET /api/v1/imports/{importId}/file` — streams original uploaded `.xlsx` from private S3 (`admin`, `production_manager`).
- `GET /api/v1/imports/{importId}/preview`
- `POST /api/v1/imports/{importId}/recalculate` — recomputes diff for stale `ready_for_review` or `superseded` batches against the current latest snapshot.
- `POST /api/v1/imports/{importId}/apply`
- `POST /api/v1/imports/{importId}/reject`
- `GET /api/v1/reports/production.xlsx`
- `GET /api/v1/admin/users`, `POST /api/v1/admin/users`, `PATCH /api/v1/admin/users/{userId}`, `POST /api/v1/admin/users/{userId}/reset-password`
- `GET /api/v1/admin/audit-logs`
- `GET /api/v1/admin/work-center-aliases`, `PUT /api/v1/admin/work-center-aliases`

Dashboard and analytics endpoints accept an optional `snapshotId` (UUID of an `applied` or `ready_for_review` import batch) to power the Dashboard Snapshot/File Switcher; when omitted, queries run against `production_orders` (`present_in_latest_snapshot = true`).

List and analytics endpoints use server-side pagination (`page`, `pageSize`, max page size 100), allowlisted sorting, and common filters: `from`, `to`, `status`, `remainStatus`, `workCenter`, `moduleId`, `batch`, `itemNumber`, `production`, `activeOnly` (boolean shortcut excluding `Ended` orders), and `snapshotScope` (`latest` default | `missing` | `all`). Date filters apply to `schedule_date` inclusively. All list responses include pagination metadata.

Errors use a stable shape: `{ "error": { "code": "...", "message": "...", "fields": [] } }`. Do not expose SQL errors, object-storage credentials, internal paths, or stack traces.

## Analytics definitions

- `production_order_count`: count of records in the latest applied snapshot after filters.
- `quantity_sum`: sum of `quantity`; label without a physical unit until confirmed.
- `distinct_item_count`: count of distinct `item_number`.
- `work_center_count`: count of distinct trimmed, case-preserving `work_center_key` (or resolved `canonical_work_center_key` from `work_center_aliases` when configured); expose case-fold-equivalent raw labels as a data-quality diagnostic.
- `status_distribution`: count of source status strings exactly as stored.
- `production_trend`: count and sum grouped by `schedule_date` at day/week/month granularity. Label as schedule-date trend, not actual output over time.
- `quantity_by_work_center`, `quantity_by_module`, `top_items`, and `batch_distribution`: source-field aggregations with the active filters applied.
- **Default dashboard lens:** default to a recent `schedule_date` window (e.g., last 90 days relative to the snapshot's `max(schedule_date)`, with one-click switch to *All Time*) plus an **Open / Active Orders** summary spotlight (`Status != Ended` or `Remain status = Material consumption`) so active orders remain clearly visible alongside the 99.5% `Ended` historical dataset.

Do not calculate OEE or quality/downtime metrics from this schema.

## Frontend information architecture

Sidebar sections:

- Main: Dashboard, Production Orders, Production Analytics, Work Centers, Products & Items, Batch Tracking.
- Reports & Data: Reports, Data Management (Import History and Import New File).
- System: Users, Settings.

Hide or disable routes according to role. Do not show SCADA Monitoring, OEE Monitoring, Alarms, Weighing System, Label Printing, or Recipe Management as active features in this product because their data sources and workflows are absent.

## Security and deployment

- Internet access is through HTTPS only.
- Put Cloudflare or an approved equivalent edge service in front of the origin. Cloudflare Tunnel is preferred when deploying to a VM without publicly exposed origin ports.
- The managed PostgreSQL instance accepts connections only from the application server/network and uses TLS with certificate verification.
- Object storage buckets are private; downloads use short-lived signed URLs or an authenticated streaming endpoint.
- Keep secrets in the hosting provider's secret manager or environment injection, never in Git or frontend bundles.
- Add login rate limiting, request size limits, secure headers, CSRF protection, and structured audit logging.
- Backups must be encrypted and restore-tested. Retention, RPO, and RTO require company approval.
- Do not deploy real production data until IT approves cloud region, data classification, identity ownership, and backup policy.

## Operational targets

Initial sizing proposal only: application VM with 2 vCPU / 4 GiB RAM; managed PostgreSQL and object storage outside the VM. This is a starting point, not a capacity guarantee. Measure with realistic concurrency and workbook growth before production sign-off.

Initial performance target: dashboard and common filtered-list queries should achieve p95 under 2 seconds against the inspected 16,377-row dataset in the approved deployment environment. Record test environment, dataset size, and query filters when reporting this metric.
