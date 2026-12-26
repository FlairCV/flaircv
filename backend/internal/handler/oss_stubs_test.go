// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build !enterprise

package handler

import (
	"errors"
	"testing"

	"github.com/flaircv/flaircv/backend/internal/api"
	"github.com/flaircv/flaircv/backend/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRegistration_OSS_ReturnsNotAvailable(t *testing.T) {
	reg := NewRegistrar()
	require.NotNil(t, reg)

	c, _ := newTestEchoContext("POST", "/api/v1/auth/register", `{"email":"a@b.com","password":"secret"}`)
	err := reg.Register(c)
	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrNotAvailable), "expected ErrNotAvailable, got: %v", err)
}

func TestOAuthRedirect_OSS_ReturnsNotAvailable(t *testing.T) {
	flow := NewOAuthFlow()
	require.NotNil(t, flow)

	c, _ := newTestEchoContext("GET", "/api/v1/auth/oauth/google/redirect", "")
	err := flow.OauthRedirect(c, api.OauthRedirectParamsProvider("google"))
	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrNotAvailable))
}

func TestOAuthCallback_OSS_ReturnsNotAvailable(t *testing.T) {
	flow := NewOAuthFlow()

	c, _ := newTestEchoContext("GET", "/api/v1/auth/oauth/google/callback?code=abc", "")
	err := flow.OauthCallback(c, api.OauthCallbackParamsProvider("google"), api.OauthCallbackParams{})
	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrNotAvailable))
}

func TestForgotPassword_OSS_ReturnsNotAvailable(t *testing.T) {
	pr := NewPasswordResetter()
	require.NotNil(t, pr)

	c, _ := newTestEchoContext("POST", "/api/v1/auth/forgot-password", `{"email":"a@b.com"}`)
	err := pr.ForgotPassword(c)
	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrNotAvailable))
}

func TestResetPassword_OSS_ReturnsNotAvailable(t *testing.T) {
	pr := NewPasswordResetter()

	c, _ := newTestEchoContext("POST", "/api/v1/auth/reset-password", `{"token":"abc","password":"new"}`)
	err := pr.ResetPassword(c)
	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrNotAvailable))
}

func TestVerifyEmail_OSS_ReturnsNotAvailable(t *testing.T) {
	ev := NewEmailVerifier()
	require.NotNil(t, ev)

	c, _ := newTestEchoContext("POST", "/api/v1/auth/verify-email", `{"token":"abc"}`)
	err := ev.VerifyEmail(c)
	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrNotAvailable))
}

func TestResendVerification_OSS_ReturnsNotAvailable(t *testing.T) {
	ev := NewEmailVerifier()

	c, _ := newTestEchoContext("POST", "/api/v1/auth/resend-verification", `{}`)
	err := ev.ResendVerification(c)
	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrNotAvailable))
}

func TestVerifyLoginCode_OSS_ReturnsNotAvailable(t *testing.T) {
	lv := NewLoginVerifier()
	require.NotNil(t, lv)

	c, _ := newTestEchoContext("POST", "/api/v1/auth/login/verify-code", `{"challenge_token":"abc","code":"123456"}`)
	err := lv.VerifyLoginCode(c)
	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrNotAvailable))
}

func TestResendLoginCode_OSS_ReturnsNotAvailable(t *testing.T) {
	lv := NewLoginVerifier()

	c, _ := newTestEchoContext("POST", "/api/v1/auth/login/resend-code", `{"challenge_token":"abc"}`)
	err := lv.ResendLoginCode(c)
	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrNotAvailable))
}
