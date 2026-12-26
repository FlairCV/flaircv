// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package middleware

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/flaircv/flaircv/backend/internal/ratelimit"
	"github.com/labstack/echo/v4"
)

// RateLimitConfig configures the rate limiting middleware.
type RateLimitConfig struct {
	// Requests per window for authenticated users (keyed by user ID).
	UserLimit int
	// Requests per window for unauthenticated requests (keyed by IP).
	IPLimit int
	// Window duration.
	Window time.Duration
}

// DefaultRateLimitConfig returns sensible defaults: 500 req/min for users, 150 req/min for IPs.
func DefaultRateLimitConfig() RateLimitConfig {
	return RateLimitConfig{
		UserLimit: 500,
		IPLimit:   150,
		Window:    1 * time.Minute,
	}
}

// RateLimitMiddleware returns middleware that enforces rate limits.
// Authenticated requests are keyed by user ID; unauthenticated by IP address.
// Sets standard X-RateLimit-* response headers on every response.
func RateLimitMiddleware(limiter ratelimit.RateLimiter, cfg RateLimitConfig) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			// Determine rate limit key and limit.
			var key string
			var limit int

			userID, err := GetUserID(c)
			if err == nil {
				// Authenticated user — rate limit by user ID.
				key = "user:" + userID.String()
				limit = cfg.UserLimit
			} else {
				// Unauthenticated — rate limit by IP address.
				ip := c.RealIP()
				// Normalize IPv6 localhost.
				if ip == "::1" {
					ip = "127.0.0.1"
				}
				key = "ip:" + ip
				limit = cfg.IPLimit
			}

			result, err := limiter.Allow(c.Request().Context(), key, limit, cfg.Window)
			if err != nil {
				// Rate limiter error — fail open (allow the request but log).
				// Don't block users because of a rate limiter bug.
				return next(c)
			}

			// Set X-RateLimit-* headers.
			c.Response().Header().Set("X-RateLimit-Limit", fmt.Sprintf("%d", result.Limit))
			c.Response().Header().Set("X-RateLimit-Remaining", fmt.Sprintf("%d", result.Remaining))
			c.Response().Header().Set("X-RateLimit-Reset", fmt.Sprintf("%d", result.ResetAt))

			if !result.Allowed {
				retryAfter := result.ResetAt - time.Now().Unix()
				if retryAfter < 1 {
					retryAfter = 1
				}
				c.Response().Header().Set("Retry-After", fmt.Sprintf("%d", retryAfter))

				return c.JSON(http.StatusTooManyRequests, map[string]interface{}{
					"error": map[string]interface{}{
						"code":    "rate_limit_exceeded",
						"message": "Too many requests. Please try again later.",
					},
				})
			}

			return next(c)
		}
	}
}

// isPublicPath checks if the request path is a public path that should
// still get rate limited (just keyed by IP instead of user).
// This is separate from the auth enforcer's publicPaths check.
func isPublicPath(path string) bool {
	return strings.HasPrefix(path, "/healthz") ||
		strings.HasPrefix(path, "/readyz")
}
