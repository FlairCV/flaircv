// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package handler

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/flaircv/flaircv/backend/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetAuthConfig_Returns200(t *testing.T) {
	recaptcha := service.NewRecaptchaService()
	h := NewAuthConfigHandler(recaptcha, ProviderAvailability{}, FeatureAvailability{})

	c, rec := newTestEchoContext("GET", "/api/v1/auth/config", "")
	err := h.GetAuthConfig(c)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestGetAuthConfig_ContainsExpectedFields(t *testing.T) {
	recaptcha := service.NewRecaptchaService()
	h := NewAuthConfigHandler(recaptcha, ProviderAvailability{
		GoogleAuth: true,
		GitHubAuth: false,
		GDrive:     true,
		Dropbox:    false,
	}, FeatureAvailability{UserPromptsEnabled: true})

	c, rec := newTestEchoContext("GET", "/api/v1/auth/config", "")
	err := h.GetAuthConfig(c)
	require.NoError(t, err)

	var body map[string]interface{}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))

	data, ok := body["data"].(map[string]interface{})
	require.True(t, ok, "expected 'data' key in response")

	// In OSS build, recaptcha is disabled.
	assert.Equal(t, false, data["recaptcha_enabled"])

	// Provider availability flags.
	assert.Equal(t, true, data["google_auth_enabled"])
	assert.Equal(t, false, data["github_auth_enabled"])
	assert.Equal(t, true, data["gdrive_enabled"])
	assert.Equal(t, false, data["dropbox_enabled"])
	assert.Equal(t, true, data["user_prompts_enabled"])
	// A nil FeedbackEnabled means the feature is unavailable.
	assert.Equal(t, false, data["feedback_enabled"])
}

// The feedback flag is answered by a function so that a config hot-reload is
// reflected immediately; a snapshotted bool would leave the UI disagreeing with
// the feedback endpoint until the next restart.
func TestGetAuthConfig_FeedbackFlagIsReadPerRequest(t *testing.T) {
	enabled := false
	h := NewAuthConfigHandler(service.NewRecaptchaService(), ProviderAvailability{},
		FeatureAvailability{FeedbackEnabled: func() bool { return enabled }})

	feedbackEnabled := func() bool {
		c, rec := newTestEchoContext("GET", "/api/v1/auth/config", "")
		require.NoError(t, h.GetAuthConfig(c))

		var body map[string]interface{}
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
		return body["data"].(map[string]interface{})["feedback_enabled"] == true
	}

	assert.False(t, feedbackEnabled())

	enabled = true
	assert.True(t, feedbackEnabled(), "the flag must follow the live config")
}

func TestGetAuthConfig_RecaptchaDisabled_NoSiteKey(t *testing.T) {
	recaptcha := service.NewRecaptchaService()
	h := NewAuthConfigHandler(recaptcha, ProviderAvailability{}, FeatureAvailability{})

	c, rec := newTestEchoContext("GET", "/api/v1/auth/config", "")
	err := h.GetAuthConfig(c)
	require.NoError(t, err)

	var body map[string]interface{}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))

	data := body["data"].(map[string]interface{})
	assert.Equal(t, false, data["recaptcha_enabled"])
	// When recaptcha is disabled, site_key should be absent.
	_, hasSiteKey := data["recaptcha_site_key"]
	assert.False(t, hasSiteKey, "expected recaptcha_site_key to be absent when disabled")
}
