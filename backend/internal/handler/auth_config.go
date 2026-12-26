// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package handler

import (
	"net/http"

	"github.com/flaircv/flaircv/backend/internal/api"
	"github.com/flaircv/flaircv/backend/internal/service"
	"github.com/labstack/echo/v4"
)

// ProviderAvailability holds boolean flags indicating which external providers
// have their credentials configured. These are exposed on the public auth
// config endpoint so the frontend can hide unconfigured providers.
type ProviderAvailability struct {
	GoogleAuth bool
	GitHubAuth bool
	GDrive     bool
	Dropbox    bool
}

// FeatureAvailability holds deployment-level feature flags that the frontend
// uses to enable or hide user-facing functionality (e.g. the Prompts section).
type FeatureAvailability struct {
	UserPromptsEnabled bool

	// FeedbackEnabled reports whether the feedback feature is available. It is
	// a function rather than a bool because the flag comes from hot-reloadable
	// config: a snapshot would keep serving a stale value after an operator
	// sets or clears FLAIRCV_FEEDBACK_EMAIL, leaving the bubble hidden while the
	// API accepts reports (or the other way round). A nil function means
	// "feature unavailable".
	FeedbackEnabled func() bool
}

// AuthConfigHandler serves the public authentication configuration endpoint.
// This exposes non-secret config (reCAPTCHA site key, enabled flags, provider
// availability) so the frontend can render auth widgets without hardcoding values.
type AuthConfigHandler struct {
	recaptchaService *service.RecaptchaService
	providers        ProviderAvailability
	features         FeatureAvailability
}

// NewAuthConfigHandler creates a new auth config handler.
func NewAuthConfigHandler(recaptchaService *service.RecaptchaService, providers ProviderAvailability, features FeatureAvailability) *AuthConfigHandler {
	return &AuthConfigHandler{recaptchaService: recaptchaService, providers: providers, features: features}
}

// GetAuthConfig handles GET /api/v1/auth/config.
// This endpoint is unauthenticated — it only returns non-secret configuration.
func (h *AuthConfigHandler) GetAuthConfig(c echo.Context) error {
	resp := api.AuthConfigResponse{}
	resp.Data.RecaptchaEnabled = h.recaptchaService.Enabled()
	if h.recaptchaService.Enabled() {
		siteKey := h.recaptchaService.SiteKey()
		if siteKey != "" {
			resp.Data.RecaptchaSiteKey = &siteKey
		}
	}

	resp.Data.GoogleAuthEnabled = h.providers.GoogleAuth
	resp.Data.GithubAuthEnabled = h.providers.GitHubAuth
	resp.Data.GdriveEnabled = h.providers.GDrive
	resp.Data.DropboxEnabled = h.providers.Dropbox
	resp.Data.UserPromptsEnabled = h.features.UserPromptsEnabled
	if h.features.FeedbackEnabled != nil {
		resp.Data.FeedbackEnabled = h.features.FeedbackEnabled()
	}

	return c.JSON(http.StatusOK, resp)
}
