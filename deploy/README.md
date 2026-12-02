# Deployment Guide (Southeast Asia Baseline)

## Architecture

- Public traffic terminates at Cloudflare DNS/WAF/Tunnel (hosted in Southeast Asia: `SG`, `MY`, or `ID`).
- `cloudflared` forwards traffic internally to `caddy:80` (no public origin ports exposed; `caddy` binds only `127.0.0.1:8088` locally).
- `caddy` serves static frontend assets on `/` and proxies `/api/*` and `/health/*` to `api:8080`.
- Managed PostgreSQL 18 and private S3-compatible object storage live outside the application VM in the approved Southeast Asia region.

## Local Development Database

```bash
cp deploy/.env.example deploy/.env
make db-up
```

## Bootstrap First Admin

```bash
cd apps/api
go run ./cmd/bootstrap-admin -email admin@company.com -username admin -name "System Admin" -password "ReplaceWithStrongPassword"
```

## Smoke Check

1. `docker compose -f deploy/compose.yaml config`
2. Verify `GET /health/live` returns `200` and `GET /health/ready` returns `200` with DB up and `503` when DB is unreachable.
