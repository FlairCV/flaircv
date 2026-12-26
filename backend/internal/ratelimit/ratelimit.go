// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package ratelimit

import (
	"context"
	"time"
)

// Result holds the outcome of a rate limit check.
type Result struct {
	Allowed   bool
	Limit     int   // Maximum requests allowed in the window.
	Remaining int   // Requests remaining in the current window.
	ResetAt   int64 // Unix timestamp when the window resets.
}

// RateLimiter defines the interface for rate limiting.
// Implementation is provided by build-tagged code.
type RateLimiter interface {
	// Allow checks whether the given key (e.g., "user:<id>" or "ip:<addr>")
	// is within its rate limit. Returns the result with limit metadata.
	Allow(ctx context.Context, key string, limit int, window time.Duration) (*Result, error)

	// Reset clears the rate limit counter for the given key.
	Reset(ctx context.Context, key string) error

	// Close releases any resources held by the rate limiter.
	Close() error
}
