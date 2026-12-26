// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build !enterprise

package middleware

import (
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBearerAuthEnforcer_PublicPathSkipsAuth(t *testing.T) {
	tm := newTestTokenManager(t)
	mw := BearerAuthEnforcer(tm, nil)

	// /healthz is in publicPaths — no token needed.
	e := echo.New()
	e.GET("/healthz", func(c echo.Context) error { return c.String(200, "ok") })
	// Set up via the Echo router so c.Path() works.
	c, _ := newEchoContext(http.MethodGet, "/healthz", nil)
	c.SetPath("/healthz")

	handlerCalled := false
	err := mw(func(c echo.Context) error {
		handlerCalled = true
		return nil
	})(c)
	assert.NoError(t, err)
	assert.True(t, handlerCalled)
}

func TestBearerAuthEnforcer_APIPathRequiresAuth(t *testing.T) {
	tm := newTestTokenManager(t)
	mw := BearerAuthEnforcer(tm, nil)

	c, _ := newEchoContext(http.MethodGet, "/api/v1/profile", nil)
	c.SetPath("/api/v1/profile")

	err := mw(func(c echo.Context) error { return nil })(c)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "missing authorization")
}

func TestBearerAuthEnforcer_APIPathWithValidToken(t *testing.T) {
	tm := newTestTokenManager(t)
	userID := uuid.New()
	tokenStr, err := tm.GenerateAccessToken(userID, "user", true)
	require.NoError(t, err)

	mw := BearerAuthEnforcer(tm, nil)
	c, _ := newEchoContext(http.MethodGet, "/api/v1/profile", map[string]string{
		"Authorization": "Bearer " + tokenStr,
	})
	c.SetPath("/api/v1/profile")

	handlerCalled := false
	err = mw(func(c echo.Context) error {
		handlerCalled = true
		return nil
	})(c)
	assert.NoError(t, err)
	assert.True(t, handlerCalled)

	ctxUserID, ok := c.Get(UserIDContextKey).(uuid.UUID)
	assert.True(t, ok)
	assert.Equal(t, userID, ctxUserID)
}

func TestBearerAuthEnforcer_NonAPIPathSkipsAuth(t *testing.T) {
	tm := newTestTokenManager(t)
	mw := BearerAuthEnforcer(tm, nil)

	c, _ := newEchoContext(http.MethodGet, "/static/app.js", nil)
	c.SetPath("/static/app.js")

	handlerCalled := false
	err := mw(func(c echo.Context) error {
		handlerCalled = true
		return nil
	})(c)
	assert.NoError(t, err)
	assert.True(t, handlerCalled)
}
