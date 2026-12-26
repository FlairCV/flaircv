// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package handler

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHealthz_Returns200(t *testing.T) {
	// HealthHandler with nil pool is fine for Healthz (doesn't use DB).
	h := NewHealthHandler(nil)

	c, rec := newTestEchoContext("GET", "/healthz", "")
	err := h.Healthz(c)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, rec.Code)

	var body map[string]interface{}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, "ok", body["status"])
}

func TestHealthz_ContainsBuildInfo(t *testing.T) {
	h := NewHealthHandler(nil)

	c, rec := newTestEchoContext("GET", "/healthz", "")
	err := h.Healthz(c)
	require.NoError(t, err)

	var body map[string]interface{}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))

	// Verify all expected fields exist.
	for _, field := range []string{"status", "version", "edition", "timestamp"} {
		_, exists := body[field]
		assert.True(t, exists, "expected field %q in response", field)
	}
	// "commit" is present but may be "unknown" or omitted — check that the
	// response is valid JSON regardless.
}
