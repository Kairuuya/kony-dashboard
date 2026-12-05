# Repacking Module Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build an end-to-end Repacking module in `kony-dashboard` featuring `.xlsx`/`.xlsm` workbook import (`raw_ax`, `master_employee`, `master_cycletime`, `master_work_center`), shared PostgreSQL `raw_ax` & common master tables (`employees`, `work_centers`, `master_cycletime`) with strict no-fallback master validation, in-web CRUD for Master Data (`Employee`, `Work Center`, `Cycle Time`) and Repacking Orders, and a nested `Repacking` sidebar (`Dashboard`, `Repacking Orders`, `Employee`, `Work Center`, `Cycle Time`, `Import File`).

**Architecture:** The Go backend (`apps/api`) adds `00012_create_repacking_tables.sql` (`raw_ax`, `employees`, `work_centers`, `master_cycletime`, `repacking_entries`), an `excelize/v2` `.xlsx`/`.xlsm` parser, strict master lookup (returning explicit unresolved/missing-master flags instead of silent fallbacks), server-side metric calculations (`loading_hours`, `working_hours`, `whe_percent`, `planning_kemasan_kg`, `aktual_berat_kg`), and REST endpoints under `/api/v1/repacking/*` (plus `/imports/new` integration). The React frontend (`apps/web`) extends `NAVIGATION_SECTIONS` and `AppSidebar` with an expandable `Repacking` master section containing `Dashboard`, `Repacking Orders`, `Employee`, `Work Center`, `Cycle Time`, and `Import File`, all supporting in-web editing.

**Tech Stack:** Go 1.24+, PostgreSQL + Goose migrations, `github.com/xuri/excelize/v2`, React 19, TypeScript (strict, zero `any`), TanStack Query, React Router, Tailwind CSS, ECharts, Vitest + Testing Library.

---

## File Structure

### Backend (`apps/api`)
- Create: `apps/api/db/migrations/00012_create_repacking_tables.sql` — Tables: `employees`, `work_centers`, `raw_ax`, `master_cycletime`, `repacking_entries`.
- Create: `apps/api/internal/repacking/model.go` — Domain structs, request/response DTOs, strict master validation, and server-side calculation functions (`CalculateMetrics`).
- Create: `apps/api/internal/repacking/model_test.go` — Unit tests for Loading Hours, Working Hours, WHE %, Planning Kemasan (kg), and Aktual Berat (kg).
- Create: `apps/api/internal/repacking/parser.go` — `.xlsx`/`.xlsm` parser reading `raw_ax`, `master_employee`, `master_cycletime` (including `Cycle Time`, `MP`, `Berat per kemasan`), and `master_work_center` sheets.
- Create: `apps/api/internal/repacking/parser_test.go` — Unit tests building in-memory `.xlsx`/`.xlsm` workbooks via `excelize` and verifying parsed rows and strict non-empty validation errors.
- Create: `apps/api/internal/repacking/repository.go` — PostgreSQL queries for upserting `raw_ax` & common masters, strict `(item_number, work_center)` lookup without fallback, full CRUD for `employees`, `work_centers`, `master_cycletime`, and `repacking_entries`, plus dashboard WHE KPIs.
- Create: `apps/api/internal/repacking/handler.go` — HTTP handlers for:
  - `GET /api/v1/repacking/dashboard`
  - `GET /api/v1/repacking/orders`, `POST /api/v1/repacking/orders`, `PATCH /api/v1/repacking/orders/{id}`
  - `POST /api/v1/repacking/import` (multipart `.xlsx`/`.xlsm`)
  - `GET/POST/PATCH /api/v1/repacking/masters/employees`
  - `GET/POST/PATCH /api/v1/repacking/masters/work-centers`
  - `GET/POST/PATCH /api/v1/repacking/masters/cycle-times`
- Create: `apps/api/internal/repacking/handler_test.go` — HTTP handler tests for strict master validation, RBAC, create/update, and import endpoints.
- Modify: `apps/api/internal/platform/httpserver/server.go` — Register `/api/v1/repacking/*` routes with auth & role middleware.

### Frontend (`apps/web`)
- Modify: `apps/web/src/components/sidebar/navigation-items.ts` — Add `Repacking` master item with nested `children` (`Dashboard`, `Repacking Orders`, `Employee`, `Work Center`, `Cycle Time`, `Import File`).
- Modify: `apps/web/src/components/sidebar/app-sidebar.tsx` — Render expandable/nested `Repacking` sub-navigation when clicked or when a `/repacking/*` route is active.
- Modify: `apps/web/src/app/router.tsx` — Add lazy routes for `/repacking`, `/repacking/orders`, `/repacking/employees`, `/repacking/work-centers`, `/repacking/cycle-times`, `/repacking/import`.
- Modify: `apps/web/src/features/imports/import-page.tsx` — Add import mode selector (`AX Production Snapshot` vs `Repacking Workbook (.xlsx/.xlsm)`).
- Create: `apps/web/src/features/repacking/types.ts` — Strict TypeScript interfaces (zero `any`).
- Create: `apps/web/src/features/repacking/api.ts` — API client functions for Repacking dashboard, orders CRUD, masters CRUD, and import.
- Create: `apps/web/src/features/repacking/repacking-dashboard-page.tsx` — WHE (%) KPI cards, efficiency trend/work-center charts, and missing-master alerts.
- Create: `apps/web/src/features/repacking/repacking-orders-page.tsx` — Combined `raw_ax` + Repacking table, Add/Edit inside web (CT, MP, Working Hours default 8 editable, Employee, Aktual Qty Kemasan), and inline prompt to add/edit missing master data when unresolved (no fallback).
- Create: `apps/web/src/features/repacking/repacking-masters-page.tsx` — Editable in-web Master Data management for `Employee`, `Work Center`, and `Cycle Time` (`CT`, `MP`, `Berat per kemasan`).
- Create: `apps/web/src/features/repacking/repacking-import-page.tsx` — Dedicated `.xlsx`/`.xlsm` upload page for Repacking sheets (`raw_ax`, `master_employee`, `master_cycletime`, `master_work_center`).
- Create: `apps/web/src/features/repacking/repacking.test.tsx` — Component tests for live formula preview, strict validation (no fallback), master CRUD, and nested sidebar navigation.

---

### Task 1: Database Migration for Repacking & Common Masters

**Files:**
- Create: `apps/api/db/migrations/00012_create_repacking_tables.sql`

- [ ] **Step 1: Write migration SQL**

Create `apps/api/db/migrations/00012_create_repacking_tables.sql`:
```sql
-- +goose Up
CREATE TABLE employees (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    position TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'non')),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE work_centers (
    id BIGSERIAL PRIMARY KEY,
    work_center TEXT NOT NULL UNIQUE,
    machine_type TEXT NOT NULL CHECK (machine_type IN ('proses', 'packing')),
    pairing_work_center TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'non')),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE raw_ax (
    id BIGSERIAL PRIMARY KEY,
    import_batch_id UUID NULL REFERENCES import_batches(id) ON DELETE SET NULL,
    production TEXT NOT NULL,
    item_number TEXT NOT NULL DEFAULT '',
    text TEXT NOT NULL DEFAULT '',
    quantity DOUBLE PRECISION NOT NULL DEFAULT 0,
    status TEXT NOT NULL DEFAULT '',
    remain_status TEXT NOT NULL DEFAULT '',
    pool TEXT NOT NULL DEFAULT '',
    work_center TEXT NOT NULL DEFAULT '',
    production_batch TEXT NOT NULL DEFAULT '',
    schedule_date DATE NULL,
    module_id TEXT NOT NULL DEFAULT '',
    item_name TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (production, production_batch, work_center)
);
CREATE INDEX idx_raw_ax_prod ON raw_ax (production);
CREATE INDEX idx_raw_ax_wc ON raw_ax (work_center);

CREATE TABLE master_cycletime (
    id BIGSERIAL PRIMARY KEY,
    item_number TEXT NOT NULL,
    work_center TEXT NOT NULL,
    cycle_time_sec DOUBLE PRECISION NOT NULL CHECK (cycle_time_sec > 0),
    mp DOUBLE PRECISION NOT NULL CHECK (mp > 0),
    berat_per_kemasan DOUBLE PRECISION NOT NULL CHECK (berat_per_kemasan > 0),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (item_number, work_center)
);

CREATE TABLE repacking_entries (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    raw_ax_id BIGINT NULL REFERENCES raw_ax(id) ON DELETE SET NULL,
    production TEXT NOT NULL DEFAULT '',
    item_number TEXT NOT NULL DEFAULT '',
    item_name TEXT NOT NULL DEFAULT '',
    work_center TEXT NOT NULL DEFAULT '',
    quantity DOUBLE PRECISION NOT NULL DEFAULT 0,
    employee_id TEXT NOT NULL REFERENCES employees(id) ON DELETE RESTRICT,
    employee_name TEXT NOT NULL,
    cycle_time_sec DOUBLE PRECISION NOT NULL CHECK (cycle_time_sec > 0),
    man_power DOUBLE PRECISION NOT NULL CHECK (man_power > 0),
    work_hours_per_person DOUBLE PRECISION NOT NULL DEFAULT 8 CHECK (work_hours_per_person > 0),
    berat_per_kemasan DOUBLE PRECISION NOT NULL CHECK (berat_per_kemasan > 0),
    aktual_qty_kemasan DOUBLE PRECISION NOT NULL CHECK (aktual_qty_kemasan >= 0),
    updated_by UUID NULL REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_repacking_entries_raw_ax ON repacking_entries (raw_ax_id);
CREATE INDEX idx_repacking_entries_emp ON repacking_entries (employee_id);

-- +goose Down
DROP TABLE IF EXISTS repacking_entries;
DROP TABLE IF EXISTS master_cycletime;
DROP TABLE IF EXISTS raw_ax;
DROP TABLE IF EXISTS work_centers;
DROP TABLE IF EXISTS employees;
```

- [ ] **Step 2: Verify migration applies cleanly against local Postgres**

Run: `go test ./db/...` or run the API binary/migration check in `apps/api`.
Expected: Migration `00012` applies with zero SQL errors.

---

### Task 2: Domain Models & Repacking Formula Engine (TDD)

**Files:**
- Create: `apps/api/internal/repacking/model.go`
- Create: `apps/api/internal/repacking/model_test.go`

- [ ] **Step 1: Write the failing test**

```go
package repacking

import (
	"math"
	"testing"
)

func TestCalculateMetrics(t *testing.T) {
	m := CalculateMetrics(MetricInput{
		Quantity:           1000,
		CycleTimeSec:       18,
		ManPower:           2,
		WorkHoursPerPerson: 8,
		BeratPerKemasan:    0.5,
		AktualQtyKemasan:   950,
	})

	// LoadingHours = (18 * 2 * 1000) / 3600 = 10.0 hours
	if math.Abs(m.LoadingHours-10.0) > 0.0001 {
		t.Fatalf("expected LoadingHours 10.0, got %v", m.LoadingHours)
	}
	// WorkingHours = 2 * 8 = 16.0 hours
	if math.Abs(m.WorkingHours-16.0) > 0.0001 {
		t.Fatalf("expected WorkingHours 16.0, got %v", m.WorkingHours)
	}
	// WHE = (10 / 16) * 100 = 62.5%
	if math.Abs(m.WHEPercent-62.5) > 0.0001 {
		t.Fatalf("expected WHEPercent 62.5, got %v", m.WHEPercent)
	}
	// PlanningKemasanKg = 0.5 * 1000 = 500
	if math.Abs(m.PlanningKemasanKg-500.0) > 0.0001 {
		t.Fatalf("expected PlanningKemasanKg 500.0, got %v", m.PlanningKemasanKg)
	}
	// AktualBeratKg = 0.5 * 950 = 475
	if math.Abs(m.AktualBeratKg-475.0) > 0.0001 {
		t.Fatalf("expected AktualBeratKg 475.0, got %v", m.AktualBeratKg)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/repacking -run TestCalculateMetrics -v` (inside `apps/api`)
Expected: FAIL with undefined `CalculateMetrics` / `MetricInput`.

- [ ] **Step 3: Implement `model.go`**

```go
package repacking

type MetricInput struct {
	Quantity           float64
	CycleTimeSec       float64
	ManPower           float64
	WorkHoursPerPerson float64
	BeratPerKemasan    float64
	AktualQtyKemasan   float64
}

type CalculatedMetrics struct {
	LoadingHours      float64 `json:"loadingHours"`
	WorkingHours      float64 `json:"workingHours"`
	WHEPercent        float64 `json:"whePercent"`
	PlanningKemasanKg float64 `json:"planningKemasanKg"`
	AktualBeratKg     float64 `json:"aktualBeratKg"`
}

func CalculateMetrics(in MetricInput) CalculatedMetrics {
	hoursPerPerson := in.WorkHoursPerPerson
	if hoursPerPerson <= 0 {
		hoursPerPerson = 8
	}
	loadingHours := (in.CycleTimeSec * in.ManPower * in.Quantity) / 3600.0
	workingHours := in.ManPower * hoursPerPerson
	whePercent := 0.0
	if workingHours > 0 {
		whePercent = (loadingHours / workingHours) * 100.0
	}
	return CalculatedMetrics{
		LoadingHours:      loadingHours,
		WorkingHours:      workingHours,
		WHEPercent:        whePercent,
		PlanningKemasanKg: in.BeratPerKemasan * in.Quantity,
		AktualBeratKg:     in.BeratPerKemasan * in.AktualQtyKemasan,
	}
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/repacking -run TestCalculateMetrics -v`
Expected: PASS.

---

### Task 3: `.xlsx` & `.xlsm` Multi-Sheet Repacking Parser (TDD)

**Files:**
- Create: `apps/api/internal/repacking/parser.go`
- Create: `apps/api/internal/repacking/parser_test.go`

- [ ] **Step 1: Write the failing test**

Create `parser_test.go` building an `excelize.NewFile()` workbook with sheets `raw_ax` (using the exact 12 headers from `docs/raw/raw.json` line 200: `Production`, `Item number`, `Text`, `Quantity`, `Status`, `Remain status`, `Pool`, `Work center`, `Production Batch`, `Schedule date`, `ModuleID`, `Item name`), `master_employee` (`Employee ID`, `Employee Name`, `Position`, `Status`), `master_cycletime` (`Item number`, `Work center`, `Cycle Time`, `Berat per kemasan`), and `master_work_center` (`Work Center`, `Machine Type`, `Pairing Work Center`, `Status`), then calling `ParseWorkbook(bytes.NewReader(buf.Bytes()), "repacking.xlsm")`.

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/repacking -run TestParseWorkbook -v`
Expected: FAIL with undefined `ParseWorkbook`.

- [ ] **Step 3: Implement `parser.go`**

Use `excelize.OpenReader(r)` (supports both `.xlsx` and `.xlsm` macro-enabled workbooks). Reject unsupported extensions outside `.xlsx`/`.xlsm`. Match sheet names case-insensitively (`raw_ax`, `master_employee`, `master_cycletime`, `master_work_center`), normalize headers by trimming whitespace/lowercasing, and parse numeric/date fields safely.

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/repacking -v`
Expected: PASS.

---

### Task 4: Repacking Repository, HTTP Handlers & Server Wiring

**Files:**
- Create: `apps/api/internal/repacking/repository.go`
- Create: `apps/api/internal/repacking/handler.go`
- Create: `apps/api/internal/repacking/handler_test.go`
- Modify: `apps/api/internal/platform/httpserver/server.go`

- [ ] **Step 1: Write failing handler validation tests (`handler_test.go`)**
Test that `POST /api/v1/repacking/orders` rejects `manPower <= 0` or `aktualQtyKemasan < 0` with `400 Bad Request`, defaults `workHoursPerPerson` to `8` when omitted, and allows editing `workHoursPerPerson`, `manPower`, `cycleTimeSec`, `employeeId`, `aktualQtyKemasan` via `PATCH /api/v1/repacking/orders/{id}`.

- [ ] **Step 2: Run test to verify it fails**
Run: `go test ./internal/repacking -run TestHandler -v`
Expected: FAIL.

- [ ] **Step 3: Implement `repository.go`, `handler.go`, and register routes in `server.go`**
- Read endpoints (`GET /api/v1/repacking/dashboard`, `GET /api/v1/repacking/orders`, `GET /api/v1/repacking/masters/*`) allow `admin`, `production_manager`, `viewer`.
- Write/Import endpoints (`POST /api/v1/repacking/orders`, `PATCH /api/v1/repacking/orders/{id}`, `POST/PATCH /api/v1/repacking/masters/*`, `POST /api/v1/repacking/import`) require `admin` or `production_manager`.
- `GET /api/v1/repacking/orders` joins `raw_ax` + `master_cycletime` (strict `(item_number, work_center)` match, NO fallback) + `repacking_entries` + `employees` + `work_centers`. If `master_cycletime`, `work_centers`, or `employees` is missing/empty, flag the row with explicit `missingMasters` status (`MISSING_MASTER_CYCLETIME` / `MISSING_WORK_CENTER`) and block calculation until added/edited in web.

- [ ] **Step 4: Run all Go tests**
Run: `go test ./...` (inside `apps/api`)
Expected: PASS.

---

### Task 5: Sidebar Nested Navigation (`Repacking` Master + Sub-items) & Router

**Files:**
- Modify: `apps/web/src/components/sidebar/navigation-items.ts`
- Modify: `apps/web/src/components/sidebar/app-sidebar.tsx`
- Modify: `apps/web/src/app/router.tsx`

- [ ] **Step 1: Update `navigation-items.ts`**
Extend `NavigationItem` with optional `children?: readonly NavigationItem[]` and add the `Repacking` master item under `Operations`:
- `Repacking` (`/repacking`)
  - `Dashboard` (`/repacking`)
  - `Repacking Orders` (`/repacking/orders`)
  - `Employee` (`/repacking/employees`)
  - `Work Center` (`/repacking/work-centers`)
  - `Cycle Time` (`/repacking/cycle-times`)
  - `Import File` (`/repacking/import`)

- [ ] **Step 2: Update `app-sidebar.tsx`**
Render expandable sub-navigation under `Repacking`: clicking `Repacking` toggles/expands its sub-items (`Dashboard`, `Repacking Orders`, `Employee`, `Work Center`, `Cycle Time`, `Import File`) and auto-expands when the active route starts with `/repacking`.

- [ ] **Step 3: Register lazy routes in `router.tsx`**
Add `/repacking`, `/repacking/orders`, `/repacking/employees`, `/repacking/work-centers`, `/repacking/cycle-times`, and `/repacking/import` (write/import routes wrapped in `ProtectedRoute allowedRoles={['admin', 'production_manager']}`).

---

### Task 6: Frontend Repacking Pages & `Import New File` Integration

**Files:**
- Create: `apps/web/src/features/repacking/types.ts`
- Create: `apps/web/src/features/repacking/api.ts`
- Create: `apps/web/src/features/repacking/repacking-dashboard-page.tsx`
- Create: `apps/web/src/features/repacking/repacking-orders-page.tsx`
- Create: `apps/web/src/features/repacking/repacking-import-page.tsx`
- Modify: `apps/web/src/features/imports/import-page.tsx`
- Create: `apps/web/src/features/repacking/repacking.test.tsx`

- [ ] **Step 1: Write failing UI tests (`repacking.test.tsx`)**
Test:
1. Repacking Orders modal/inline form requires `Man Power (MP)` and `Aktual Qty Kemasan`, defaults `Working Hours / Orang` to `8` (editable), and previews live `Loading Hours`, `Working Hours`, `WHE (%)`, `Planning Kemasan (kg)`, and `Aktual Berat (kg)`.
2. Clicking `Repacking` in `AppSidebar` reveals `Dashboard`, `Repacking Orders`, and `Import File` sub-items.

- [ ] **Step 2: Run test to verify it fails**
Run: `npx vitest --pool=threads --run src/features/repacking/repacking.test.tsx` (inside `apps/web`)
Expected: FAIL.

- [ ] **Step 3: Implement `types.ts`, `api.ts`, and the 3 Repacking pages + `import-page.tsx` Repacking mode**
- `repacking-orders-page.tsx`: Displays combined table with `raw_ax` columns (`Production`, `Item number`, `Item name`, `Work center`, `Quantity`, `Schedule date`, `Status`) + Repacking columns (`CT (detik)`, `MP`, `Loading Hours`, `Working Hours`, `WHE (%)`, `Nama Employee`, `Berat/Kemasan`, `Aktual Qty Kemasan`, `Planning Kemasan (kg)`, `Aktual Berat (kg)`), plus inline/modal Add & Edit inside web. If `master_cycletime` or `work_centers` is missing (no fallback), shows an inline unresolved badge + direct button to add/edit the missing master record.
- `repacking-masters-page.tsx`: Dedicated in-web CRUD views for **Employee** (`id`, `name`, `position`, `status`), **Work Center** (`id`, `work_center`, `machine_type`, `pairing_work_center`, `status`), and **Master Cycle Time** (`item_number`, `work_center`, `cycle_time_sec`, `mp`, `berat_per_kemasan`) with strict non-empty validation.
- `repacking-dashboard-page.tsx`: Displays aggregate `WHE (%)` gauge/KPI, Total Loading Hours vs Working Hours, Planning vs Aktual Berat (kg), and breakdown by Work Center.
- `repacking-import-page.tsx` & `import-page.tsx`: Accepts `.xlsx` and `.xlsm`, posts to `/api/v1/repacking/import`, and shows imported counts per sheet (`raw_ax`, `master_employee`, `master_cycletime`, `master_work_center`).

- [ ] **Step 4: Run full frontend & backend verification**
Run:
- `cd apps/web && npx eslint src && npx tsc --noEmit && npx vitest --pool=threads --run`
- `cd apps/api && go test ./...`
Expected: All lint, typecheck, and unit tests pass with exit code 0.
