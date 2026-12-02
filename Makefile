.PHONY: test lint build openapi-gen db-up db-down

test:
	cd apps/api && go test ./...
	pnpm --dir apps/web test -- --run

lint:
	cd apps/api && go vet ./...
	pnpm --dir apps/web lint
	pnpm --dir apps/web typecheck

build:
	cd apps/api && go build -o bin/api ./cmd/api
	cd apps/api && go build -o bin/worker ./cmd/worker
	cd apps/api && go build -o bin/bootstrap-admin ./cmd/bootstrap-admin
	pnpm --dir apps/web build

openapi-gen:
	pnpm --dir apps/web gen:api

db-up:
	docker compose -f deploy/compose.yaml --profile local-db up -d postgres

db-down:
	docker compose -f deploy/compose.yaml --profile local-db down
