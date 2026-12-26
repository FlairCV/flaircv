// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package db embeds database migration SQL files into the Go binary
// so migrations can be run at application startup without external tools.
package db

import "embed"

// PrimaryMigrations embeds the primary database migration SQL files.
//
//go:embed migrations/primary/*.sql
var PrimaryMigrations embed.FS

// AuditMigrations holds the audit database migration SQL files. It is
// populated only in enterprise builds (see migrations_audit_enterprise.go);
// in OSS builds it stays empty and is never used because the audit database
// is an enterprise feature.
var AuditMigrations embed.FS
