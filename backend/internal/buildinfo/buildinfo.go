// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package buildinfo exposes version metadata injected at build time via
// -ldflags. When not set (e.g. during local development) Version is the code
// version below, which scripts/release-build.sh keeps in step with the web
// package.json; the other values default to "unknown" /
// "oss".
//
// Usage in ldflags:
//
//	go build -ldflags "-X github.com/flaircv/flaircv/backend/internal/buildinfo.Version=1.2.0 \
//	                    -X github.com/flaircv/flaircv/backend/internal/buildinfo.Commit=abc1234 \
//	                    -X github.com/flaircv/flaircv/backend/internal/buildinfo.BuildDate=2026-03-05T12:00:00Z \
//	                    -X github.com/flaircv/flaircv/backend/internal/buildinfo.Edition=oss"
package buildinfo

// These variables are set at build time via -ldflags.
var (
	// Version is the semantic version (e.g. "1.2.0"). The literal is the
	// code version: scripts/release-build.sh rewrites it, so keep it a plain
	// string on its own line.
	Version = "1.0.18"

	// Commit is the short git SHA of the build.
	Commit = "unknown"

	// BuildDate is the ISO-8601 timestamp of the build.
	BuildDate = "unknown"

	// Edition is "oss" or "enterprise".
	Edition = "oss"
)

// enterpriseMarker is set by an init function in enterprise builds only
// (marker_enterprise.go) and stays empty in OSS builds. It exists so release
// tooling can verify from the compiled binary which edition it is.
var enterpriseMarker string

// IsEnterpriseBuild reports whether this binary was compiled with the
// enterprise build tag.
func IsEnterpriseBuild() bool {
	return enterpriseMarker != ""
}
