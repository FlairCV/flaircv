// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build !enterprise

package handler

import (
	"fmt"

	"github.com/flaircv/flaircv/backend/internal/domain"
	"github.com/labstack/echo/v4"
)

type ossRegistrar struct{}

// NewRegistrar returns a registrar that rejects all registration attempts.
// Users are created exclusively via the FLAIRCV_INITIAL_ADMIN_EMAIL and
// FLAIRCV_INITIAL_ADMIN_PASSWORD environment variables.
func NewRegistrar() Registrar {
	return &ossRegistrar{}
}

func (r *ossRegistrar) Register(_ echo.Context) error {
	return fmt.Errorf("%w: self-registration is not available — set FLAIRCV_INITIAL_ADMIN_EMAIL and FLAIRCV_INITIAL_ADMIN_PASSWORD to create a user", domain.ErrNotAvailable)
}
