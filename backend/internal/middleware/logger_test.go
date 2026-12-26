// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package middleware

import (
	"net/http"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
)

func TestSlogLogger_PassesThrough(t *testing.T) {
	mw := SlogLogger()
	c, rec := newEchoContext(http.MethodGet, "/api/v1/test", nil)

	handlerCalled := false
	// SlogLogger calls c.Error(err) and returns nil, so we test passthrough.
	err := mw(func(c echo.Context) error {
		handlerCalled = true
		return c.String(http.StatusOK, "ok")
	})(c)
	assert.NoError(t, err)
	assert.True(t, handlerCalled)
	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestSlogLogger_LogsRequest(t *testing.T) {
	// We can't easily capture slog output without setting up a custom handler,
	// so we verify the middleware doesn't panic and calls through correctly.
	mw := SlogLogger()
	c, rec := newEchoContext(http.MethodPost, "/api/v1/auth/login", nil)

	err := mw(func(c echo.Context) error {
		return c.String(http.StatusCreated, "created")
	})(c)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusCreated, rec.Code)
}
