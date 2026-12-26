// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"time"

	"github.com/flaircv/flaircv/backend/internal/config"
	"github.com/flaircv/flaircv/backend/internal/email"
	"github.com/flaircv/flaircv/backend/internal/pkg/token"
	"github.com/flaircv/flaircv/backend/internal/repository"
	"github.com/flaircv/flaircv/backend/internal/service"
	"github.com/flaircv/flaircv/backend/internal/vault"
	"github.com/jackc/pgx/v5/pgxpool"
)

// authDeps is what wireAuthHandlers may draw on to build the auth handlers.
type authDeps struct {
	cfg                *config.Config
	pool               *pgxpool.Pool
	queries            *repository.Queries
	tokenManager       *token.Manager
	refreshTokenTTL    time.Duration
	emailSender        email.Sender
	vault              vault.Vault
	creditExpiryMonths func() int
	authService        *service.AuthService
	recaptchaService   *service.RecaptchaService
}
