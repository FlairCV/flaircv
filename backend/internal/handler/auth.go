// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package handler

import (
	"net/http"
	"time"

	"github.com/flaircv/flaircv/backend/internal/api"
	"github.com/flaircv/flaircv/backend/internal/service"
	"github.com/labstack/echo/v4"
	openapi_types "github.com/oapi-codegen/runtime/types"
)

// AuthHandler implements the auth-related methods of api.ServerInterface.
// It delegates business logic to the auth service; this layer only handles
// HTTP request parsing, validation, and response writing.
type AuthHandler struct {
	authService      *service.AuthService
	recaptchaService *service.RecaptchaService
}

// NewAuthHandler creates a new auth handler.
func NewAuthHandler(authService *service.AuthService, recaptchaService *service.RecaptchaService) *AuthHandler {
	return &AuthHandler{authService: authService, recaptchaService: recaptchaService}
}

// Login handles POST /api/v1/auth/login.
func (h *AuthHandler) Login(c echo.Context) error {
	var req api.LoginRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request body.")
	}

	// Verify reCAPTCHA token (no-op when disabled).
	if err := h.recaptchaService.Verify(c.Request().Context(), req.CaptchaToken); err != nil {
		return err
	}

	outcome, err := h.authService.Login(c.Request().Context(), string(req.Email), req.Password)
	if err != nil {
		return err
	}

	// The enterprise build may defer the session until the user confirms the
	// login with a code sent to their email; 202 tells the client to collect it.
	if outcome.Challenge != nil {
		resp := api.LoginChallengeResponse{}
		resp.Data.ChallengeToken = outcome.Challenge.Token
		resp.Data.ExpiresInSeconds = int(time.Until(outcome.Challenge.ExpiresAt).Seconds())
		resp.Data.Message = "We sent a confirmation code to your email. Enter it to finish signing in."
		return c.JSON(http.StatusAccepted, resp)
	}

	return c.JSON(http.StatusOK, authResultToResponse(outcome.Session))
}

// RefreshToken handles POST /api/v1/auth/refresh.
func (h *AuthHandler) RefreshToken(c echo.Context) error {
	var req api.RefreshRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request body.")
	}

	result, err := h.authService.RefreshToken(c.Request().Context(), req.RefreshToken)
	if err != nil {
		return err
	}

	resp := api.TokenResponse{}
	resp.Data.AccessToken = result.AccessToken
	resp.Data.RefreshToken = result.RefreshToken
	return c.JSON(http.StatusOK, resp)
}

// Logout handles POST /api/v1/auth/logout.
func (h *AuthHandler) Logout(c echo.Context) error {
	var req api.LogoutRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request body.")
	}

	if err := h.authService.Logout(c.Request().Context(), req.RefreshToken); err != nil {
		return err
	}

	resp := api.MessageResponse{}
	resp.Data.Message = "Logged out successfully."
	return c.JSON(http.StatusOK, resp)
}

// authResultToResponse converts an AuthResult to the OpenAPI AuthResponse type.
func authResultToResponse(result *service.AuthResult) api.AuthResponse {
	resp := api.AuthResponse{}
	resp.Data.AccessToken = result.AccessToken
	resp.Data.RefreshToken = result.RefreshToken
	resp.Data.User = api.UserSummary{
		Id:              openapi_types.UUID(result.UserID),
		Email:           openapi_types.Email(result.Email),
		AiProvider:      api.UserSummaryAiProvider(result.AiProvider),
		CreditBalance:   result.CreditBalance,
		StorageProvider: &result.StorageProvider,
		HasPassword:     &result.HasPassword,
		EmailVerified:   &result.EmailVerified,
		CreatedAt:       result.CreatedAt.UTC().Truncate(time.Second),
	}
	return resp
}
