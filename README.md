# Production Monitoring System — Planning Package

**Status:** Draft for review  
**Prepared:** 2026-11-29  
**Basis:** Conversation requirements and the uploaded workbook `Data Ax Sistem (1).xlsx`.

This package contains a product spec, technical spec, source-workbook profile, decision register, architecture decision records, and implementation plans. It is documentation only; no application code has been generated.

## Start here

1. Read [`docs/superpowers/specs/PRODUCT.md`](docs/superpowers/specs/PRODUCT.md) for what the product must do and must not claim.
2. Read [`docs/superpowers/specs/TECH.md`](docs/superpowers/specs/TECH.md) for architecture, data contracts, schema, API behavior, and security constraints.
3. Read [`docs/reference/source-workbook-profile.md`](docs/reference/source-workbook-profile.md) for the inspected Excel structure and data-quality observations.
4. Review [`docs/reference/open-decisions.md`](docs/reference/open-decisions.md) before production deployment.
5. Execute the implementation plans in the order listed below.

## Implementation plan order

| Order | Plan | Depends on | Main deliverable |
|---|---|---|---|
| 1 | [Platform foundation and authentication](docs/superpowers/plans/2026-11-29-platform-foundation-and-auth.md) | None | Monorepo skeleton, API, OpenAPI typegen, database migrations, dual auth (local + Google OAuth), 3-role RBAC, bootstrap admin, deployment baseline |
| 2 | [Excel import and snapshot synchronization](docs/superpowers/plans/2026-11-29-excel-import-and-snapshot-sync.md) | Plan 1 | Secure XLSX upload, validation, preview, original S3 download, `pgx.CopyFrom` staging worker, transactional full-export sync |
| 3 | [Production dashboard and analytics](docs/superpowers/plans/2026-11-29-production-dashboard-and-analytics.md) | Plans 1 and 2 | Dashboard with Snapshot/File Switcher & Compare Mode, Open/Active Orders lens, order list/detail/history, analytics, filters, XLSX export |
| 4 | [Admin governance, audit logs, and settings](docs/superpowers/plans/2026-11-30-admin-governance-and-audit.md) | Plans 1, 2, and 3 | Admin Users provisioning (local + Google OAuth allowlist), Audit Logs viewer, Settings & Work Center alias mapping |

The plans are split by subsystem so each produces a testable increment. This follows the scope guidance in the `writing-plans` skill rather than placing every feature into one oversized plan.

## Proposed repository layout

```text
production-monitoring/
├── apps/
│   ├── web/                 # React + TypeScript + Vite
│   └── api/                 # Go API and worker commands
├── deploy/                  # Docker, Caddy, Cloudflare Tunnel examples
├── docs/
│   ├── superpowers/
│   │   ├── specs/
│   │   └── plans/
│   ├── reference/
│   └── adr/
├── api/                     # OpenAPI contract
├── Makefile
├── pnpm-workspace.yaml
└── README.md
```

If implementation begins inside an existing repository, inspect its conventions first and adapt these paths; do not replace existing tooling blindly.

## Key decisions already made

- The first data source is a **full Excel export**, not a live machine feed.
- The deployed application is accessible over the **internet/cloud** in **Southeast Asia (`SG`, `MY`, or `ID`)**.
- Authentication uses **dual login**: local username/email + password (Argon2id) and **Google OAuth 2.0** (pre-provisioned active accounts only; no open self-registration).
- Authorization uses **3 roles** (`admin`, `production_manager`, `viewer`), with `supervisor` merged into `viewer` (both include read and Excel export permissions).
- The Excel file is an input/source artifact stored in private S3 (downloadable directly by authorized roles); PostgreSQL is the application database.
- Use a modular monolith initially, not microservices.
- The current workbook does not support OEE, availability, performance, quality rate, downtime, alarm monitoring, or live machine state. Those must not be fabricated.
- Keep source strings and IDs intact. In particular, `Production` (globally unique primary key), `Item number`, and `Production Batch` are identifiers and must be stored as text.
- `Quantity` has no confirmed unit. Do not label it as kg, liters, or pieces until the business owner confirms it.
- A full export is reconciled as a snapshot. Missing records are marked as absent from the latest snapshot, not physically deleted. Per-batch normalized snapshot rows are retained (low import frequency) to power the Dashboard **Snapshot / File Switcher** and **Compare Mode**.
- Dashboard defaults to a recent date window plus an **Open / Active Orders** lens so active orders stay visible alongside the 99.5% historical `Ended` dataset.

## Planning method and references

The implementation plans use the task structure from [`obra/superpowers — writing-plans`](https://github.com/obra/superpowers/blob/main/skills/writing-plans/SKILL.md): exact file ownership, interfaces, small TDD steps, runnable verification commands, and a self-review pass.

The product and technical specs follow the `writing-specs` quality bar of being short, honest about inferences, and explicit about settled decisions. Reference: [`JetBrains/thinkrail — writing-specs`](https://github.com/JetBrains/thinkrail/tree/main/packages/pi-thinkrail-workflow/skills/writing-specs).

## Important go-live blockers

Do not deploy real factory data publicly until the company approves the cloud provider/region, domain, data classification, access policy, backup/restore procedure, and identity/account ownership. See the open-decision register.
