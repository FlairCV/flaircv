// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package middleware

import (
	"net/http"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
)

func TestSecurityHeaders_AllHeadersSet(t *testing.T) {
	mw := SecurityHeaders()
	c, rec := newEchoContext(http.MethodGet, "/", nil)

	err := mw(func(c echo.Context) error { return nil })(c)
	assert.NoError(t, err)

	headers := rec.Header()
	assert.Equal(t, "nosniff", headers.Get("X-Content-Type-Options"))
	assert.Equal(t, "DENY", headers.Get("X-Frame-Options"))
	assert.Equal(t, "0", headers.Get("X-XSS-Protection"))
	assert.Equal(t, "strict-origin-when-cross-origin", headers.Get("Referrer-Policy"))
	assert.NotEmpty(t, headers.Get("Content-Security-Policy"))
	assert.Contains(t, headers.Get("Strict-Transport-Security"), "max-age=")
	assert.Contains(t, headers.Get("Permissions-Policy"), "camera=()")
}

func TestSecurityHeaders_CorrectValues(t *testing.T) {
	mw := SecurityHeaders()
	c, rec := newEchoContext(http.MethodGet, "/test", nil)

	err := mw(func(c echo.Context) error { return nil })(c)
	assert.NoError(t, err)

	h := rec.Header()
	assert.Equal(t, "DENY", h.Get("X-Frame-Options"))
	assert.Equal(t, "max-age=63072000; includeSubDomains; preload", h.Get("Strict-Transport-Security"))
	assert.Equal(t, "camera=(), microphone=(), geolocation=()", h.Get("Permissions-Policy"))
}

func TestSecurityHeaders_PassesThrough(t *testing.T) {
	mw := SecurityHeaders()
	c, _ := newEchoContext(http.MethodGet, "/", nil)

	handlerCalled := false
	err := mw(func(c echo.Context) error {
		handlerCalled = true
		return nil
	})(c)
	assert.NoError(t, err)
	assert.True(t, handlerCalled)
}
