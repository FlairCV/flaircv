// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package middleware

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"

	"github.com/flaircv/flaircv/backend/internal/ratelimit"
)

// mockRateLimiter is a mock for testing rate limit middleware.
type mockRateLimiter struct {
	allowFunc func(ctx context.Context, key string, limit int, window time.Duration) (*ratelimit.Result, error)
}

func (m *mockRateLimiter) Allow(ctx context.Context, key string, limit int, window time.Duration) (*ratelimit.Result, error) {
	return m.allowFunc(ctx, key, limit, window)
}
func (m *mockRateLimiter) Reset(_ context.Context, _ string) error { return nil }
func (m *mockRateLimiter) Close() error                            { return nil }

func TestRateLimitMiddleware_SetsHeaders(t *testing.T) {
	limiter := &mockRateLimiter{
		allowFunc: func(_ context.Context, _ string, limit int, _ time.Duration) (*ratelimit.Result, error) {
			return &ratelimit.Result{
				Allowed:   true,
				Limit:     limit,
				Remaining: limit - 1,
				ResetAt:   time.Now().Add(1 * time.Minute).Unix(),
			}, nil
		},
	}
	cfg := DefaultRateLimitConfig()
	mw := RateLimitMiddleware(limiter, cfg)

	c, rec := newEchoContext(http.MethodGet, "/api/v1/profile", nil)

	err := mw(func(c echo.Context) error {
		return c.String(http.StatusOK, "ok")
	})(c)
	assert.NoError(t, err)

	assert.NotEmpty(t, rec.Header().Get("X-RateLimit-Limit"))
	assert.NotEmpty(t, rec.Header().Get("X-RateLimit-Remaining"))
	assert.NotEmpty(t, rec.Header().Get("X-RateLimit-Reset"))
}

func TestRateLimitMiddleware_AllowedRequest(t *testing.T) {
	limiter := &mockRateLimiter{
		allowFunc: func(_ context.Context, _ string, limit int, _ time.Duration) (*ratelimit.Result, error) {
			return &ratelimit.Result{Allowed: true, Limit: limit, Remaining: limit - 1, ResetAt: time.Now().Add(time.Minute).Unix()}, nil
		},
	}
	mw := RateLimitMiddleware(limiter, DefaultRateLimitConfig())
	c, rec := newEchoContext(http.MethodGet, "/api/v1/profile", nil)

	handlerCalled := false
	err := mw(func(c echo.Context) error {
		handlerCalled = true
		return c.String(http.StatusOK, "ok")
	})(c)
	assert.NoError(t, err)
	assert.True(t, handlerCalled)
	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestRateLimitMiddleware_BlockedRequest(t *testing.T) {
	limiter := &mockRateLimiter{
		allowFunc: func(_ context.Context, _ string, limit int, _ time.Duration) (*ratelimit.Result, error) {
			return &ratelimit.Result{Allowed: false, Limit: limit, Remaining: 0, ResetAt: time.Now().Add(30 * time.Second).Unix()}, nil
		},
	}
	mw := RateLimitMiddleware(limiter, DefaultRateLimitConfig())
	c, rec := newEchoContext(http.MethodGet, "/api/v1/profile", nil)

	err := mw(func(c echo.Context) error {
		return c.String(http.StatusOK, "should not reach")
	})(c)
	assert.NoError(t, err) // middleware handles the 429 response directly
	assert.Equal(t, http.StatusTooManyRequests, rec.Code)
	assert.NotEmpty(t, rec.Header().Get("Retry-After"))
}

func TestRateLimitMiddleware_LimiterError_FailsOpen(t *testing.T) {
	limiter := &mockRateLimiter{
		allowFunc: func(_ context.Context, _ string, _ int, _ time.Duration) (*ratelimit.Result, error) {
			return nil, errors.New("redis connection failed")
		},
	}
	mw := RateLimitMiddleware(limiter, DefaultRateLimitConfig())
	c, _ := newEchoContext(http.MethodGet, "/api/v1/profile", nil)

	handlerCalled := false
	err := mw(func(c echo.Context) error {
		handlerCalled = true
		return nil
	})(c)
	assert.NoError(t, err)
	assert.True(t, handlerCalled, "should fail open and call handler")
}

func TestRateLimitMiddleware_UsesUserIDAsKey(t *testing.T) {
	userID := uuid.New()
	var capturedKey string

	limiter := &mockRateLimiter{
		allowFunc: func(_ context.Context, key string, limit int, _ time.Duration) (*ratelimit.Result, error) {
			capturedKey = key
			return &ratelimit.Result{Allowed: true, Limit: limit, Remaining: limit - 1, ResetAt: time.Now().Add(time.Minute).Unix()}, nil
		},
	}
	mw := RateLimitMiddleware(limiter, DefaultRateLimitConfig())
	c, _ := newEchoContext(http.MethodGet, "/api/v1/profile", nil)
	c.Set(UserIDContextKey, userID)

	_ = mw(func(c echo.Context) error { return nil })(c)
	assert.Contains(t, capturedKey, "user:")
	assert.Contains(t, capturedKey, userID.String())
}

func TestRateLimitMiddleware_UsesIPAsFallback(t *testing.T) {
	var capturedKey string

	limiter := &mockRateLimiter{
		allowFunc: func(_ context.Context, key string, limit int, _ time.Duration) (*ratelimit.Result, error) {
			capturedKey = key
			return &ratelimit.Result{Allowed: true, Limit: limit, Remaining: limit - 1, ResetAt: time.Now().Add(time.Minute).Unix()}, nil
		},
	}
	mw := RateLimitMiddleware(limiter, DefaultRateLimitConfig())
	c, _ := newEchoContext(http.MethodGet, "/api/v1/profile", nil)
	// No user_id set — should fall back to IP.

	_ = mw(func(c echo.Context) error { return nil })(c)
	assert.Contains(t, capturedKey, "ip:")
}
