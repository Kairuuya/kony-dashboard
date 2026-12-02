# Platform Foundation and Authentication Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `superpowers:subagent-driven-development` (recommended) or `superpowers:executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Establish the cloud-ready application foundation with a Go API, React web shell, PostgreSQL migrations, local authentication, and server-enforced roles.

**Architecture:** Use a modular monolith in one repository. The web app is built and served as a static application; a Go API handles all protected data access. PostgreSQL stores users and sessions. The production database is managed externally, while local development may use a PostgreSQL container.

**Tech Stack:** Go 1.27.x, Chi, pgx, SQLC, Goose, React, TypeScript, Vite, Tailwind CSS, shadcn/ui, React Router, TanStack Query, Vitest, Playwright, PostgreSQL 18, Docker Compose, Caddy, Cloudflare Tunnel.

**Spec:** `docs/superpowers/specs/TECH.md` and `docs/superpowers/specs/PRODUCT.md`

## Global Constraints

- The first release is an authenticated, internet-accessible web app hosted in Southeast Asia (`SG`/`MY`/`ID`); production origin and database must not be directly exposed to the public internet.
- Use a same-origin web/API layout: `/` serves the web app and `/api/*` routes to Go.
- Support dual authentication: local username/email + password (Argon2id) **and** Google OAuth 2.0 / OIDC (Authorization Code + PKCE). Google login is restricted to pre-provisioned active accounts created by an admin—never auto-register unknown Google accounts.
- Store only hashes of opaque session tokens; issue session cookies with `HttpOnly`, `Secure`, and `SameSite=Lax`; protect state-changing requests against CSRF.
- Enforce the 3 approved v1 roles (`admin`, `production_manager`, `viewer`) in the Go API; frontend route hiding is not authorization.
- Keep `api/openapi.yaml` as the single API contract and generate TypeScript types for `apps/web` (`openapi-typescript`).
- Do not commit credentials, `.env` files containing secrets, Google OAuth client secrets, Cloudflare tunnel tokens, or database URLs.
- Keep the repository modular; do not introduce microservices or Redis for the initial implementation.

## Review Focus

- Unauthenticated requests must not reach protected API handlers or protected app routes.
- A user with a valid session but insufficient role must receive `403`, not data.
- Session tokens must never be stored in browser local storage or logged.
- Login must be rate-limited and errors must not reveal whether an email exists.
- A lost database connection must fail readiness checks without falsely reporting the API as ready.

---

### Task 1: Create the monorepo and runnable development skeleton

**Files:**
- Create: `package.json`
- Create: `pnpm-workspace.yaml`
- Create: `apps/web/package.json`
- Create: `apps/web/index.html`
- Create: `apps/web/src/main.tsx`
- Create: `apps/web/src/app/app.test.tsx`
- Create: `apps/web/vite.config.ts`
- Create: `apps/api/go.mod`
- Create: `apps/api/cmd/api/main.go`
- Create: `api/openapi.yaml`
- Create: `Makefile`
- Create: `.gitignore`
- Create: `.editorconfig`

**Interfaces:**
- Produces web scripts: `dev`, `build`, `lint`, `typecheck`, `test`, `gen:api` (`openapi-typescript ../../api/openapi.yaml -o src/lib/api-types.ts`).
- Produces API command: `go run ./cmd/api` from `apps/api`.
- Produces root commands: `make test`, `make lint`, `make build`, `make openapi-gen`.

- [ ] **Step 1: Add frontend toolchain tests and type-check configuration**

  Create the minimal Vite React app and Vitest setup. Add `src/app/app.test.tsx` asserting that rendering the root app produces the application mount content and does not throw.

- [ ] **Step 2: Run the frontend test before implementing the app shell**

  Run: `pnpm --dir apps/web test -- --run`

  Expected: the new smoke test fails because the root application component has not been created.

- [ ] **Step 3: Implement the minimal frontend bootstrap**

  Create `apps/web/src/app/App.tsx` and mount it from `src/main.tsx`. Configure strict TypeScript, ESLint, Prettier, and Vitest.

- [ ] **Step 4: Add the Go API bootstrap test**

  Create `apps/api/internal/platform/httpserver/server_test.go` with `TestHealthLive_ReturnsOK`, asserting `GET /health/live` returns status `200` and JSON `{"status":"ok"}`.

- [ ] **Step 5: Implement the minimal Go HTTP server**

  Add `internal/platform/httpserver/server.go` with `NewServer(cfg Config, deps Dependencies) http.Handler`. Register `GET /health/live`; expose a graceful-shutdown server from `cmd/api/main.go`.

- [ ] **Step 6: Add root scripts and verify all scaffolding**

  Run: `make test && make lint && make build`

  Expected: Go tests pass; web tests, lint, type-check, and production build pass.

- [ ] **Step 7: Commit the runnable skeleton**

  ```bash
  git add package.json pnpm-workspace.yaml apps Makefile .gitignore .editorconfig
  git commit -m "chore: scaffold production monitoring monorepo"
  ```

### Task 2: Add configuration, PostgreSQL connectivity, migrations, and readiness

**Files:**
- Create: `apps/api/internal/platform/config/config.go`
- Create: `apps/api/internal/platform/database/pool.go`
- Create: `apps/api/internal/platform/database/pool_test.go`
- Create: `apps/api/internal/platform/httpserver/health.go`
- Create: `apps/api/db/migrations/00001_create_users.sql`
- Create: `apps/api/db/migrations/00002_create_user_sessions.sql`
- Create: `apps/api/db/migrations/00003_create_user_identities_and_audit_logs.sql`
- Create: `apps/api/sqlc.yaml`
- Create: `apps/api/db/query/users.sql`
- Modify: `apps/api/cmd/api/main.go`
- Modify: `Makefile`

**Interfaces:**
- `config.Load() (config.Config, error)` loads required env vars and validates `HTTP`, `Database`, `Session`, `Storage`, and optional `GoogleOAuth` settings (fail-closed if `GOOGLE_OAUTH_ENABLED=true` with missing client ID/secret/redirect URL).
- `database.NewPool(ctx context.Context, cfg config.Database) (*pgxpool.Pool, error)` creates a TLS-configured PostgreSQL pool.
- `httpserver.ReadinessHandler(db *pgxpool.Pool) http.HandlerFunc` returns `200` only when database ping succeeds.

- [ ] **Step 1: Write config validation tests**

  Add table-driven tests for missing `DATABASE_URL`, invalid port, and valid production configuration. Assert error messages identify the missing variable without printing secret values.

- [ ] **Step 2: Run the config tests and verify failure**

  Run: `cd apps/api && go test ./internal/platform/config -run TestLoad -v`

  Expected: FAIL until `config.Load` and its validations exist.

- [ ] **Step 3: Implement typed configuration**

  Implement `config.Load() (Config, error)` with separate `HTTP`, `Database`, `Session`, and `Storage` config structs. Parse durations and booleans explicitly. Do not silently turn invalid values into defaults.

- [ ] **Step 4: Write database readiness tests**

  Add an integration test using the local PostgreSQL service. Assert readiness returns `200` after a successful ping and `503` when the pool cannot connect.

- [ ] **Step 5: Add migrations and query generation**

  Create `users` (with unique normalized `email`, optional unique `username`, nullable `password_hash`, `role` constrained to `admin`/`production_manager`/`viewer`, `is_active`), `user_sessions`, `user_identities` (`provider`, `provider_subject`, `user_id`, unique on `(provider, provider_subject)`), and `audit_logs`. Add SQLC configuration and `GetUserByIdentifier` (email or username) queries. Use Goose to apply migrations.

- [ ] **Step 6: Implement the PostgreSQL pool and health handlers**

  Implement `database.NewPool` with connection timeout, pool limits from configuration, and TLS certificate verification in production. Add `/health/ready` separately from `/health/live`.

- [ ] **Step 7: Verify migrations and readiness**

  Run: `make db-up && cd apps/api && go test ./internal/platform/database ./internal/platform/httpserver -v`

  Expected: migrations apply cleanly; readiness returns `200` with DB and `503` without DB.

- [ ] **Step 8: Commit database foundation**

  ```bash
  git add apps/api Makefile
  git commit -m "feat: add postgres configuration and readiness checks"
  ```

### Task 3: Implement dual authentication (local + Google OAuth), sessions, bootstrap admin, and RBAC

**Files:**
- Create: `apps/api/internal/auth/model.go`
- Create: `apps/api/internal/auth/password.go`
- Create: `apps/api/internal/auth/password_test.go`
- Create: `apps/api/internal/auth/google_oauth.go`
- Create: `apps/api/internal/auth/google_oauth_test.go`
- Create: `apps/api/internal/auth/service.go`
- Create: `apps/api/internal/auth/service_test.go`
- Create: `apps/api/internal/auth/handler.go`
- Create: `apps/api/internal/auth/middleware.go`
- Create: `apps/api/internal/auth/middleware_test.go`
- Create: `apps/api/cmd/bootstrap-admin/main.go`
- Create: `apps/api/db/query/auth.sql`
- Modify: `apps/api/internal/platform/httpserver/server.go`
- Modify: `api/openapi.yaml`

**Interfaces:**
- `type Role string` with values `admin`, `production_manager`, `viewer`.
- `type Principal struct { UserID uuid.UUID; Email string; Username *string; DisplayName string; Role Role }`.
- `type Service interface { Login(ctx context.Context, identifier, password string) (Session, error); CompleteGoogleLogin(ctx context.Context, profile GoogleUserInfo) (Session, error); Logout(ctx context.Context, rawToken string) error; ResolveSession(ctx context.Context, rawToken string) (Principal, error) }`.
- `RequireRole(allowed ...Role) func(http.Handler) http.Handler` protects routes and returns `401` without a session or `403` for a disallowed role.

- [ ] **Step 1: Write password hash verification tests**

  Add tests proving a correct password verifies, a wrong password fails, and two hashes of the same password differ because of salts. Assert stored values do not contain the plaintext password.

- [ ] **Step 2: Run the password tests and verify failure**

  Run: `cd apps/api && go test ./internal/auth -run TestPassword -v`

  Expected: FAIL until Argon2id helpers exist.

- [ ] **Step 3: Implement Argon2id password helpers**

  Implement `HashPassword(password string) (string, error)` and `VerifyPassword(encodedHash, password string) (bool, error)`. Use documented Argon2id parameters and constant-time comparison for derived keys.

- [ ] **Step 4: Write session lifecycle, Google OAuth, and RBAC tests**

  Add tests for username/email login success, wrong password, Google-only account (null password hash) attempting password login, inactive user, Google OAuth PKCE/state/nonce validation, unprovisioned Google email returning `403` (never auto-registering), pre-provisioned Google login linking `user_identities`, random token generation, expiry, logout revocation, role allow/deny across all 3 roles, and unknown session. Assert tokens are only returned to the caller once and only their hash is persisted.

- [ ] **Step 5: Implement authentication service, Google OAuth handlers, and bootstrap CLI**

  Implement `POST /api/v1/auth/login` (identifier + password), `GET /api/v1/auth/google/start`, `GET /api/v1/auth/google/callback`, `POST /api/v1/auth/logout`, and `GET /api/v1/auth/me`. Issue opaque random session tokens in `HttpOnly; Secure; SameSite=Lax` cookies. Add CSRF validation to mutating authenticated routes and a configurable login rate limiter. Add `cmd/bootstrap-admin` CLI to create the initial active `admin` idempotently.

- [ ] **Step 6: Add role middleware and permission tests**

  Protect a test-only endpoint and assert all three role outcomes (`admin`, `production_manager`, `viewer`). Do not rely on frontend checks.

- [ ] **Step 7: Verify auth package and API contract**

  Run: `cd apps/api && go test ./internal/auth ./internal/platform/httpserver -v`

  Expected: all session, password, CSRF, rate-limit, and authorization tests pass.

- [ ] **Step 8: Commit authentication**

  ```bash
  git add apps/api
  git commit -m "feat: add local session authentication and RBAC"
  ```

### Task 4: Build the authenticated application shell and sidebar

**Files:**
- Create: `apps/web/src/app/router.tsx`
- Create: `apps/web/src/app/providers.tsx`
- Create: `apps/web/src/features/auth/api.ts`
- Create: `apps/web/src/features/auth/use-current-user.ts`
- Create: `apps/web/src/features/auth/login-page.tsx`
- Create: `apps/web/src/features/auth/protected-route.tsx`
- Create: `apps/web/src/layouts/app-shell.tsx`
- Create: `apps/web/src/components/sidebar/app-sidebar.tsx`
- Create: `apps/web/src/components/sidebar/navigation-items.ts`
- Create: `apps/web/src/components/header/app-header.tsx`
- Create: `apps/web/src/pages/placeholder-page.tsx`
- Create: `apps/web/src/features/auth/*.test.tsx`
- Modify: `apps/web/src/app/App.tsx`

**Interfaces:**
- `type CurrentUser = { id: string; email: string; username?: string | null; displayName: string; role: 'admin' | 'production_manager' | 'viewer' }`.
- `useCurrentUser(): { user?: CurrentUser; isLoading: boolean; isError: boolean }`.
- `AppSidebar` renders only navigation items whose `roles` array includes the current role.

- [ ] **Step 1: Write route-guard and sidebar tests**

  Assert anonymous users are redirected to `/login`; authenticated users see the app shell; `viewer` does not see Users, Settings, or Import Upload links; `admin` sees all links. These UI tests complement, but do not replace, API authorization tests.

- [ ] **Step 2: Run the web tests and verify failure**

  Run: `pnpm --dir apps/web test -- --run`

  Expected: FAIL because route guard and sidebar components do not exist.

- [ ] **Step 3: Implement query provider and auth client**

  Configure TanStack Query with same-origin credentials and OpenAPI-generated types (`pnpm --dir apps/web gen:api`). `GET /api/v1/auth/me` resolves the session; `401` is treated as anonymous. Do not persist session or OAuth token material in local storage.

- [ ] **Step 4: Implement login page and protected routes**

  Build the login form accepting username/email + password alongside a **"Sign in with Google"** button (navigating to `/api/v1/auth/google/start` when enabled), accessible labels, pending/error states (including clear messaging if a Google account is not pre-provisioned), and redirect to the originally requested page after successful login.

- [ ] **Step 5: Implement sidebar and route placeholders**

  Add Dashboard, Production Orders, Production Analytics, Work Centers, Products & Items, Batch Tracking, Reports, Data Management, Users, Audit Logs, and Settings. Mark feature pages as placeholders until Plans 2–4 are implemented. Do not add SCADA/OEE/Alarms as active features.

- [ ] **Step 6: Verify responsive shell and role-specific navigation**

  Run: `pnpm --dir apps/web test -- --run && pnpm --dir apps/web lint && pnpm --dir apps/web typecheck && pnpm --dir apps/web build`

  Expected: all checks pass; sidebar collapses on narrow screens and remains keyboard navigable.

- [ ] **Step 7: Commit web application shell**

  ```bash
  git add apps/web
  git commit -m "feat: add authenticated production app shell"
  ```

### Task 5: Add container build and cloud deployment baseline

**Files:**
- Create: `apps/api/Dockerfile`
- Create: `apps/web/Dockerfile`
- Create: `deploy/compose.yaml`
- Create: `deploy/Caddyfile`
- Create: `deploy/.env.example`
- Create: `deploy/README.md`
- Create: `.dockerignore`
- Modify: `Makefile`

**Interfaces:**
- Production app configuration is provided only through environment variables / secret injection.
- Compose services: `caddy`, `api`, `worker` (worker becomes enabled in Plan 2), `cloudflared` (optional profile or separately managed service).
- The production database is an external managed PostgreSQL URL; local development can enable a `postgres` profile.

- [ ] **Step 1: Write container smoke-test expectations**

  Document a test that builds both images, starts the app against a disposable PostgreSQL database, and checks `GET /health/live` and `GET /health/ready` through the reverse proxy.

- [ ] **Step 2: Add reproducible multi-stage Dockerfiles**

  Build the Go binary in a Go build stage and run it as a non-root user in a minimal runtime image. Build the Vite app and serve static files through Caddy.

- [ ] **Step 3: Configure reverse proxy routes**

  Route `/api/*` and `/health/*` to Go and all other paths to the web app. Set request body limits and security headers. Do not configure permissive CORS.

- [ ] **Step 4: Add Compose configuration and environment validation**

  Keep production PostgreSQL external. Add optional local PostgreSQL only for development/test. Include placeholders—not real credentials—in `.env.example`.

- [ ] **Step 5: Run the container smoke test**

  Run: `docker compose -f deploy/compose.yaml config` and the documented smoke-test script.

  Expected: Compose config validates, containers run non-root, and readiness fails when the configured database is unavailable.

- [ ] **Step 6: Document Cloudflare Tunnel setup without embedding tokens**

  Document how the company-owned Cloudflare account maps its hostname to Caddy. Store the tunnel token in the hosting secret manager; never commit it.

- [ ] **Step 7: Commit deployment baseline**

  ```bash
  git add apps deploy .dockerignore Makefile
  git commit -m "build: add cloud deployment baseline"
  ```

## Plan self-review

- [ ] Every product/technical requirement owned by this plan maps to a task above.
- [ ] API auth is tested server-side; UI hiding is not treated as security.
- [ ] Passwords, sessions, CSRF, cookies, and readiness are covered by tests.
- [ ] No deployment secret or real company domain is hard-coded.
- [ ] Build and test commands are runnable from the documented repository root.
