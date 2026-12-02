FROM node:24-alpine AS builder
WORKDIR /workspace

RUN corepack enable

COPY package.json pnpm-workspace.yaml pnpm-lock.yaml ./
COPY apps/web/package.json ./apps/web/package.json
COPY api ./api

RUN pnpm install --frozen-lockfile

COPY apps/web ./apps/web
RUN pnpm --dir apps/web build

FROM caddy:2-alpine
RUN apk upgrade --no-cache
COPY --from=builder /workspace/apps/web/dist /srv
COPY deploy/Caddyfile /etc/caddy/Caddyfile
