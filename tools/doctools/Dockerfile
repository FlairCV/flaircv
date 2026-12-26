# Copyright 2026 FlairCV Contributors
# SPDX-License-Identifier: AGPL-3.0-or-later

# Document processing sidecar: pdftotext, antiword, headless Chromium.
# The main FlairCV backend calls this service over HTTP.

# ============================================================
# Stage 1: Build Go binary
# ============================================================
FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS builder

ARG TARGETOS
ARG TARGETARCH

WORKDIR /build

RUN apk add --no-cache git ca-certificates

COPY go.mod go.sum ./
RUN go mod download

COPY . ./

RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -ldflags="-s -w" -o /doctools ./cmd/server

# ============================================================
# Stage 2: Production image with runtime tools
# ============================================================
FROM alpine:3.21

# Runtime dependencies:
#   - poppler-utils: pdftotext for PDF text extraction
#   - antiword: text extraction from legacy .doc files
#   - chromium + deps: headless browser for PDF rendering & screenshots
#   - ca-certificates: TLS for outbound HTTPS (if templates reference external resources)
#   - tini: lightweight init for proper signal handling
RUN apk add --no-cache \
      poppler-utils \
      antiword \
      chromium nss freetype harfbuzz ttf-freefont \
      ca-certificates \
      tini

# Create non-root user
RUN addgroup -S doctools && adduser -S -G doctools doctools

ENV PORT=9090
ENV CHROME_BIN=/usr/bin/chromium-browser

COPY --from=builder /doctools /doctools

EXPOSE 9090

USER doctools:doctools

ENTRYPOINT ["/sbin/tini", "--"]
CMD ["/doctools"]
