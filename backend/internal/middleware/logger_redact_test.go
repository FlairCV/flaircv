// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package middleware

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRedactLoggedPath(t *testing.T) {
	assert.Equal(t, "/s/AbCdEf0123", redactLoggedPath("/s/AbCdEf0123"), "nothing registered, nothing redacted")

	RedactPathPrefix("/s/")
	t.Cleanup(func() { redactedPathPrefixes = nil })

	assert.Equal(t, "/s/[redacted]", redactLoggedPath("/s/AbCdEfGhIjKlMnOpQrStUvWxYz0123456789_-abcde"))
	assert.Equal(t, "/api/v1/jobs/123", redactLoggedPath("/api/v1/jobs/123"))
	assert.Equal(t, "/s", redactLoggedPath("/s"))
}
