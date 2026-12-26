// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build !enterprise

package handler

import (
	"fmt"

	"github.com/labstack/echo/v4"

	"github.com/flaircv/flaircv/backend/internal/domain"
)

type ossEmailVerifier struct{}

// NewEmailVerifier returns an email verifier that rejects all verification
// requests. Users are seeded as already verified.
func NewEmailVerifier() EmailVerifier {
	return &ossEmailVerifier{}
}

func (v *ossEmailVerifier) VerifyEmail(_ echo.Context) error {
	return fmt.Errorf("%w: email verification is not available", domain.ErrNotAvailable)
}

func (v *ossEmailVerifier) ResendVerification(_ echo.Context) error {
	return fmt.Errorf("%w: email verification is not available", domain.ErrNotAvailable)
}
