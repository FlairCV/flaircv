// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package handler

import "github.com/labstack/echo/v4"

// PasswordResetter handles the forgot-password and reset-password flows.
// Implementation is provided by build-tagged code.
type PasswordResetter interface {
	ForgotPassword(c echo.Context) error
	ResetPassword(c echo.Context) error
}
