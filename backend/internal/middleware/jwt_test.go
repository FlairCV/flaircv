// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flaircv/flaircv/backend/internal/pkg/token"
)

const testSecret = "this-is-a-very-secure-secret-key-for-testing-purposes"

func newTestTokenManager(t *testing.T) *token.Manager {
	t.Helper()
	m, err := token.NewManager(testSecret, 15*time.Minute)
	require.NoError(t, err)
	return m
}

func newEchoContext(method, path string, headers map[string]string) (echo.Context, *httptest.ResponseRecorder) {
	e := echo.New()
	req := httptest.NewRequest(method, path, nil)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	return c, rec
}

// --- JWTAuth ---

func TestJWTAuth_ValidToken(t *testing.T) {
	tm := newTestTokenManager(t)
	userID := uuid.New()
	tokenStr, err := tm.GenerateAccessToken(userID, "user", true)
	require.NoError(t, err)

	mw := JWTAuth(tm)
	c, _ := newEchoContext(http.MethodGet, "/api/v1/profile", map[string]string{
		"Authorization": "Bearer " + tokenStr,
	})

	handlerCalled := false
	handler := func(c echo.Context) error {
		handlerCalled = true
		return nil
	}

	err = mw(handler)(c)
	assert.NoError(t, err)
	assert.True(t, handlerCalled)

	ctxUserID, ok := c.Get(UserIDContextKey).(uuid.UUID)
	assert.True(t, ok)
	assert.Equal(t, userID, ctxUserID)
}

func TestJWTAuth_MissingHeader(t *testing.T) {
	tm := newTestTokenManager(t)
	mw := JWTAuth(tm)
	c, _ := newEchoContext(http.MethodGet, "/api/v1/profile", nil)

	err := mw(func(c echo.Context) error { return nil })(c)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "missing")
}

func TestJWTAuth_InvalidFormat(t *testing.T) {
	tm := newTestTokenManager(t)
	mw := JWTAuth(tm)
	c, _ := newEchoContext(http.MethodGet, "/api/v1/profile", map[string]string{
		"Authorization": "Basic dXNlcjpwYXNz",
	})

	err := mw(func(c echo.Context) error { return nil })(c)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid")
}

func TestJWTAuth_ExpiredToken(t *testing.T) {
	tm, err := token.NewManager(testSecret, 1*time.Millisecond)
	require.NoError(t, err)

	tokenStr, err := tm.GenerateAccessToken(uuid.New(), "user", true)
	require.NoError(t, err)
	time.Sleep(10 * time.Millisecond)

	mw := JWTAuth(tm)
	c, _ := newEchoContext(http.MethodGet, "/api/v1/profile", map[string]string{
		"Authorization": "Bearer " + tokenStr,
	})

	err = mw(func(c echo.Context) error { return nil })(c)
	require.Error(t, err)
}

func TestJWTAuth_MalformedToken(t *testing.T) {
	tm := newTestTokenManager(t)
	mw := JWTAuth(tm)
	c, _ := newEchoContext(http.MethodGet, "/api/v1/profile", map[string]string{
		"Authorization": "Bearer garbage-token-value",
	})

	err := mw(func(c echo.Context) error { return nil })(c)
	require.Error(t, err)
}

// --- GetUserID ---

func TestGetUserID_SetInContext(t *testing.T) {
	c, _ := newEchoContext(http.MethodGet, "/", nil)
	expected := uuid.New()
	c.Set(UserIDContextKey, expected)

	result, err := GetUserID(c)
	require.NoError(t, err)
	assert.Equal(t, expected, result)
}

func TestGetUserID_NotSet(t *testing.T) {
	c, _ := newEchoContext(http.MethodGet, "/", nil)

	_, err := GetUserID(c)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not authenticated")
}
