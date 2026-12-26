// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package domain

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

var allSentinelErrors = []error{
	ErrNotFound,
	ErrDuplicate,
	ErrForbidden,
	ErrValidation,
	ErrConflict,
	ErrUnauthorized,
	ErrInsufficientCredits,
	ErrNotAvailable,
	ErrRateLimited,
	ErrEmailNotVerified,
	ErrInternal,
}

func TestSentinelErrors_AllDefined(t *testing.T) {
	for _, err := range allSentinelErrors {
		assert.NotNil(t, err)
	}
	assert.Len(t, allSentinelErrors, 11, "expected exactly 11 sentinel errors")
}

func TestSentinelErrors_HaveNonEmptyMessages(t *testing.T) {
	for _, err := range allSentinelErrors {
		assert.NotEmpty(t, err.Error(), "sentinel error should have a non-empty message")
	}
}

func TestSentinelErrors_AreDistinct(t *testing.T) {
	for i, a := range allSentinelErrors {
		for j, b := range allSentinelErrors {
			if i != j {
				assert.False(t, errors.Is(a, b),
					"sentinel errors %q and %q should be distinct", a, b)
			}
		}
	}
}

func TestSentinelErrors_Wrapping(t *testing.T) {
	for _, sentinel := range allSentinelErrors {
		wrapped := fmt.Errorf("some detail: %w", sentinel)
		assert.True(t, errors.Is(wrapped, sentinel),
			"wrapped error should still match sentinel %q via errors.Is", sentinel)
	}
}
