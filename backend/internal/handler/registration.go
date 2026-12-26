// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package handler

import "github.com/labstack/echo/v4"

// Registrar handles user self-registration.
// Implementation is provided by build-tagged code.
type Registrar interface {
	Register(c echo.Context) error
}
