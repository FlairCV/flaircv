// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package middleware

import (
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
)

func TestRequestID_GeneratesWhenMissing(t *testing.T) {
	mw := RequestID()
	c, rec := newEchoContext(http.MethodGet, "/", nil)

	err := mw(func(c echo.Context) error { return nil })(c)
	assert.NoError(t, err)

	rid := rec.Header().Get(RequestIDHeader)
	assert.NotEmpty(t, rid)
}

func TestRequestID_PreservesExisting(t *testing.T) {
	existing := "my-custom-request-id-123"
	mw := RequestID()
	c, rec := newEchoContext(http.MethodGet, "/", map[string]string{
		RequestIDHeader: existing,
	})

	err := mw(func(c echo.Context) error { return nil })(c)
	assert.NoError(t, err)

	assert.Equal(t, existing, rec.Header().Get(RequestIDHeader))
}

func TestRequestID_ValidUUIDFormat(t *testing.T) {
	mw := RequestID()
	c, rec := newEchoContext(http.MethodGet, "/", nil)

	err := mw(func(c echo.Context) error { return nil })(c)
	assert.NoError(t, err)

	rid := rec.Header().Get(RequestIDHeader)
	_, err = uuid.Parse(rid)
	assert.NoError(t, err, "generated request ID should be a valid UUID")
}

func TestRequestID_SetInContext(t *testing.T) {
	mw := RequestID()
	c, _ := newEchoContext(http.MethodGet, "/", nil)

	var ctxID string
	err := mw(func(c echo.Context) error {
		ctxID, _ = c.Get(RequestIDContextKey).(string)
		return nil
	})(c)
	assert.NoError(t, err)
	assert.NotEmpty(t, ctxID)
}
