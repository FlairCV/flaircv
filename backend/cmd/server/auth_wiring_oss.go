// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build !enterprise

package main

import (
	"github.com/flaircv/flaircv/backend/internal/handler"
)

// wireAuthHandlers returns stub implementations of build-gated auth handlers.
// Registration, OAuth, password reset, email verification, and login
// confirmation codes are not available in this build.
func wireAuthHandlers(_ authDeps) (handler.Registrar, handler.OAuthFlow, handler.PasswordResetter, handler.EmailVerifier, handler.LoginVerifier) {
	return handler.NewRegistrar(), handler.NewOAuthFlow(), handler.NewPasswordResetter(), handler.NewEmailVerifier(), handler.NewLoginVerifier()
}
