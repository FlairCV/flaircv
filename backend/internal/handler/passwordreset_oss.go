// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build !enterprise

package handler

import (
	"fmt"

	"github.com/flaircv/flaircv/backend/internal/domain"
	"github.com/labstack/echo/v4"
)

type ossPasswordResetter struct{}

// NewPasswordResetter returns a password resetter that rejects all
// password reset requests. Users manage credentials via the
// FLAIRCV_INITIAL_ADMIN_PASSWORD environment variable.
func NewPasswordResetter() PasswordResetter {
	return &ossPasswordResetter{}
}

func (r *ossPasswordResetter) ForgotPassword(_ echo.Context) error {
	return fmt.Errorf("%w: password reset is not available — update FLAIRCV_INITIAL_ADMIN_PASSWORD and restart the application", domain.ErrNotAvailable)
}

func (r *ossPasswordResetter) ResetPassword(_ echo.Context) error {
	return fmt.Errorf("%w: password reset is not available", domain.ErrNotAvailable)
}
