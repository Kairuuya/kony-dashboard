# Admin Governance, Audit Logs, and Settings Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `superpowers:subagent-driven-development` (recommended) or `superpowers:executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Deliver complete administrative user provisioning (local + Google OAuth allowlist), audit log visibility, and optional work-center alias settings so no sidebar route remains a placeholder.

**Architecture:** Extend the Go modular monolith with `internal/admin` endpoints protected strictly by `RequireRole(RoleAdmin)`. Every user mutation, password reset, deactivation, and alias update writes to `audit_logs` in the same database transaction and revokes sessions when access is removed.

**Tech Stack:** Go 1.27.x, Chi, pgx, SQLC, PostgreSQL 18, React, TypeScript, TanStack Query, TanStack Table, React Hook Form, Zod, shadcn/ui, Vitest.

**Spec:** `docs/superpowers/specs/PRODUCT.md`, `docs/superpowers/specs/TECH.md`, and `docs/reference/open-decisions.md`

## Global Constraints

- All `/api/v1/admin/*` endpoints require an authenticated `admin` session; `production_manager` and `viewer` must receive `403`.
- Google OAuth accounts must be pre-provisioned by an `admin`; never permit self-registration.
- Passwords (when provided for local login) are hashed with Argon2id; password hashes and OAuth tokens are never returned in API responses or written to `audit_logs`.
- Deactivating a user or resetting a password immediately revokes all active `user_sessions` for that user.
- Work-center alias mapping (`D-04`) is empty by default; never merge case-only work-center pairs automatically without explicit admin configuration.

## Review Focus

- An admin cannot accidentally deactivate or demote their own last active `admin` account.
- Disabling a user immediately invalidates their active browser cookie on the next API request.
- Every admin action (user create/update, password reset, alias change) records a non-sensitive `audit_logs` entry atomically.
- Non-admin roles attempting to access `/api/v1/admin/*` receive `403`.

---

### Task 1: Implement admin user management API and atomic audit logging

**Files:**
- Create: `apps/api/internal/admin/model.go`
- Create: `apps/api/internal/admin/service.go`
- Create: `apps/api/internal/admin/service_test.go`
- Create: `apps/api/internal/admin/handler.go`
- Create: `apps/api/internal/admin/handler_test.go`
- Create: `apps/api/db/query/admin_users.sql`
- Create: `apps/api/db/query/audit_logs.sql`
- Modify: `apps/api/internal/platform/httpserver/server.go`
- Modify: `api/openapi.yaml`

**Interfaces:**
- `CreateUserInput { Email string; Username *string; DisplayName string; Role Role; InitialPassword *string }` (nil password allowed for Google-only accounts).
- `UpdateUserInput { DisplayName *string; Username *string; Role *Role; IsActive *bool }`.
- `AdminService` exposes `ListUsers`, `CreateUser`, `UpdateUser`, `ResetPassword`, and `ListAuditLogs`.

- [ ] **Step 1: Write user management and safety-guard tests**

  Assert creating a local user hashes the password, creating a Google-only user succeeds with `password_hash = NULL`, duplicate email/username returns `409`, deactivating a user revokes all active sessions, and an admin cannot deactivate or demote the last active admin.

- [ ] **Step 2: Run admin service tests and verify failure**

  Run: `cd apps/api && go test ./internal/admin -run TestAdminUser -v`

  Expected: FAIL until `internal/admin` service and queries exist.

- [ ] **Step 3: Implement SQLC queries and transactional service**

  Add `admin_users.sql` and `audit_logs.sql`. Perform user updates + session revocation + `audit_logs` insertion inside a single PostgreSQL transaction. Never log passwords or session tokens in `audit_logs.metadata`.

- [ ] **Step 4: Implement admin HTTP handlers and RBAC tests**

  Register `GET /api/v1/admin/users`, `POST /api/v1/admin/users`, `PATCH /api/v1/admin/users/{userId}`, `POST /api/v1/admin/users/{userId}/reset-password`, and `GET /api/v1/admin/audit-logs`. Assert `production_manager` and `viewer` receive `403`.

- [ ] **Step 5: Verify OpenAPI and Go tests**

  Run: `cd apps/api && sqlc generate && go test ./internal/admin ./...`

  Expected: all admin user and audit log tests pass.

- [ ] **Step 6: Commit admin user and audit APIs**

  ```bash
  git add apps/api api/openapi.yaml
  git commit -m "feat: add admin user provisioning and audit log APIs"
  ```

### Task 2: Implement work-center alias configuration (D-04 ready)

**Files:**
- Create: `apps/api/db/migrations/00009_create_work_center_aliases.sql`
- Create: `apps/api/db/query/work_center_aliases.sql`
- Create: `apps/api/internal/admin/aliases.go`
- Create: `apps/api/internal/admin/aliases_test.go`
- Modify: `apps/api/internal/analytics/repository.go`
- Modify: `apps/api/internal/production/repository.go`
- Modify: `api/openapi.yaml`

**Interfaces:**
- `WorkCenterAlias { RawLabel string; CanonicalKey string; UpdatedBy uuid.UUID; UpdatedAt time.Time }`.
- `GET /api/v1/admin/work-center-aliases` and `PUT /api/v1/admin/work-center-aliases`.

- [ ] **Step 1: Write alias resolution tests**

  Assert that when `work_center_aliases` is empty, `KONY-41` and `Kony-41` remain separate groups with casefold warnings; when an admin maps both to `KONY-41`, dashboard/work-center aggregations merge them cleanly and record an audit log entry.

- [ ] **Step 2: Run alias tests and verify failure**

  Run: `cd apps/api && go test ./internal/admin ./internal/analytics -run TestWorkCenterAlias -v`

  Expected: FAIL until migration and alias resolution queries exist.

- [ ] **Step 3: Add migration, SQLC queries, and analytics join**

  Create `work_center_aliases` table and left-join `COALESCE(wca.canonical_work_center_key, po.work_center_key)` in production/analytics queries.

- [ ] **Step 4: Verify all tests**

  Run: `cd apps/api && sqlc generate && go test ./internal/admin ./internal/analytics ./internal/production -v`

  Expected: default behavior unchanged when aliases are empty; canonical merging works once configured.

- [ ] **Step 5: Commit work-center alias settings**

  ```bash
  git add apps/api api/openapi.yaml
  git commit -m "feat: add admin-managed work-center alias mapping"
  ```

### Task 3: Build Users, Audit Logs, and Settings UI pages

**Files:**
- Create: `apps/web/src/features/admin/api.ts`
- Create: `apps/web/src/features/admin/users-page.tsx`
- Create: `apps/web/src/features/admin/audit-logs-page.tsx`
- Create: `apps/web/src/features/admin/settings-page.tsx`
- Create: `apps/web/src/features/admin/components/user-form-dialog.tsx`
- Create: `apps/web/src/features/admin/components/work-center-aliases-panel.tsx`
- Create: `apps/web/src/features/admin/*.test.tsx`
- Modify: `apps/web/src/app/router.tsx`
- Modify: `apps/web/src/components/sidebar/navigation-items.ts`

**Interfaces:**
- Regenerate `apps/web/src/lib/api-types.ts` via `pnpm --dir apps/web gen:api`.
- All admin routes (`Users`, `Audit Logs`, `Settings`) guard on `role === 'admin'`.

- [ ] **Step 1: Write admin UI tests**

  Assert admins can create both password-enabled and Google-only users, toggle active status, view paginated audit logs, and manage work-center aliases with casefold suggestions surfaced from the API. Assert non-admin roles see an access-denied state if navigating directly.

- [ ] **Step 2: Run web tests and verify failure**

  Run: `pnpm --dir apps/web test -- --run`

  Expected: FAIL until admin UI pages are implemented.

- [ ] **Step 3: Implement Users, Audit Logs, and Settings screens**

  Build accessible forms with React Hook Form + Zod. Clearly separate "Local Password" vs "Google OAuth Pre-Provisioned" options when creating a user, and show an explicit reset-password dialog for local accounts.

- [ ] **Step 4: Verify full frontend and backend build**

  Run: `pnpm --dir apps/web gen:api && pnpm --dir apps/web test -- --run && pnpm --dir apps/web lint && pnpm --dir apps/web typecheck && pnpm --dir apps/web build`

  Expected: OpenAPI types align cleanly and all checks pass.

- [ ] **Step 5: Commit admin governance UI**

  ```bash
  git add apps/web
  git commit -m "feat: add admin users, audit logs, and settings UI"
  ```

## Plan self-review

- [ ] No placeholder routes remain in the sidebar (`Users`, `Audit Logs`, `Settings` are fully implemented).
- [ ] Dual auth user provisioning (username/password and Google-only allowlist) works end-to-end.
- [ ] Last-admin protection, immediate session revocation, and non-sensitive audit logging are tested.
- [ ] Work-center aliases (`D-04`) are configurable without code changes and remain inert until explicitly set.
