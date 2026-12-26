# Copyright 2026 FlairCV Contributors
# SPDX-License-Identifier: AGPL-3.0-or-later

# Multi-stage Dockerfile for the FlairCV backend (API and worker).
# The web app is a separate nginx image built from apps/web/Dockerfile
# (apps/web/Dockerfile.oss for the OSS tree); this image does not serve it.
# Build args:
#   EDITION: oss (default) | enterprise
#   VERSION: semantic version string (default: dev)
#   COMMIT:  short git SHA (default: unknown)
#   MODE: api (default) | worker (set at runtime via env var)

# ============================================================
# Stage 1: Build Go backend
# ============================================================
# Runs on the build machine and cross-compiles, so no emulation is needed here.
FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS go-builder

ARG TARGETOS
ARG TARGETARCH

ARG EDITION=oss
ARG VERSION=dev
ARG COMMIT=unknown

WORKDIR /build

# Install build dependencies
RUN apk add --no-cache git ca-certificates

# Copy Go module files first for better caching
COPY backend/go.mod backend/go.sum ./
RUN go mod download

# Copy the rest of the backend code
COPY backend/ ./
COPY api/ ../api/

# internal/api/*.gen.go is gitignored, so a clean checkout does not carry it.
# Keep the version in sync with OAPI_CODEGEN_VERSION in the Makefile — @latest
# has already produced code the pinned runtime could not compile once.
ARG OAPI_CODEGEN_VERSION=v2.4.1
RUN go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@${OAPI_CODEGEN_VERSION} \
      --config=oapi-codegen.yaml ../api/openapi.yaml

# Build the binary with version metadata baked in via ldflags.
RUN export CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH && \
    BUILD_DATE=$(date -u +%Y-%m-%dT%H:%M:%SZ) && \
    LDFLAGS="-s -w \
      -X github.com/flaircv/flaircv/backend/internal/buildinfo.Version=${VERSION} \
      -X github.com/flaircv/flaircv/backend/internal/buildinfo.Commit=${COMMIT} \
      -X github.com/flaircv/flaircv/backend/internal/buildinfo.BuildDate=${BUILD_DATE} \
      -X github.com/flaircv/flaircv/backend/internal/buildinfo.Edition=${EDITION}" && \
    if [ "$EDITION" = "enterprise" ]; then \
      go build -tags enterprise -ldflags="$LDFLAGS" -o /flaircv ./cmd/server; \
    else \
      go build -ldflags="$LDFLAGS" -o /flaircv ./cmd/server; \
    fi

# ============================================================
# Stage 2: Production image
# ============================================================
FROM alpine:3.25

# Install runtime dependencies:
#   - git: git-backed template management (enterprise)
#   - ca-certificates: TLS for outbound HTTPS calls
#   - tini: lightweight init for proper signal handling
#
# Document processing tools (pdftotext, antiword, Chromium) run in the
# separate doctools sidecar container — see tools/doctools/Dockerfile.
RUN apk add --no-cache \
      git \
      ca-certificates \
      tini

# Create non-root user
RUN addgroup -S flaircv && adduser -S -G flaircv flaircv

# Default to API mode; override with MODE=worker for worker pods
ENV MODE=api
ENV PORT=8080

COPY --from=go-builder /flaircv /flaircv

# Health check port
EXPOSE 8080

USER flaircv:flaircv

ENTRYPOINT ["/sbin/tini", "--"]
CMD ["/flaircv"]
