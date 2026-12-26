#!/usr/bin/env bash
# Copyright 2026 FlairCV Contributors
# SPDX-License-Identifier: AGPL-3.0-or-later

# Build Docker images for FlairCV.
#
# Usage:
#   ./scripts/docker-build.sh [OPTIONS] [TARGETS...]
#
# Targets:
#   oss          Build the application image (default if no targets specified)
#   doctools     Build the doctools sidecar image
#   all          Build all images
#
# Options:
#   --push              Push images to the registry after building
#   --registry NAME     Container registry (default: ghcr.io)
#   --repo NAME         Image repository (default: flaircv/flaircv)
#   --tag TAG           Image tag suffix (default: latest)
#   --no-cache          Build without Docker layer cache
#   -h, --help          Show this help message
#
# Examples:
#   ./scripts/docker-build.sh
#   ./scripts/docker-build.sh all --push --tag v1.2.0
#   ./scripts/docker-build.sh oss --tag "$(git rev-parse --short HEAD)"

set -euo pipefail

# ── Defaults ────────────────────────────────────────────────
REGISTRY="ghcr.io"
REPO="flaircv/flaircv"
TAG="latest"
VERSION="dev"
PUSH=false
NO_CACHE=""
TARGETS=()
COMMIT="$(git rev-parse --short HEAD 2>/dev/null || echo unknown)"

# ── Colors (disabled if not a terminal) ─────────────────────
if [ -t 1 ]; then
  BOLD='\033[1m'
  GREEN='\033[0;32m'
  BLUE='\033[0;34m'
  RED='\033[0;31m'
  RESET='\033[0m'
else
  BOLD="" GREEN="" BLUE="" RED="" RESET=""
fi

info()  { printf "${BLUE}==>${RESET} ${BOLD}%s${RESET}\n" "$*"; }
ok()    { printf "${GREEN}  ✓${RESET} %s\n" "$*"; }
err()   { printf "${RED}Error:${RESET} %s\n" "$*" >&2; }

# ── Parse arguments ─────────────────────────────────────────
usage() {
  awk 'NR>5 && !/^#/{exit} NR>5' "$0" | sed 's/^# \?//'
  exit 0
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    -h|--help)     usage ;;
    --push)        PUSH=true; shift ;;
    --registry)    REGISTRY="$2"; shift 2 ;;
    --repo)        REPO="$2"; shift 2 ;;
    --tag)         TAG="$2"; shift 2 ;;
    --version)     VERSION="$2"; shift 2 ;;
    --no-cache)    NO_CACHE="--no-cache"; shift ;;
    oss|doctools|all)
                   TARGETS+=("$1"); shift ;;
    *)             err "Unknown argument: $1"; usage ;;
  esac
done

# Default to oss if no targets given.
if [[ ${#TARGETS[@]} -eq 0 ]]; then
  TARGETS=("oss")
fi

# Expand "all" into the concrete targets.
expanded=()
for t in "${TARGETS[@]}"; do
  if [[ "$t" == "all" ]]; then
    expanded+=("oss" "doctools")
  else
    expanded+=("$t")
  fi
done
# De-duplicate while preserving order.
declare -A seen
TARGETS=()
for t in "${expanded[@]}"; do
  if [[ -z "${seen[$t]:-}" ]]; then
    seen[$t]=1
    TARGETS+=("$t")
  fi
done

# ── Resolve project root ────────────────────────────────────
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

# ── Image names ─────────────────────────────────────────────
image_name() {
  local edition="$1"
  if [[ "$edition" == "doctools" ]]; then
    echo "${REGISTRY}/${REPO}-doctools:${TAG}"
  else
    echo "${REGISTRY}/${REPO}:${edition}-${TAG}"
  fi
}

# ── Build functions ─────────────────────────────────────────
build_app_image() {
  local edition="$1"
  local img
  img="$(image_name "$edition")"

  info "Building ${edition} image → ${img}"

  docker build \
    ${NO_CACHE} \
    --build-arg "EDITION=${edition}" \
    --build-arg "VERSION=${VERSION}" \
    --build-arg "COMMIT=${COMMIT}" \
    -t "$img" \
    -t "flaircv:${edition}" \
    "$ROOT"

  ok "${edition} image built"
}

build_doctools_image() {
  local img
  img="$(image_name "doctools")"

  info "Building doctools image → ${img}"

  docker build \
    ${NO_CACHE} \
    -f "$ROOT/tools/doctools/Dockerfile" \
    -t "$img" \
    -t "flaircv:doctools" \
    "$ROOT/tools/doctools"

  ok "doctools image built"
}

push_image() {
  local name="$1"
  local img
  img="$(image_name "$name")"
  info "Pushing ${img}"
  docker push "$img"
  ok "pushed ${img}"
}

# ── Main ────────────────────────────────────────────────────
printf "\n${BOLD}FlairCV Docker Build${RESET}\n"
printf "  targets:  %s\n" "${TARGETS[*]}"
printf "  tag:      %s\n" "${TAG}"
printf "  registry: %s/%s\n" "${REGISTRY}" "${REPO}"
printf "  push:     %s\n\n" "${PUSH}"

failed=0

for target in "${TARGETS[@]}"; do
  case "$target" in
    oss)
      if ! build_app_image "$target"; then
        err "Failed to build ${target} image"
        failed=1
      fi
      ;;
    doctools)
      if ! build_doctools_image; then
        err "Failed to build doctools image"
        failed=1
      fi
      ;;
  esac
done

if [[ "$failed" -ne 0 ]]; then
  err "One or more builds failed"
  exit 1
fi

# Push if requested.
if [[ "$PUSH" == true ]]; then
  printf "\n"
  for target in "${TARGETS[@]}"; do
    if ! push_image "$target"; then
      err "Failed to push ${target} image"
      failed=1
    fi
  done
fi

if [[ "$failed" -ne 0 ]]; then
  err "One or more pushes failed"
  exit 1
fi

# Summary.
printf "\n${GREEN}${BOLD}Build complete.${RESET}\n"
for target in "${TARGETS[@]}"; do
  printf "  %s  %s\n" "$(image_name "$target")" "(flaircv:${target})"
done
printf "\n"
