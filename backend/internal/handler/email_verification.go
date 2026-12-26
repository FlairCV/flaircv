// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package handler

import "github.com/labstack/echo/v4"

// EmailVerifier handles email verification endpoints.
// Implementation is provided by build-tagged code.
type EmailVerifier interface {
	VerifyEmail(c echo.Context) error
	ResendVerification(c echo.Context) error
}
