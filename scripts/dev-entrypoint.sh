#!/bin/sh
# Copyright 2026 FlairCV Contributors
# SPDX-License-Identifier: AGPL-3.0-or-later

# Dev entrypoint: waits for databases, then starts the server (which runs the
# migrations).
# Used by the dev compose files for the backend service.
#

set -e

# Install git if not present (needed for git-backed template management).
# The dev compose bakes git into the image and runs this as the host user,
# so apk (which needs root) is only a fallback.
if ! command -v git >/dev/null 2>&1; then
  if [ "$(id -u)" -ne 0 ]; then
    echo "==> WARNING: git not found and not running as root — skipping install (template git sync will be unavailable)."
  else
    echo "==> Installing git..."
    apk add --no-cache git >/dev/null 2>&1
    echo "==> git installed."
  fi
fi

# Document processing tools (pdftotext, antiword, Chromium) now run in the
# doctools sidecar container. The backend calls it over HTTP.

# Wait for database TCP ports to be reachable (lightweight check, no pg_isready needed).
echo "==> Waiting for primary database at ${DB_HOST}:${DB_PORT:-5432}..."
while ! nc -z "$DB_HOST" "${DB_PORT:-5432}" 2>/dev/null; do
  sleep 1
done
echo "==> Primary database is reachable."

# Small extra delay to ensure Postgres is accepting connections (not just TCP).
sleep 2

# Migrations: the server applies pending migrations itself
# at startup (backend/internal/migrate, golang-migrate at the version pinned
# in backend/go.mod), and stops with an error if one fails. No separate step.

# server.gen.go is gitignored: create it on a clean checkout and refresh it when
# the spec changes. Keep the version in sync with the Makefile.
if [ ! -f internal/api/server.gen.go ] || [ ../api/openapi.yaml -nt internal/api/server.gen.go ]; then
  echo "==> Generating Go API code..."
  # The generator is not in go.sum, so Go verifies it against the checksum
  # database, whose state lives in $GOPATH/pkg/sumdb: not writable here when the
  # container runs as the host user.
  GOMODCACHE="$(go env GOMODCACHE)" GOPATH=/tmp/go \
    go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@v2.4.1 \
    --config=oapi-codegen.yaml ../api/openapi.yaml
fi

echo "==> Starting FlairCV server..."
exec go run ./cmd/server
