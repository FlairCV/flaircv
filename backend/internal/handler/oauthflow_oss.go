// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build !enterprise

package handler

import (
	"fmt"

	"github.com/flaircv/flaircv/backend/internal/api"
	"github.com/flaircv/flaircv/backend/internal/domain"
	"github.com/labstack/echo/v4"
)

type ossOAuthFlow struct{}

// NewOAuthFlow returns a stub that rejects all OAuth requests.
// OAuth authentication is not available in this build.
func NewOAuthFlow() OAuthFlow {
	return &ossOAuthFlow{}
}

func (f *ossOAuthFlow) OauthRedirect(_ echo.Context, _ api.OauthRedirectParamsProvider) error {
	return fmt.Errorf("%w: OAuth authentication is not available", domain.ErrNotAvailable)
}

func (f *ossOAuthFlow) OauthCallback(_ echo.Context, _ api.OauthCallbackParamsProvider, _ api.OauthCallbackParams) error {
	return fmt.Errorf("%w: OAuth authentication is not available", domain.ErrNotAvailable)
}
