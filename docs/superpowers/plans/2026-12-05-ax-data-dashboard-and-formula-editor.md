# AX Data Modular Engine, 13-Item Dashboard & Dual-Mode Formula Editor Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a modular Go calculation engine replicating `ax_data` and `dashboard` formulas from `Project KONY Dashboard - UAT 02.xlsm`, upgrade `apps/web` with the 13-item operational dashboard, and add a dual-mode human-readable "Edit Rumus" sidebar tab with snippet support and validate-first workflow.

**Architecture:** `apps/api` parses multi-sheet `.xlsm` workbooks into snapshot-scoped tables, evaluates row-level `ax_data` metrics and period aggregations through single-responsibility Go engine modules (`work_center`, `packaging`, `loading`, `aggregator`), and resolves configurable rules from `internal/formulas` (supporting both Structured Parameter Builder and a sandboxed DSL AST evaluator). `apps/web` consumes typed OpenAPI endpoints to render the 13 dashboard components and the Formula Editor tab.

**Tech Stack:** Go (`excelize/v2`, `sqlc`, `pgx`), PostgreSQL, React 19, TypeScript, TanStack Query & Table, ECharts, Tailwind CSS, Vitest.

---

## File Structure Map

### `apps/api/`
- Create: `apps/api/db/migrations/000X_ax_engine_and_formulas.sql` — tables for `snapshot_master_work_centers`, `snapshot_master_activities`, `snapshot_master_loading_rules`, `snapshot_master_pouring`, `snapshot_production_overrides`, `snapshot_production_actuals`, `snapshot_working_hours`, `snapshot_daily_activities`, `snapshot_additional_schedules`, and `formula_rules`.
- Modify: `apps/api/internal/imports/parser.go` — add `ParseMultiSheetWorkbook` extracting `raw_ax` + master & input sheets.
- Create: `apps/api/internal/analytics/engine/types.go` — domain structs (`AxRowInput`, `AxRowResult`, `RowValidationIssue`, `DashboardPeriodMetrics`).
- Create: `apps/api/internal/analytics/engine/work_center.go` — `ResolveWorkCenter` (`MachineType`, `PairingWorkCenter`).
- Create: `apps/api/internal/analytics/engine/packaging.go` — `ResolvePackagingType` (including `KONY-96` + `CH-113/PS-2415` -> `DRUM 170 KG` and `UNMAPPED` error).
- Create: `apps/api/internal/analytics/engine/loading.go` — `ComputePackingLoading`, `ComputePrepareLoading`, `ComputeProductionLoading`, `ComputePouringLoading`, `ComputeSprayLoading` with structured error codes (`MISSING CT`, `MISSING MP`, `CHECK MASTER`, `CHECK OVERRIDE`, `DUPLICATE`, `CHECK INPUT`).
- Create: `apps/api/internal/analytics/engine/aggregator.go` — `ComputeDashboardMetrics(startDate, endDate, ...)` for all 13 dashboard items.
- Create: `apps/api/internal/formulas/ast.go` — DSL lexer, parser, and sandboxed evaluator (`IF`, `AND`, `OR`, `NOT`, `ISNUMBER`, `COALESCE`, `ROUND`, arithmetic, comparisons).
- Create: `apps/api/internal/formulas/service.go` — `ValidateFormula`, `ListFormulas`, `UpdateFormula`, `ResetFormula` (persisting `mode`: `structured` | `dsl`).
- Create: `apps/api/internal/formulas/handler.go` — `GET /api/v1/formulas`, `POST /api/v1/formulas/validate`, `PUT /api/v1/formulas/:key`.
- Modify: `apps/api/internal/analytics/handler.go` — add `GET /api/v1/analytics/ax-dashboard?startDate=...&endDate=...`.

### `apps/web/`
- Modify: `apps/web/src/components/sidebar/navigation-items.ts` & `apps/web/src/app/router.tsx` — add `Edit Rumus` (`/formulas`) sidebar tab.
- Modify: `apps/web/src/features/dashboard/dashboard-page.tsx` — render the 13 dashboard components.
- Create: `apps/web/src/features/dashboard/components/date-range-validator.tsx` — Start/End date picker with `SELECT DATE` / `INVALID DATE RANGE` / `NO DATA` / `VALID PERIOD` feedback.
- Create: `apps/web/src/features/dashboard/components/loading-breakdown-chart.tsx` — 8-category horizontal bar chart.
- Create: `apps/web/src/features/dashboard/components/loading-donut-chart.tsx` — Donut chart (`Loading Hours`, `Remaining Capacity`, `Overload`).
- Create: `apps/web/src/features/dashboard/components/trend-charts.tsx` — `Productivity Index Trend` & `Loss Trend`.
- Create: `apps/web/src/features/dashboard/components/machine-performance-table.tsx` — `Machine Performance Analyst` table.
- Create: `apps/web/src/features/dashboard/components/data-completeness-panel.tsx` — `Data Completeness & Validation` cards + unresolved records modal.
- Create: `apps/web/src/features/formulas/formulas-page.tsx` — Dual-mode Formula Editor (`Structured Builder` default + `DSL Editor` with clickable snippets and validate-first button).

---

## Task 1: Database Migration for Multi-Sheet Data & `formula_rules`

**Files:**
- Create: `apps/api/db/migrations/000X_ax_engine_and_formulas.sql` (check latest migration number first)

- [ ] **Step 1: Check existing migrations in `apps/api/db/migrations/`**
  Run: `Get-ChildItem kony-dashboard/apps/api/db/migrations`
- [ ] **Step 2: Write migration SQL**
  Create snapshot-scoped tables for master sheets (`snapshot_master_work_centers`, `snapshot_master_activities`, `snapshot_master_loading_rules`, `snapshot_master_pouring`), input sheets (`snapshot_production_overrides`, `snapshot_production_actuals`, `snapshot_working_hours`, `snapshot_daily_activities`, `snapshot_additional_schedules`), and `formula_rules` (`rule_key PRIMARY KEY`, `label`, `description`, `active_mode`, `structured_config JSONB`, `dsl_expression TEXT`, `updated_by`, `updated_at`).
- [ ] **Step 3: Seed default `formula_rules`**
  Insert default rows for `packing_loading_hours`, `prepare_loading_hours`, `production_loading_hours`, `pouring_loading_hours`, `spray_loading_hours`, `whe_percent`, `productivity_index`, `production_achievement`.

---

## Task 2: Multi-Sheet `.xlsm` Parser (`apps/api/internal/imports`)

**Files:**
- Modify: `apps/api/internal/imports/parser.go`
- Test: `apps/api/internal/imports/parser_test.go`

- [ ] **Step 1: Write failing test `TestParseMultiSheetWorkbook`**
  Verify `ParseMultiSheetWorkbook` extracts `raw_ax`, `master_work_center`, `master_activity`, `master_loading_rule`, `master_pouring`, `production_override_input`, `production_actual_input`, `working_hours_input`, `daily_activity`, `daily_activity_input`, and `schedule_additional_input`.
- [ ] **Step 2: Run test to verify it fails**
  Run: `go test ./internal/imports/... -run TestParseMultiSheetWorkbook`
- [ ] **Step 3: Implement `ParseMultiSheetWorkbook` in `parser.go`**
  Reuse header-normalization helpers and guard against missing optional sheets with explicit warnings.
- [ ] **Step 4: Run test to verify it passes**
  Run: `go test ./internal/imports/...`

---

## Task 3: Modular Calculation Engine (`apps/api/internal/analytics/engine`)

**Files:**
- Create: `apps/api/internal/analytics/engine/types.go`
- Create: `apps/api/internal/analytics/engine/work_center.go`
- Create: `apps/api/internal/analytics/engine/packaging.go`
- Create: `apps/api/internal/analytics/engine/loading.go`
- Create: `apps/api/internal/analytics/engine/aggregator.go`
- Test: `apps/api/internal/analytics/engine/engine_test.go`

- [ ] **Step 1: Write failing unit tests for each module**
  - `TestResolveWorkCenter`: `SBA-31` -> `PROSES` paired with `SBA-70`; unknown -> empty + validation issue.
  - `TestResolvePackagingType`: `KONY-96` + `CH-113/PS-2415` -> `DRUM 170 KG`; `CH-50 Drum 200 Kg` -> `DRUM 200 KG`; unknown -> `UNMAPPED` issue.
  - `TestComputeLoadingHours`: Packing, Prepare, Production (with override `STANDARD` / `READY` / `DUPLICATE`), Pouring (Sak & Drum, `REFILL` = 0), Spray, and error states (`MISSING CT`, `MISSING MP`, `CHECK MASTER`, `CHECK INPUT`).
  - `TestComputeDashboardMetrics`: Date validation (`SELECT DATE`, `INVALID DATE RANGE`, `NO DATA`, `VALID PERIOD`), WHE %, Productivity Index, Loss %, Achievement %, 8-category breakdown, Donut (`utilized`, `remaining`, `overload`), Trends, Machine Performance Analyst, Data Completeness.
- [ ] **Step 2: Run tests to verify failure**
  Run: `go test ./internal/analytics/engine/...`
- [ ] **Step 3: Implement `types.go`, `work_center.go`, `packaging.go`, `loading.go`, `aggregator.go`**
  Keep each module focused, pure, and free of DB dependencies.
- [ ] **Step 4: Run tests to verify pass**
  Run: `go test ./internal/analytics/engine/... -v`

---

## Task 4: Dual-Mode Formula Registry & Sandboxed DSL Evaluator (`apps/api/internal/formulas`)

**Files:**
- Create: `apps/api/internal/formulas/ast.go`
- Create: `apps/api/internal/formulas/service.go`
- Create: `apps/api/internal/formulas/handler.go`
- Test: `apps/api/internal/formulas/ast_test.go`

- [ ] **Step 1: Write failing tests for DSL parser & evaluator**
  Test valid expressions (`IF(@machine_type <> "PACKING", 0, @quantity * @packing_ct * @packing_mp / 3600)`), `AND`, `OR`, `ISNUMBER`, `COALESCE`, `ROUND`, division-by-zero safety, and rejection of unknown variables/syntax errors.
- [ ] **Step 2: Run tests to verify failure**
  Run: `go test ./internal/formulas/...`
- [ ] **Step 3: Implement `ast.go`, `service.go`, and `handler.go`**
  Expose `GET /api/v1/formulas`, `POST /api/v1/formulas/validate` (validate-first with dry-run sample output), and `PUT /api/v1/formulas/:key`.
- [ ] **Step 4: Run tests to verify pass**
  Run: `go test ./internal/formulas/... -v`

---

## Task 5: Wire Dashboard API Endpoint & OpenAPI Types

**Files:**
- Modify: `apps/api/internal/analytics/handler.go`
- Modify: `apps/api/internal/platform/httpserver/server.go`
- Modify: `api/openapi.yaml`

- [ ] **Step 1: Add `GET /api/v1/analytics/ax-dashboard` handler**
  Accept `startDate`, `endDate`, and optional `snapshotId`; run `engine.ComputeDashboardMetrics` using active `formula_rules`.
- [ ] **Step 2: Update `api/openapi.yaml` and regenerate frontend types**
  Run: `pnpm --dir kony-dashboard run gen:api`

---

## Task 6: 13-Item Dashboard UI (`apps/web/src/features/dashboard`)

**Files:**
- Modify: `apps/web/src/features/dashboard/dashboard-page.tsx`
- Create: `apps/web/src/features/dashboard/components/date-range-validator.tsx`
- Create: `apps/web/src/features/dashboard/components/loading-breakdown-chart.tsx`
- Create: `apps/web/src/features/dashboard/components/loading-donut-chart.tsx`
- Create: `apps/web/src/features/dashboard/components/trend-charts.tsx`
- Create: `apps/web/src/features/dashboard/components/machine-performance-table.tsx`
- Create: `apps/web/src/features/dashboard/components/data-completeness-panel.tsx`
- Test: `apps/web/src/features/dashboard/dashboard.test.tsx`

- [ ] **Step 1: Implement Date Range Picker + Validation banner**
- [ ] **Step 2: Implement 6 KPI Cards** (WHE %, Productivity Index, Production Loss, Planning Tonnage, Actual Material Input, Production Achievement %)
- [ ] **Step 3: Implement Loading Hours Breakdown (8-category horizontal bar) & Donut (Loading Hours, Remaining Capacity, Overload)**
- [ ] **Step 4: Implement Productivity Index Trend & Loss Trend charts**
- [ ] **Step 5: Implement Machine Performance Analyst table & Data Completeness & Validation panel (with Unresolved Records drill-down modal)**
- [ ] **Step 6: Run frontend tests & typecheck**
  Run: `pnpm --dir kony-dashboard run typecheck:web` and `pnpm --dir kony-dashboard run test:web`

---

## Task 7: Dual-Mode "Edit Rumus" Sidebar Tab (`apps/web/src/features/formulas`)

**Files:**
- Modify: `apps/web/src/components/sidebar/navigation-items.ts`
- Modify: `apps/web/src/app/router.tsx`
- Create: `apps/web/src/features/formulas/formulas-page.tsx`
- Test: `apps/web/src/features/formulas/formulas.test.tsx`

- [ ] **Step 1: Add `Edit Rumus` route & sidebar navigation item**
- [ ] **Step 2: Build Mode 1 (Default) — Structured Parameter & Rule Builder**
  Human-readable cards showing formula description, editable constants, and condition toggles.
- [ ] **Step 3: Build Mode 2 — DSL Expression Editor with Clickable Snippets & Validate-First**
  Include clickable snippet chips (`@quantity`, `@packing_ct`, `@packing_mp`, `IF(...)`, `AND(...)`, `ISNUMBER(...)`, `ROUND(...)`), a **Validate** button calling `POST /api/v1/formulas/validate`, and disable **Save** until validation succeeds.
- [ ] **Step 4: Run full verification**
  Run:
  - `go test ./...` (in `apps/api`)
  - `pnpm --dir kony-dashboard run typecheck:web`
  - `pnpm --dir kony-dashboard run test:web`
  - `pnpm --dir kony-dashboard run build:web`
