// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build !enterprise

package handler

import (
	"fmt"

	"github.com/flaircv/flaircv/backend/internal/domain"
	"github.com/labstack/echo/v4"
)

type ossLoginVerifier struct{}

// NewLoginVerifier returns a login verifier that rejects all requests. This
// build issues the session directly at login, so there is never a code to
// verify.
func NewLoginVerifier() LoginVerifier {
	return &ossLoginVerifier{}
}

func (v *ossLoginVerifier) VerifyLoginCode(_ echo.Context) error {
	return fmt.Errorf("%w: login confirmation codes are not available", domain.ErrNotAvailable)
}

func (v *ossLoginVerifier) ResendLoginCode(_ echo.Context) error {
	return fmt.Errorf("%w: login confirmation codes are not available", domain.ErrNotAvailable)
}
