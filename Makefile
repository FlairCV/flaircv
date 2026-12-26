# Copyright 2026 FlairCV Contributors
# SPDX-License-Identifier: AGPL-3.0-or-later

# FlairCV Makefile
# ================
# Targets for building, testing, and managing the FlairCV monorepo.

.PHONY: help generate-api build-oss check-headers test lint \
        migrate-up migrate-down migrate-create docker-build-oss \
        docker-build-doctools docker-up-oss docker-down clean seed-dev release-oss

# Default target
help::
	@echo "FlairCV Makefile"
	@echo "================"
	@echo ""
	@echo "API Generation:"
	@echo "  generate-api          Regenerate Go + TypeScript types from api/openapi.yaml"
	@echo ""
	@echo "Build:"
	@echo "  build-oss             Build OSS Go binary (no enterprise features)"
	@echo ""
	@echo "Checks:"
	@echo "  check-headers         Every tracked text file carries exactly one SPDX header"
	@echo ""
	@echo "Test:"
	@echo "  test                  Run all Go tests (OSS)"
	@echo "  test-frontend         Run frontend tests via Turbo"
	@echo ""
	@echo "Lint:"
	@echo "  lint                  Run all linters"
	@echo ""
	@echo "Database:"
	@echo "  migrate-up            Run all pending migrations (primary DB)"
	@echo "  migrate-down          Rollback last migration (primary DB)"
	@echo "  migrate-create NAME=  Create a new migration pair"
	@echo ""
	@echo "Seed:"
	@echo "  seed-dev              Seed a dev admin (admin@flaircv.com / admin123)"
	@echo ""
	@echo "Docker:"
	@echo "  docker-up-oss         Start the OSS dev environment (docker-compose.dev.yml)"
	@echo "  docker-down           Stop dev environment"
	@echo "  docker-build-oss      Build OSS Docker image"
	@echo "  docker-build-doctools Build Doctools sidecar Docker image"
	@echo ""
	@echo "Release:"
	@echo "  release-oss VERSION=  Build & tag OSS release images (e.g. make release-oss VERSION=1.2.0)"
	@echo ""
	@echo "Clean:"
	@echo "  clean                 Remove all build artifacts"

# ---------------------------------------------------------------------------
# API Generation
# ---------------------------------------------------------------------------

generate-api: generate-api-go generate-api-ts

# Pinned, not @latest. Newer oapi-codegen emits calls into a newer
# oapi-codegen/runtime than backend/go.mod requires (e.g. the ValueIsUnescaped
# field), so @latest silently produced a server.gen.go that would not compile.
# server.gen.go is gitignored, so there was no diff to notice it in either.
# Bump this deliberately, together with the runtime dependency.
OAPI_CODEGEN_VERSION := v2.4.1

generate-api-go:
	@echo "Generating Go types from OpenAPI spec..."
	cd backend && go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@$(OAPI_CODEGEN_VERSION) \
		--config=oapi-codegen.yaml \
		../api/openapi.yaml

generate-api-ts:
	@echo "Generating TypeScript types from OpenAPI spec..."
	pnpm --filter @flaircv/api-client generate:api

# ---------------------------------------------------------------------------
# Build
# ---------------------------------------------------------------------------

VERSION ?= dev
COMMIT  ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo unknown)
LDFLAGS  = -X github.com/flaircv/flaircv/backend/internal/buildinfo.Version=$(VERSION) \
           -X github.com/flaircv/flaircv/backend/internal/buildinfo.Commit=$(COMMIT) \
           -X github.com/flaircv/flaircv/backend/internal/buildinfo.BuildDate=$(shell date -u +%Y-%m-%dT%H:%M:%SZ)

build-oss:
	@echo "Building OSS binary ($(VERSION))..."
	cd backend && go build -ldflags="$(LDFLAGS) -X github.com/flaircv/flaircv/backend/internal/buildinfo.Edition=oss" -o ../bin/flaircv-oss ./cmd/server

# ---------------------------------------------------------------------------
# Verify
# ---------------------------------------------------------------------------

check-headers:
	@echo "Checking license headers..."
	./scripts/check-headers.sh

# ---------------------------------------------------------------------------
# Test
# ---------------------------------------------------------------------------

test:
	@echo "Running Go tests (OSS)..."
	cd backend && go test ./...

test-frontend:
	@echo "Running frontend tests..."
	pnpm turbo test

# ---------------------------------------------------------------------------
# Lint
# ---------------------------------------------------------------------------

lint: check-headers
	@echo "Running Go linters..."
	cd backend && go vet ./...
	@echo "Typechecking frontend..."
	pnpm turbo typecheck

# ---------------------------------------------------------------------------
# Database Migrations
# ---------------------------------------------------------------------------

DATABASE_URL ?= postgres://postgres:postgres@localhost:5432/flaircv?sslmode=disable
# Pinned, not @latest: the same golang-migrate version as backend/go.mod, which
# the server uses to apply migrations at startup. Bump both together.
MIGRATE_VERSION := v4.19.1

migrate-up:
	@echo "Running primary DB migrations..."
	cd backend && go run -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@$(MIGRATE_VERSION) \
		-path db/migrations/primary \
		-database "$(DATABASE_URL)" \
		up

migrate-down:
	@echo "Rolling back last primary DB migration..."
	cd backend && go run -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@$(MIGRATE_VERSION) \
		-path db/migrations/primary \
		-database "$(DATABASE_URL)" \
		down 1

migrate-create:
	@test -n "$(NAME)" || (echo "Usage: make migrate-create NAME=create_users" && exit 1)
	@echo "Creating migration: $(NAME)"
	cd backend && go run -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@$(MIGRATE_VERSION) \
		create -ext sql -dir db/migrations/primary -seq "$(NAME)"

# ---------------------------------------------------------------------------
# Seed
# ---------------------------------------------------------------------------

seed-dev:
	@echo "Starting server briefly to seed initial admin..."
	@FLAIRCV_DATABASE_URL="$(DATABASE_URL)" \
	FLAIRCV_JWT_SECRET="dev-jwt-secret-change-me-in-prod!!" \
	FLAIRCV_INITIAL_ADMIN_EMAIL="admin@flaircv.com" \
	FLAIRCV_INITIAL_ADMIN_PASSWORD="admin123" \
	timeout 5 sh -c 'cd backend && go run ./cmd/server' || true
	@echo ""
	@echo "Dev admin seeded (if table was empty):"
	@echo "  Email:    admin@flaircv.com"
	@echo "  Password: admin123"

# ---------------------------------------------------------------------------
# Docker
# ---------------------------------------------------------------------------

docker-build-oss:
	./scripts/docker-build.sh oss

docker-build-doctools:
	./scripts/docker-build.sh doctools

docker-up-oss:
	docker compose -f docker-compose.dev.yml up -d

docker-down:
	docker compose -f docker-compose.dev.yml down

# ---------------------------------------------------------------------------
# Release
# ---------------------------------------------------------------------------

release-oss:
	@test -n "$(VERSION)" || (echo "Usage: make release-oss VERSION=1.2.0" && exit 1)
	./scripts/release-build.sh --version $(VERSION) --oss

# ---------------------------------------------------------------------------
# Clean
# ---------------------------------------------------------------------------

clean:
	rm -rf bin/
	cd backend && go clean ./...
	pnpm turbo clean
