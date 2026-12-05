# Design Spec: AX Data Modular Engine, 13-Item Production Dashboard & Dual-Mode Formula Editor

**Date:** 2026-12-05
**Status:** Approved (Opsi A)
**Scope:** `apps/api` (Go), `apps/web` (React/TypeScript)

---

## 1. Overview

This design replaces the current single-sheet `raw_ax` summary dashboard with a full-fidelity, modular production calculation engine modeled directly on `Project KONY Dashboard - UAT 02.xlsm` (`ax_data`, `daily_summary`, `dashboard`, and master/input sheets), a 13-component operational dashboard, and a dual-mode human-readable Formula Editor tab in the sidebar.

---

## 2. Subsystem Architecture

### 2.1 Multi-Sheet Excel Import (`apps/api/internal/imports`)

Extend `ParseWorkbook` to parse all required worksheets from `.xlsm` / `.xlsx` uploads in a single snapshot transaction:

- **Source & Master Sheets:**
  - `raw_ax` (Production, Item number, Text, Quantity, Status, Remain status, Pool, Work center, Production Batch, Schedule date, ModuleID, Item name)
  - `master_work_center` (No, Work Center, Machine Type, Pairing Work Center, Status)
  - `master_activity` (Activity ID, Activity Name, Activity Scope, Machine Type, Work Center, Packaging Type, Calculation Basis, Item Number, Default CT (Sec), Default MP, Status)
  - `master_loading_rule` (Item Number, Product Name, Loading Type, Activity ID, Status)
  - `master_pouring` (Item Number, Product Name, Basis Quantity (Kg), Sak per Basis, Drum per Basis, Status, Mapping Status)
- **Operational Input Sheets:**
  - `production_override_input` (Production Order, Production Batch, Override CT (Sec), Override MP, Override Cycle, Override Pouring Sak, Override Pouring Drum, Data Status)
  - `production_actual_input` (Production Order, Production Batch, Schedule Date, Actual Production Date, Item Number, Product Name, Work Center, Planning Quantity (Kg), Actual Material Input (Kg), Actual Output (Kg), Loss (Kg), Data Status)
  - `working_hours_input` (Date, Shift, Actual MP, Working Hours (Hours), Overtime (MH), Total Working Hours (MH), Remarks)
  - `daily_activity` (Date, Activity ID, Activity Name, Default CT (Sec), Default MP, Actual CT (Sec), Actual MP, Activity Frequency, Loading Hours)
  - `daily_activity_input` (Date, Activity ID, Activity Type, Loading Hours (MH), Data Status)
  - `schedule_additional_input` (Schedule Date, Work Center, Activity Name, Activity ID, Cycle, CT (Sec), MP, Loading Hours (MH), Data Status)
  - `integrated_schedule` (Schedule Date, Work Center, Product / Activity, Schedule Type, Production Order, Production Batch, Quantity, Process Cycle, Loading Hours (MH), Source, Data Status)

### 2.2 Modular Go Calculation Engine (`apps/api/internal/analytics/engine`)

Cleanly separated single-responsibility modules:

1. **`work_center.go`**
   - Resolves `Machine Type` (`PROSES` | `PACKING`) and `Pairing Work Center` from `master_work_center` by case-insensitive trimmed `Work center`.
2. **`packaging.go`**
   - Resolves `Packaging Type` for `PACKING` rows:
     - Explicit exception rule: `Work center == "KONY-96"` AND `Item name == "CH-113/PS-2415"` -> `"DRUM 170 KG"`.
     - Otherwise matches `master_activity` where `Machine Type == "PACKING"`, `Status == "Active"`, and `Packaging Type` appears in `Text`.
     - Returns `"UNMAPPED"` issue if no match is found.
3. **`loading.go`**
   - Computes per-row loading hours (in MH) and collects structured row-level validation errors:
     - **Packing & Prepare** (`PACKING`): Matches `master_activity` by `(Work Center, Packaging Type, Item Number)` with fallback to `Item Number == "ALL"`; flags `MISSING CT`, `MISSING MP`, or `CHECK MASTER`.
     - **Production** (`PROSES`): Checks `production_override_input` (`STANDARD`, `READY`, `DUPLICATE`, `CHECK INPUT`); resolves CT/MP/Cycle via `master_loading_rule` -> `master_activity` or `Proses Produksi` default; flags `CHECK MASTER`, `CHECK OVERRIDE`, `DUPLICATE`.
     - **Pouring (Sak & Drum)** (`PROSES`): Uses override pouring if `READY`, `0` if `Loading Type == "REFILL"`, otherwise `Quantity / Basis Quantity * (Sak|Drum per Basis)` * activity CT * MP / 3600; flags `CHECK MASTER`.
     - **Spray** (`PROSES`): `0` if `STANDARD` & `REFILL`, otherwise `Semprot Reaktor` CT * MP * Cycle / 3600; flags `CHECK INPUT` / `CHECK MASTER`.
4. **`aggregator.go`**
   - Aggregates daily and period metrics for a validated `[startDate, endDate]` window:
     - Period validation status: `SELECT DATE` | `INVALID DATE RANGE` | `NO DATA` | `VALID PERIOD`.
     - **WHE (%)**: `Total Loading Hours / Available Working Hours * 100`.
     - **Productivity Index (kg/MH)**: Planning (`Planning Tonnage / Available Working Hours`) and Actual (`Actual Material Input / Available Working Hours`).
     - **Production Loss**: `Actual Material Input - Actual Output` and `Loss (%) = Loss / Actual Material Input * 100`.
     - **Planning Tonnage (Kg)**: Sum of `Quantity` where `Machine Type == "PROSES"`.
     - **Actual Material Input (Kg)**: Sum of `Actual Material Input` where `Data Status == "COMPLETE"`.
     - **Production Achievement (%)**: `Actual Output (COMPLETE) / Planning Tonnage * 100`.
     - **Loading Hours Breakdown (8 categories)**: `Production`, `Packing`, `Prepare`, `Daily Activity`, `Pouring`, `Spray`, `Additional`, `Supporting`.
     - **Loading Hours Donut**: `utilized = min(TotalLoading, AvailableWorking)`, `remaining = max(AvailableWorking - TotalLoading, 0)`, `overload = max(TotalLoading - AvailableWorking, 0)`.
     - **Trends**: Daily `Productivity Index` (Plan & Actual) and `Loss (%)`.
     - **Machine Performance Analyst**: Per `PROSES` work center (`Loading (MH)`, `Plan (Kg)`, `Actual (Kg)`, `Loss (%)`, `Achievement (%)`).
     - **Data Completeness & Validation**: Production Records completion %, Working Hours coverage %, Unresolved Records count (formula errors + non-READY additional/daily activity), and overall status (`DATA COMPLETE` | `DATA INCOMPLETE` | `CHECK DATA` | `NO SCHEDULE`), plus drill-down list of unresolved rows.

### 2.3 Dual-Mode Formula Editor (`apps/api/internal/formulas` + Sidebar Tab)

Persisted in PostgreSQL (`formula_rules` table) with audit trail:

- **Mode 1 (Default): Structured Rule & Parameter Builder**
  - Human-readable cards for each formula rule (e.g. `packing_loading_hours`, `prepare_loading_hours`, `production_loading_hours`, `pouring_loading_hours`, `spray_loading_hours`, `whe_percent`, `productivity_index`, `production_achievement`).
  - Editable constants (`secondsPerHour: 3600`, `wheTargetPercent: 100`, `fallbackLabel: "CHECK MASTER"`) and toggleable condition rules.
- **Mode 2: Formula DSL Expression Editor**
  - Sandboxed AST parser & evaluator in Go supporting arithmetic (`+`, `-`, `*`, `/`), comparisons (`=`, `<>`, `>`, `<`, `>=`, `<=`), logical (`IF(cond, t, f)`, `AND(...)`, `OR(...)`, `NOT(...)`), `ISNUMBER(x)`, `COALESCE(a, b)`, `ROUND(x, n)`, and typed field variables (`@quantity`, `@packing_ct`, `@packing_mp`, `@machine_type`, etc.).
  - **Clickable Snippets** in the UI for fields, operators, and functions so users do not need to memorize syntax.
  - **Validate-First Workflow**: `POST /api/v1/formulas/validate` parses the AST, checks variable names and return types, and runs a dry-run preview on sample rows before `PUT /api/v1/formulas/:key` is enabled.

---

## 3. Verification Strategy

- **Go Unit Tests**: Table-driven tests for `work_center`, `packaging`, `loading` (including all error states `MISSING CT`, `MISSING MP`, `UNMAPPED`, `CHECK MASTER`, `DUPLICATE`), `aggregator` (comparing against known `Project KONY Dashboard - UAT 02.xlsm` numbers), and `formulas` (AST validation, sandboxed evaluation, invalid syntax rejection).
- **Frontend Tests**: Vitest + Testing Library for date range validation, all 13 dashboard widgets, unresolved records modal, and Formula Editor mode switching + snippet insertion + validate-before-save flow.
- **Typecheck & Build**: `go test ./...`, `pnpm --dir apps/web typecheck`, `pnpm --dir apps/web test -- --run`, `pnpm --dir apps/web build`.
