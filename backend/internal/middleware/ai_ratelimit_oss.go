// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build !enterprise

package middleware

import (
	"time"

	"github.com/labstack/echo/v4"

	"github.com/flaircv/flaircv/backend/internal/ratelimit"
)

// AIRateLimitConfig configures the AI-specific rate limiter.
// This is a no-op — self-hosters manage limits externally.
type AIRateLimitConfig struct {
	Limit  int
	Window time.Duration
}

// DefaultAIRateLimitConfig returns the default configuration (no-op).
func DefaultAIRateLimitConfig() AIRateLimitConfig {
	return AIRateLimitConfig{
		Limit:  150,
		Window: 1 * time.Hour,
	}
}

// AIRateLimitMiddleware is a no-op pass-through.
func AIRateLimitMiddleware(_ ratelimit.RateLimiter, _ AIRateLimitConfig) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return next
	}
}
