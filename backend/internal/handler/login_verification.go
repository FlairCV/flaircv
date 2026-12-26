// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package handler

import "github.com/labstack/echo/v4"

// LoginVerifier completes a two-step login: it exchanges the confirmation
// code emailed at login for a session, and re-sends that code on request.
// Implementation is provided by build-tagged code.
type LoginVerifier interface {
	VerifyLoginCode(c echo.Context) error
	ResendLoginCode(c echo.Context) error
}
