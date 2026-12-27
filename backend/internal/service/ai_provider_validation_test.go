// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/flaircv/flaircv/backend/internal/ai"
)

func TestKeyValidationFailure(t *testing.T) {
	for status, want := range map[int]string{
		0:   "could not reach the AI provider",
		401: "check that the key is correct",
		403: "check that the key is correct",
		404: "answered HTTP 404",
	} {
		err := fmt.Errorf("validation: %w", &ai.ProviderError{Status: status, Err: errors.New("boom")})
		assert.Contains(t, keyValidationFailure(err), want, "status %d", status)
	}
}
