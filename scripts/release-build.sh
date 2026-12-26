#!/usr/bin/env bash
# Copyright 2026 FlairCV Contributors
# SPDX-License-Identifier: AGPL-3.0-or-later

# Builds the release images (backend, web, doctools) and optionally pushes them.

set -euo pipefail

# Definition format: name dockerfile context modes edition_agnostic
# ("oss" apps build in every mode; the last column drops the EDITION argument)
APPS=(
  "backend  Dockerfile                .              oss     false"
  "web      apps/web/Dockerfile       .              oss     false"
  "doctools tools/doctools/Dockerfile tools/doctools oss     true"
)

VERSION="" PUSH="--load" PLATFORMS=""
REGISTRY="ghcr.io"
REPO=""
MODES=()

usage() {
  cat <<EOF
Usage: $0 --version <semver> [OPTIONS]

Options:
  -h, --help           Show this help message
  --version <semver>   Version to tag (required)
  --oss                Build the Community edition images (default)
  --registry <host>    Container registry (default: ghcr.io)
  --repo <name>        Image repository within the registry
                       (default: flaircv/flaircv)
  --push               Push the built images to the registry
  --platform <list>    Target platforms, e.g. linux/amd64,linux/arm64
                       (more than one requires --push)

Before any docker command runs, the version is written into the code:
  apps/web/package.json                             ("version" field)
  backend/internal/buildinfo/buildinfo.go           (Version default)
The files are only edited, not committed.

Examples:
  # Build and load the images locally
  $0 --version 1.2.0

  # Build and push to GitHub Container Registry
  $0 --version 1.2.0 --registry ghcr.io --repo flaircv/flaircv --push
EOF
  exit 0
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    -h|--help) usage ;;
    --version) VERSION="${2#v}"; shift 2 ;;
    --oss) MODES+=("oss"); shift ;;
    --registry) REGISTRY="$2"; shift 2 ;;
    --repo) REPO="$2"; shift 2 ;;
    --push) PUSH="--push"; shift ;;
    --platform) PLATFORMS="$2"; shift 2 ;;
    *) echo "Unknown argument: $1" >&2; exit 1 ;;
  esac
done

[[ -z "$VERSION" ]] && { echo "Error: --version required"; exit 1; }
[[ ${#MODES[@]} -eq 0 ]] && MODES=("oss")
if [[ "$PLATFORMS" == *,* && "$PUSH" != "--push" ]]; then
  echo "Error: several platforms can only be built with --push" >&2
  exit 1
fi
# Semantic version, optionally with a pre-release / build suffix (1.2.0-rc.1).
# Also keeps the value safe to substitute into the files below.
if [[ ! "$VERSION" =~ ^[0-9]+\.[0-9]+\.[0-9]+([-+][0-9A-Za-z.-]+)?$ ]]; then
  echo "Error: --version must be a semantic version like 1.2.0 (got '$VERSION')" >&2
  exit 1
fi

COMMIT="$(git rev-parse --short HEAD 2>/dev/null || echo unknown)"
ROOT="$(cd "$(dirname "$0")/.." && pwd)"

# Code versions: the frontend package.json and the Go default in buildinfo. Each pattern must match exactly one line.
PACKAGE_JSONS=(apps/web/package.json)
GO_VERSION_FILE="backend/internal/buildinfo/buildinfo.go"

# set_version_line <file> <sed-match-regex> <replacement-line>
# Replaces the single line matching the regex. Writes through a temp file
# (portable across GNU and BSD sed) and keeps the file's permissions.
set_version_line() {
  local file="$1" match="$2" replacement="$3" count tmp
  count="$(grep -cE "$match" "$file" || true)"
  if [[ "$count" != "1" ]]; then
    echo "Error: expected exactly one version line in $file, found ${count:-0}" >&2
    exit 1
  fi
  tmp="$(mktemp)"
  awk -v re="$match" -v line="$replacement" '$0 ~ re { print line; next } { print }' "$file" > "$tmp"
  cat "$tmp" > "$file"
  rm -f "$tmp"
}

set_code_versions() {
  echo "==> Setting code version ${VERSION}"
  local file
  for file in "${PACKAGE_JSONS[@]}"; do
    set_version_line "${ROOT}/${file}" '^  "version": "[^"]*",$' "  \"version\": \"${VERSION}\","
    echo "    ${file}"
  done
  # $'\t': a literal tab (gofmt indentation); grep -E has no \t escape.
  set_version_line "${ROOT}/${GO_VERSION_FILE}" $'^\tVersion = "[^"]*"$' $'\t'"Version = \"${VERSION}\""
  echo "    ${GO_VERSION_FILE}"
}

set_code_versions

for mode in "${MODES[@]}"; do
  repo="${REGISTRY}/${REPO:-flaircv/flaircv}"
  ed_arg="oss"

  for app in "${APPS[@]}"; do
    read -r name dfile ctx app_modes agno <<< "$app"
    
    # Skip if app is not configured for the current mode
    if [[ "$app_modes" != "oss" && "$app_modes" != "$mode" ]]; then
      continue
    fi
    
    # Handle OSS-specific Dockerfile for web
    if [[ "$mode" == "oss" && "$name" == "web" ]]; then
      dfile="${dfile}.oss"
    fi
    
    tag="${repo}/${name}-${mode}:${VERSION}"
    
    build_args=(--build-arg "VERSION=${VERSION}" --build-arg "COMMIT=${COMMIT}")
    if [[ "$agno" == "false" ]]; then
      build_args+=(--build-arg "EDITION=$ed_arg")
    fi

    if [[ -n "$PLATFORMS" ]]; then
      build_args+=(--platform "$PLATFORMS")
    fi

    echo "==> Building ${tag}"
    docker buildx build -t "$tag" "$PUSH" "${build_args[@]}" -f "${ROOT}/${dfile}" "${ROOT}/${ctx}"
  done
done

echo "Release v${VERSION} complete!"
