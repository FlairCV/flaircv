// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"log/slog"
	"time"

	"github.com/flaircv/flaircv/backend/internal/repository"
	"github.com/jackc/pgx/v5/pgtype"
)

// TokenRetention is how long expired or revoked refresh tokens are kept before
// deletion — long enough to investigate a recent incident, short enough that
// the tables stay small.
const TokenRetention = 30 * 24 * time.Hour

// LoginChallengeRetention is how long expired login challenges are kept. They
// live for minutes and carry no session, so a day is plenty for forensics.
const LoginChallengeRetention = 24 * time.Hour

// tokenCleanupInterval is how often the purge runs. Refresh tokens accumulate
// steadily (every rotation inserts a row), but nothing depends on prompt
// deletion, so once every six hours is ample.
const tokenCleanupInterval = 6 * time.Hour

// TokenCleanupWorker periodically deletes refresh tokens that can no longer
// authenticate anyone. Without it both token tables grow without bound: rows
// are only ever soft-revoked, and an active user mints one every 15 minutes.
type TokenCleanupWorker struct {
	queries *repository.Queries
}

// NewTokenCleanupWorker creates the worker.
func NewTokenCleanupWorker(queries *repository.Queries) *TokenCleanupWorker {
	return &TokenCleanupWorker{queries: queries}
}

// Run purges once at startup and then on a fixed interval until ctx is done.
func (w *TokenCleanupWorker) Run(ctx context.Context) {
	ticker := time.NewTicker(tokenCleanupInterval)
	defer ticker.Stop()

	w.purge(ctx)

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.purge(ctx)
		}
	}
}

// purge deletes stale rows from both token tables. Failures are logged and
// retried on the next tick — this is housekeeping and must never be fatal.
func (w *TokenCleanupWorker) purge(ctx context.Context) {
	retention := pgtype.Interval{
		Microseconds: int64(TokenRetention / time.Microsecond),
		Valid:        true,
	}

	userRows, err := w.queries.DeleteStaleRefreshTokens(ctx, retention)
	if err != nil {
		slog.Error("failed to purge stale refresh tokens", slog.String("error", err.Error()))
	}

	// Superadmin tokens exist only in the enterprise edition; the OSS build
	// supplies a no-op (see token_cleanup_oss.go).
	adminRows := purgeSuperadminTokens(ctx, w.queries, retention)

	challengeRows, err := w.queries.DeleteStaleLoginChallenges(ctx, pgtype.Interval{
		Microseconds: int64(LoginChallengeRetention / time.Microsecond),
		Valid:        true,
	})
	if err != nil {
		slog.Error("failed to purge stale login challenges", slog.String("error", err.Error()))
	}

	if userRows > 0 || adminRows > 0 || challengeRows > 0 {
		slog.Info("purged stale auth tokens",
			slog.Int64("user_tokens", userRows),
			slog.Int64("superadmin_tokens", adminRows),
			slog.Int64("login_challenges", challengeRows),
		)
	}
}
