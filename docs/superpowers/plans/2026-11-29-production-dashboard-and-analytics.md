# Production Dashboard and Analytics Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `superpowers:subagent-driven-development` (recommended) or `superpowers:executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Deliver the production dashboard, searchable order workspace, work-center/product/batch views, and exportable reports using only validated fields from the latest applied Excel snapshot.

**Architecture:** Add read-only query and analytics modules to the Go API, all filtered and paginated server-side. The React app consumes these APIs through TanStack Query and renders interactive tables and ECharts visualizations. Every analytics query defaults to the latest successfully applied snapshot.

**Tech Stack:** Go 1.27.x, Chi, pgx, SQLC, PostgreSQL 18, React, TypeScript, React Router, TanStack Query, TanStack Table, Apache ECharts, shadcn/ui, Vitest, Playwright.

**Spec:** `docs/superpowers/specs/PRODUCT.md`, `docs/superpowers/specs/TECH.md`, and `docs/reference/source-workbook-profile.md`

## Global Constraints

- Default queries include only `present_in_latest_snapshot = true`.
- Date filters apply to `schedule_date` and are inclusive.
- Use source-faithful labels: quantity has no confirmed physical unit; schedule date is not confirmed as actual production time.
- Preserve source status strings exactly; do not infer that `Reported as finished` equals `Ended`.
- `Text` and `Item name` are separate fields.
- Use server-side pagination with a maximum page size of 100.
- Apply the same filter definitions to dashboard cards, charts, tables, and exports.
- Do not implement OEE, machine availability, performance, quality, yield, downtime, alarms, or real-time machine monitoring.

## Review Focus

- Dashboard totals and filtered table totals must use identical filters and latest-snapshot scope.
- Empty date ranges and no-match filters must render a helpful empty state rather than a misleading zero-filled chart.
- SQL sorting must use an allowlist to prevent injection through sort parameters.
- Large order lists must be paginated server-side; never send all 16,000+ rows to the browser.
- A missing `ModuleID` or `Remain status` must render as an explicit empty/em-dash value, not the string `null`.
- Chart tooltips and axis labels must not invent units.

---

### Task 1: Implement shared production filters and paginated query APIs

**Files:**
- Create: `apps/api/internal/production/filter.go`
- Create: `apps/api/internal/production/filter_test.go`
- Create: `apps/api/internal/production/model.go`
- Create: `apps/api/internal/production/repository.go`
- Create: `apps/api/internal/production/repository_test.go`
- Create: `apps/api/internal/production/handler.go`
- Create: `apps/api/internal/production/handler_test.go`
- Create: `apps/api/db/query/production_orders.sql`
- Modify: `apps/api/internal/platform/httpserver/server.go`
- Modify: `api/openapi.yaml`

**Interfaces:**
- `type SnapshotScope string` (`latest`, `missing`, `all`).
- `type ProductionFilters struct { SnapshotID *uuid.UUID; SnapshotScope SnapshotScope; From *time.Time; To *time.Time; Status *string; RemainStatus *string; WorkCenter *string; ModuleID *string; Batch *string; ItemNumber *string; Production *string; ActiveOnly bool }`.
- `type ListOrdersInput struct { Filters ProductionFilters; Page int; PageSize int; SortBy string; SortDirection string }`.
- `ListProductionOrders(ctx context.Context, input ListOrdersInput) (ProductionOrderPage, error)`.
- `GetProductionOrderHistory(ctx context.Context, productionCode string, page, pageSize int) (OrderHistoryPage, error)`.
- `GET /api/v1/production-orders` returns `data` plus `meta.pagination`.

- [ ] **Step 1: Write filter parser tests**

  Assert valid inclusive date ranges, invalid date formats, `from > to`, unknown sort columns, sort direction allowlist, page-size default 25, and max page size 100.

- [ ] **Step 2: Run filter tests and verify failure**

  Run: `cd apps/api && go test ./internal/production -run TestParseProductionFilters -v`

  Expected: FAIL until the filter parser and validator exist.

- [ ] **Step 3: Implement shared filter parsing**

  Parse the common query string once and pass a typed `ProductionFilters` value to repository methods. Trim work-center search values while preserving case for default grouping. Expose a separate case-fold diagnostic key; do not merge case-only variants until D-04 is approved.

- [ ] **Step 4: Write repository tests against a fixture snapshot**

  Seed records spanning dates, statuses, work centers, module IDs, and items. Assert all filters combine with AND semantics and the date endpoints are inclusive.

- [ ] **Step 5: Implement paginated SQL queries (latest + per-snapshot + history)**

  Filter by `present_in_latest_snapshot = true` by default (or `snapshotScope = missing/all`, or query `import_staging_rows` when `snapshotId` is specified for an `applied` or `ready_for_review` batch). Apply `work_center_aliases` when configured, falling back to `work_center_key`. Use parameterized filters (`batch`, `remainStatus`, `activeOnly`, etc.), allowlisted sort columns, stable secondary sort by `production_code`, and count query for pagination metadata.

- [ ] **Step 6: Implement list, detail, and history handlers**

  Add `GET /api/v1/production-orders`, `GET /api/v1/production-orders/{productionCode}`, and `GET /api/v1/production-orders/{productionCode}/history`. Apply authenticated read permissions to all three roles (`admin`, `production_manager`, `viewer`).

- [ ] **Step 7: Run production API tests**

  Run: `cd apps/api && go test ./internal/production -v`

  Expected: filter, pagination, detail-not-found, and authorization tests pass.

- [ ] **Step 8: Commit production-order read API**

  ```bash
  git add apps/api api/openapi.yaml
  git commit -m "feat: add filtered production order APIs"
  ```

### Task 2: Implement dashboard summary and analytics aggregation APIs

**Files:**
- Create: `apps/api/internal/analytics/model.go`
- Create: `apps/api/internal/analytics/repository.go`
- Create: `apps/api/internal/analytics/repository_test.go`
- Create: `apps/api/internal/analytics/service.go`
- Create: `apps/api/internal/analytics/handler.go`
- Create: `apps/api/internal/analytics/handler_test.go`
- Create: `apps/api/db/query/analytics.sql`
- Modify: `apps/api/internal/platform/httpserver/server.go`
- Modify: `api/openapi.yaml`

**Interfaces:**
- `GetDashboardSummary(ctx context.Context, filters ProductionFilters) (DashboardSummary, error)`.
- `GetProductionTrend(ctx context.Context, filters ProductionFilters, granularity Granularity) ([]TrendPoint, error)`.
- `GetStatusDistribution(ctx context.Context, filters ProductionFilters) ([]CategoryValue, error)`.
- `GetQuantityByWorkCenter(ctx context.Context, filters ProductionFilters, limit int) ([]CategoryValue, error)`.
- `GetQuantityByModule(ctx context.Context, filters ProductionFilters) ([]CategoryValue, error)`.
- `GetTopItems(ctx context.Context, filters ProductionFilters, limit int) ([]TopItem, error)`.
- `GetBatchDistribution(ctx context.Context, filters ProductionFilters) ([]CategoryValue, error)`.
- `CompareSnapshots(ctx context.Context, baseSnapshotID, targetSnapshotID uuid.UUID, filters ProductionFilters) (SnapshotComparison, error)`.

- [ ] **Step 1: Write analytics definition tests**

  Using a known fixture, assert `production_order_count`, sum of numeric `quantity`, distinct `item_number`, distinct trimmed case-preserving work-center key, and exact source status counts. Assert null module IDs are counted separately as missing and not turned into a fake category.

- [ ] **Step 2: Run analytics tests and verify failure**

  Run: `cd apps/api && go test ./internal/analytics -v`

  Expected: FAIL until repository and service methods exist.

- [ ] **Step 3: Implement dashboard summary query**

  Aggregate only the latest snapshot. Return the latest applied import timestamp and schedule-date coverage along with KPIs so the UI can show data freshness and date range.

- [ ] **Step 4: Implement schedule trend and distributions**

  Support `day`, `week`, and `month` granularity for `schedule_date`; group status using exact raw source labels; aggregate quantity by trimmed case-preserving work-center key and module. Include raw work-center label variants in a separate diagnostic result.

- [ ] **Step 5: Implement top items, batch distribution, and snapshot comparison**

  Aggregate by `item_number` and `item_name` without merging `Text`; aggregate batch using text values. Add query limits with a server-side cap of 20. Implement `GET /api/v1/analytics/snapshot-compare` to return side-by-side KPI deltas, status shifts, and work-center deltas between two `import_batch_id` snapshots (supporting `applied` and `ready_for_review` batches).

- [ ] **Step 6: Add endpoint and authorization tests**

  Assert all three read roles (`admin`, `production_manager`, `viewer`) can access analytics, snapshot switcher, and snapshot comparison; unauthenticated requests return `401`; response fields are consistent and carry no invented physical units.

- [ ] **Step 7: Run analytics query tests**

  Run: `cd apps/api && go test ./internal/analytics ./internal/production -v`

  Expected: all aggregation tests pass and dashboard counts reconcile against direct fixture SQL.

- [ ] **Step 8: Commit analytics APIs**

  ```bash
  git add apps/api api/openapi.yaml
  git commit -m "feat: add production dashboard analytics APIs"
  ```

### Task 3: Build dashboard KPI cards and charts

**Files:**
- Create: `apps/web/src/features/dashboard/api.ts`
- Create: `apps/web/src/features/dashboard/types.ts`
- Create: `apps/web/src/features/dashboard/dashboard-page.tsx`
- Create: `apps/web/src/features/dashboard/components/dashboard-filters.tsx`
- Create: `apps/web/src/features/dashboard/components/snapshot-switcher.tsx`
- Create: `apps/web/src/features/dashboard/components/snapshot-compare-panel.tsx`
- Create: `apps/web/src/features/dashboard/components/open-orders-spotlight.tsx`
- Create: `apps/web/src/features/dashboard/components/kpi-grid.tsx`
- Create: `apps/web/src/features/dashboard/components/production-trend-chart.tsx`
- Create: `apps/web/src/features/dashboard/components/status-donut-chart.tsx`
- Create: `apps/web/src/features/dashboard/components/work-center-chart.tsx`
- Create: `apps/web/src/features/dashboard/components/module-chart.tsx`
- Create: `apps/web/src/features/dashboard/*.test.tsx`
- Modify: `apps/web/src/app/router.tsx`

**Interfaces:**
- `DashboardFilters` mirrors the API filters and is shared by cards/charts.
- Every chart receives typed API data and loading/error/empty states; no component computes business metrics independently from raw order arrays.

- [ ] **Step 1: Write dashboard component tests**

  Assert KPI labels are `Production Orders`, `Total Quantity`, `Distinct Items`, and `Work Centers in Dataset`; no `kg`, OEE, availability, reject, or running-time label appears. Assert last import timestamp is visible.

- [ ] **Step 2: Run dashboard tests and verify failure**

  Run: `pnpm --dir apps/web test -- --run`

  Expected: FAIL until dashboard page and cards exist.

- [ ] **Step 3: Implement shared filter state, Snapshot Switcher, and Open Orders lens**

  Filter changes must update all dashboard queries together. Keep filter values (`snapshotId`, `compareWith`, `from`, `to`, `activeOnly`, `status`, `remainStatus`, `workCenter`, `moduleId`, `batch`) in URL search params so the view can be bookmarked and refreshed. Default to a recent date window (e.g., last 90 days relative to snapshot `max(schedule_date)`, with a one-click *All Time* toggle) and include an **Open / Active Orders** spotlight (`Status != Ended` or `Remain status = Material consumption`) plus a **Snapshot / File Switcher** tab bar (Latest Snapshot, specific File 1 / File 2, or Compare Mode).

- [ ] **Step 4: Implement KPI cards, compare view, and source-faithful charts**

  Use ECharts for date trend, status donut, work-center quantity, and module distribution, plus side-by-side comparison cards/charts when Compare Mode is active. Do not hardcode chart data or unit strings. Display `Quantity (unit not supplied)` until D-01 is resolved, and show a clear preview banner when viewing an unapplied `ready_for_review` snapshot.

- [ ] **Step 5: Add loading, error, and empty states**

  Show skeletons while loading, retry action on recoverable errors, and an explicit empty-state message when filters return no rows.

- [ ] **Step 6: Verify dashboard interactions**

  Run: `pnpm --dir apps/web test -- --run && pnpm --dir apps/web lint && pnpm --dir apps/web typecheck && pnpm --dir apps/web build`

  Expected: all checks pass; changing a date/status/work-center filter refreshes every dashboard visualization consistently.

- [ ] **Step 7: Commit dashboard UI**

  ```bash
  git add apps/web
  git commit -m "feat: build production overview dashboard"
  ```

### Task 4: Build production orders, work-center, product, and batch pages

**Files:**
- Create: `apps/web/src/features/production-orders/api.ts`
- Create: `apps/web/src/features/production-orders/orders-page.tsx`
- Create: `apps/web/src/features/production-orders/order-detail-page.tsx`
- Create: `apps/web/src/features/production-orders/components/orders-table.tsx`
- Create: `apps/web/src/features/work-centers/work-centers-page.tsx`
- Create: `apps/web/src/features/items/items-page.tsx`
- Create: `apps/web/src/features/batches/batches-page.tsx`
- Create: `apps/web/src/features/production-orders/*.test.tsx`
- Modify: `apps/web/src/app/router.tsx`
- Modify: `apps/web/src/components/sidebar/navigation-items.ts`

**Interfaces:**
- `ProductionOrderRow` includes the 12 source fields plus import presence metadata only when appropriate.
- Table paging uses server metadata; filters and sort are encoded in URL search params.

- [ ] **Step 1: Write table and detail tests**

  Assert page-size changes call the server with the selected page size; searching by `Production` returns only matching rows; null `ModuleID`/`Remain status` render as an em dash; identifiers retain leading zeros; detail route shows all 12 source columns.

- [ ] **Step 2: Implement server-driven production table**

  Use TanStack Table in manual pagination/sorting/filtering mode. Do not load all records to the browser. Default page size is 25; maximum is 100.

- [ ] **Step 3: Implement order detail and change history page**

  Display the 12 source fields exactly as received, the schedule date, last import context, and a chronological **Change History** timeline sourced from `GET /api/v1/production-orders/{productionCode}/history`. Do not reinterpret status or quantity unit.

- [ ] **Step 4: Implement Work Centers page**

  Show order count and quantity by case-preserving `work_center_key`; show likely case-only duplicates as a data-quality warning, not as a merged work center. Do not claim machine availability or utilization.

- [ ] **Step 5: Implement Products & Items and Batch Tracking pages**

  Products & Items groups by `item_number` with `item_name`; show `Text` as a separate field where relevant. Batch Tracking groups by `Production Batch` and links back to filtered production orders.

- [ ] **Step 6: Verify all pages and sidebar navigation**

  Run: `pnpm --dir apps/web test -- --run && pnpm --dir apps/web lint && pnpm --dir apps/web typecheck && pnpm --dir apps/web build`

  Expected: all page, filter, pagination, and route-guard tests pass.

- [ ] **Step 7: Commit operational data pages**

  ```bash
  git add apps/web
  git commit -m "feat: add production orders and dimension views"
  ```

### Task 5: Implement filtered report export and Data Management summary

**Files:**
- Create: `apps/api/internal/reports/service.go`
- Create: `apps/api/internal/reports/service_test.go`
- Create: `apps/api/internal/reports/handler.go`
- Create: `apps/api/internal/reports/handler_test.go`
- Create: `apps/web/src/features/reports/reports-page.tsx`
- Create: `apps/web/src/features/reports/api.ts`
- Create: `apps/web/src/features/reports/*.test.tsx`
- Modify: `apps/api/internal/platform/httpserver/server.go`
- Modify: `api/openapi.yaml`
- Modify: `apps/web/src/app/router.tsx`

**Interfaces:**
- `BuildProductionWorkbook(ctx context.Context, filters ProductionFilters) (io.ReadCloser, string, error)` returns XLSX stream and filename.
- `GET /api/v1/reports/production.xlsx` uses the same filter parser and latest-snapshot scope as the list API.

- [ ] **Step 1: Write report reconciliation tests**

  Assert the exported workbook contains only rows returned by the same filters in the API; identifiers remain text; `Schedule date` remains a date; `Quantity` is numeric but has no guessed unit label.

- [ ] **Step 2: Implement XLSX report generation**

  Stream rows from the database in bounded batches. Include export timestamp, active filters, and source snapshot import ID in report metadata. Do not include hidden/inactive snapshot rows by default.

- [ ] **Step 3: Implement report endpoint authorization and limits**

  Allow all authenticated read roles to export, enforce a configurable maximum row count, and return a clear error if a report exceeds the limit. Do not create unbounded in-memory workbook copies.

- [ ] **Step 4: Implement Reports page**

  Reuse dashboard/order filters, show the current filter summary, and download the generated XLSX. Display the unit disclaimer until confirmed.

- [ ] **Step 5: Add Data Management links and latest snapshot status**

  Link to Import New File and Import History from Data Management. Display latest successful import, row count, and schedule-date coverage from API metadata.

- [ ] **Step 6: Run report and end-to-end tests**

  Run: `cd apps/api && go test ./internal/reports ./internal/production ./internal/analytics -v && cd ../web && pnpm test -- --run`

  Expected: report content reconciles with list filters and all UI tests pass.

- [ ] **Step 7: Commit reports and final navigation**

  ```bash
  git add apps/api apps/web api/openapi.yaml
  git commit -m "feat: add filtered production reports"
  ```

## Plan self-review

- [ ] Product and technical spec capabilities are covered by Tasks 1–5.
- [ ] Analytics labels are constrained to the actual source fields and business definitions.
- [ ] No OEE, live machine, alarm, quality/reject, or downtime values are calculated.
- [ ] Filter semantics are shared by dashboard, tables, detail navigation, and report export.
- [ ] All queries are server-side, paginated where appropriate, and tested against known fixture data.
