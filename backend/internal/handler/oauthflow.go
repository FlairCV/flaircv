// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package handler

import (
	"github.com/flaircv/flaircv/backend/internal/api"
	"github.com/labstack/echo/v4"
)

// OAuthFlow handles the OAuth redirect and callback flow.
// Implementation is provided by build-tagged code.
type OAuthFlow interface {
	OauthRedirect(c echo.Context, provider api.OauthRedirectParamsProvider) error
	OauthCallback(c echo.Context, provider api.OauthCallbackParamsProvider, params api.OauthCallbackParams) error
}
