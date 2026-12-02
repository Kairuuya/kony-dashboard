FROM node:24-alpine@sha256:da569d43a16b0fb87cfd57abdbf55e8bf7175a19683ebca4328bbddb68061a4c AS builder
WORKDIR /workspace

RUN corepack enable

COPY package.json pnpm-workspace.yaml pnpm-lock.yaml ./
COPY apps/web/package.json ./apps/web/package.json
COPY api ./api

RUN pnpm install --frozen-lockfile

COPY apps/web ./apps/web
RUN pnpm --dir apps/web build

FROM caddy:2-alpine@sha256:003a97808e781aa9f7e75cc2f43d34d461099031faf5e20faefb9f61126836f0
RUN apk upgrade --no-cache
COPY --from=builder /workspace/apps/web/dist /srv
COPY deploy/Caddyfile /etc/caddy/Caddyfile
