// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build !enterprise

package server

import (
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/flaircv/flaircv/backend/internal/ai"
	"github.com/stretchr/testify/assert"
)

func TestAIProviderFailure(t *testing.T) {
	wrapped := fmt.Errorf("polishing: %w", &ai.ProviderError{Status: 401, Err: errors.New("secret detail")})

	status, msg, ok := aiProviderFailure(wrapped)

	assert.True(t, ok)
	assert.Equal(t, http.StatusBadGateway, status)
	assert.Contains(t, msg, "HTTP 401")
	assert.NotContains(t, msg, "secret detail")

	_, _, ok = aiProviderFailure(errors.New("other"))
	assert.False(t, ok)
}
