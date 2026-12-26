// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build !enterprise

package service

import (
	"context"

	"github.com/flaircv/flaircv/backend/internal/repository"
	"github.com/jackc/pgx/v5/pgtype"
)

// purgeSuperadminTokens is a no-op in OSS: there is no platform admin, so the
// superadmin token table and its queries do not exist in this build.
func purgeSuperadminTokens(_ context.Context, _ *repository.Queries, _ pgtype.Interval) int64 {
	return 0
}
