// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build !enterprise

package ratelimit

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// noopLimiter always allows requests. OSS users manage rate limiting
// at the reverse proxy level (nginx, Cloudflare, Caddy, etc.).
type noopLimiter struct{}

// NewRateLimiter creates the OSS rate limiter (no-op — always allows).
func NewRateLimiter(_ *pgxpool.Pool) RateLimiter {
	return &noopLimiter{}
}

func (l *noopLimiter) Allow(_ context.Context, _ string, limit int, window time.Duration) (*Result, error) {
	return &Result{
		Allowed:   true,
		Limit:     limit,
		Remaining: limit - 1,
		ResetAt:   time.Now().Add(window).Unix(),
	}, nil
}

func (l *noopLimiter) Reset(_ context.Context, _ string) error {
	return nil
}

func (l *noopLimiter) Close() error {
	return nil
}
