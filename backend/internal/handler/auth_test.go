// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package handler

import (
	"errors"
	"net/http"
	"testing"

	"github.com/flaircv/flaircv/backend/internal/domain"
	"github.com/flaircv/flaircv/backend/internal/service"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newTestAuthHandler creates an AuthHandler with real OSS RecaptchaService
// but nil AuthService. This allows testing the HTTP binding/validation layer.
// With nil AuthService, methods on the nil pointer still work for validation
// paths that don't dereference the receiver (e.g., empty email check).
func newTestAuthHandler() *AuthHandler {
	recaptcha := service.NewRecaptchaService()
	return NewAuthHandler(nil, recaptcha)
}

func TestLogin_EmptyBody(t *testing.T) {
	h := newTestAuthHandler()
	// Empty body with no Content-Type: Bind succeeds with zero values,
	// then service.Login validates and returns domain.ErrValidation.
	c, _ := newTestEchoContext("POST", "/api/v1/auth/login", "")
	err := h.Login(c)
	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrValidation), "expected ErrValidation, got: %v", err)
}

func TestLogin_InvalidJSON(t *testing.T) {
	h := newTestAuthHandler()
	c, _ := newTestEchoContext("POST", "/api/v1/auth/login", "{invalid json")
	err := h.Login(c)
	require.Error(t, err)

	var httpErr *echo.HTTPError
	require.ErrorAs(t, err, &httpErr)
	assert.Equal(t, http.StatusBadRequest, httpErr.Code)
}

func TestLogin_MissingEmail(t *testing.T) {
	h := newTestAuthHandler()
	c, _ := newTestEchoContext("POST", "/api/v1/auth/login", `{"password":"secret"}`)
	err := h.Login(c)
	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrValidation), "expected ErrValidation, got: %v", err)
}

func TestLogin_MissingPassword(t *testing.T) {
	h := newTestAuthHandler()
	c, _ := newTestEchoContext("POST", "/api/v1/auth/login", `{"email":"user@example.com"}`)
	err := h.Login(c)
	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrValidation), "expected ErrValidation, got: %v", err)
}

func TestRefresh_EmptyBody(t *testing.T) {
	h := newTestAuthHandler()
	// Empty body: Bind succeeds with zero RefreshToken (""), then
	// service.RefreshToken validates and returns domain.ErrValidation.
	c, _ := newTestEchoContext("POST", "/api/v1/auth/refresh", "")
	err := h.RefreshToken(c)
	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrValidation), "expected ErrValidation, got: %v", err)
}

func TestRefresh_InvalidJSON(t *testing.T) {
	h := newTestAuthHandler()
	c, _ := newTestEchoContext("POST", "/api/v1/auth/refresh", "{bad")
	err := h.RefreshToken(c)
	require.Error(t, err)

	var httpErr *echo.HTTPError
	require.ErrorAs(t, err, &httpErr)
	assert.Equal(t, http.StatusBadRequest, httpErr.Code)
}

func TestLogout_EmptyBody(t *testing.T) {
	h := newTestAuthHandler()
	// Empty body: Bind succeeds with zero RefreshToken (""), then
	// service.Logout validates and returns domain.ErrValidation.
	c, _ := newTestEchoContext("POST", "/api/v1/auth/logout", "")
	err := h.Logout(c)
	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrValidation), "expected ErrValidation, got: %v", err)
}

func TestLogout_InvalidJSON(t *testing.T) {
	h := newTestAuthHandler()
	c, _ := newTestEchoContext("POST", "/api/v1/auth/logout", "{bad")
	err := h.Logout(c)
	require.Error(t, err)

	var httpErr *echo.HTTPError
	require.ErrorAs(t, err, &httpErr)
	assert.Equal(t, http.StatusBadRequest, httpErr.Code)
}
