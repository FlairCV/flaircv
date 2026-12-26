// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build !enterprise

package ratelimit

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNoopLimiter_AlwaysAllowed(t *testing.T) {
	limiter := NewRateLimiter(nil)
	result, err := limiter.Allow(context.Background(), "user:123", 100, time.Minute)
	require.NoError(t, err)
	assert.True(t, result.Allowed)
}

func TestNoopLimiter_RemainingIsLimitMinusOne(t *testing.T) {
	limiter := NewRateLimiter(nil)
	result, err := limiter.Allow(context.Background(), "ip:1.2.3.4", 500, time.Minute)
	require.NoError(t, err)
	assert.Equal(t, 499, result.Remaining)
	assert.Equal(t, 500, result.Limit)
}

func TestNoopLimiter_ResetReturnsNil(t *testing.T) {
	limiter := NewRateLimiter(nil)
	err := limiter.Reset(context.Background(), "user:123")
	assert.NoError(t, err)
}

func TestNoopLimiter_CloseReturnsNil(t *testing.T) {
	limiter := NewRateLimiter(nil)
	err := limiter.Close()
	assert.NoError(t, err)
}
