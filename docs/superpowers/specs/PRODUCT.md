---
status: draft
created: 2026-11-29
---

# Production Monitoring — Product Spec

## Goal

Give factory stakeholders one authenticated web application to inspect, filter, analyze, and report production-order data imported from the company's full Excel export.

## Problem

Production-order information is currently shared as an Excel workbook. Reviewing large exports, comparing production orders, and preparing summaries requires manual spreadsheet work and does not provide one consistent view for different office users.

The first usable product must make the imported dataset easier to explore without pretending that scheduled/order data is live machine telemetry.

## Users

The approved v1 user groups (3 roles) are:

- **Administrator (`admin`):** manages accounts, roles, work-center alias settings, audit logs, and data imports.
- **Production Manager (`production_manager`):** reviews production data, dashboards, reports, import results, and uploads/applies imports.
- **Viewer (`viewer`):** reads dashboards, order lists/details, analytics, and downloads filtered reports without changing application data. *(Note: `Supervisor` is merged into `Viewer` for v1 because both share identical read and report-export permissions.)*

## Product capabilities

1. Authenticate users via local username/email + password or Google OAuth 2.0 (pre-provisioned active accounts only; no public self-registration) before exposing factory data.
2. Accept the defined `.xlsx` production export, validate its structure and rows, and show a preview (including a preview dashboard) before applying it.
3. Maintain the latest successfully applied full-export snapshot while retaining per-batch snapshot rows and import history without destructive deletion.
4. Provide a **Snapshot / File Switcher & Compare Mode** in the dashboard so users can inspect the Latest Applied Snapshot (default), view a specific historical file (e.g., File 1 vs File 2) or an unapplied `ready_for_review` preview, and compare two snapshots side-by-side.
5. Provide an **Open / Active Orders** lens and configurable default date window on the dashboard so active/in-progress work (`Created`, `Estimated`, `Reported as finished`, or `Remain status = Material consumption`) is immediately visible despite 99.5% of historical rows being `Ended`.
6. Show a searchable and filterable production-order list with a detail view and per-order change history (`production_order_history`).
7. Summarize the imported data through dashboard cards, trend charts, status distribution, work-center analysis, product/item analysis, module distribution, and batch analysis.
8. Filter data by schedule-date range, status, remain status, work center, module, production batch, item, production identifier, and snapshot scope (`latest`, `missing`, `all`).
9. Download original uploaded `.xlsx` workbooks from private storage (for authorized roles) and export filtered order/report data as `.xlsx` matching the source table layout for office use.
10. Show import history, validation results, admin user management, optional work-center alias configuration, and audit logs of user activity.
11. Enforce role-based access to pages and actions on the backend.

## Dashboard meaning

Dashboard metrics describe the records in the latest successfully applied Excel snapshot. They do not describe live machine conditions.

Use source-faithful labels such as:

- Production Orders
- Total Quantity (unit not supplied)
- Orders by Status
- Quantity by Schedule Date
- Orders / Quantity by Work Center
- Products / Items in Dataset
- Records by Module and Production Batch

Do not label a metric as actual output, good production, reject rate, yield, running time, downtime, availability, performance, quality rate, or OEE unless a validated source for that metric is added.

## Non-goals

The current product does not:

- Connect directly to PLC, SCADA, MES, sensors, or machine controllers.
- Display live machine state or live production counts.
- Calculate OEE, availability, performance, quality rate, yield, downtime, or alarm severity from the current workbook.
- Operate weighing equipment, label printers, recipes, or production equipment.
- Treat `Schedule date` as an actual production timestamp without business confirmation.

## Product principles

- **Source fidelity:** preserve the meaning and raw value of source fields.
- **No invented metrics:** show only measures supported by data and approved business definitions.
- **Traceability:** every applied dataset must be traceable to an import batch and original file.
- **Safe synchronization:** importing a full export must not create duplicates or silently erase records.
- **Visible freshness:** show when the latest snapshot was imported.
- **Least privilege:** users see and do only what their role permits.
- **Progressive capability:** the design should allow future data sources without making the first release depend on ERP or machine connectivity.

## Success criteria

- A valid source workbook can be imported and reconciled against the source row count.
- A repeated upload of an identical file does not create duplicate production orders or repeat mutations.
- A full export can add, update, retain, and mark missing records with an auditable result.
- Dashboard totals reconcile to the latest applied snapshot for the same filters.
- Users can find a production order by identifier and filter the list without downloading the entire dataset.
- Unauthorized users cannot access protected pages or import/apply data.
- No OEE or machine-state metric appears unless the required source data and formulas have been approved.
