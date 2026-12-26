// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package server

import (
	"github.com/flaircv/flaircv/backend/internal/config"
	"github.com/flaircv/flaircv/backend/internal/middleware"
	"github.com/flaircv/flaircv/backend/internal/pkg/token"
	"github.com/flaircv/flaircv/backend/internal/ratelimit"
	"github.com/flaircv/flaircv/backend/internal/repository"
	"github.com/flaircv/flaircv/backend/internal/vault"
	"github.com/labstack/echo/v4"
	echomw "github.com/labstack/echo/v4/middleware"
)

// New creates and configures a new Echo server instance with the
// standard middleware pipeline applied in the correct order:
//  1. Recover (panic recovery)
//  2. Request ID
//  3. Security headers
//  4. CORS
//  5. Logger
//  6. Bearer auth enforcer (validates JWT on protected routes + email verification)
//  7. Rate limiter
//  8. AI rate limiter
//  9. Vault heartbeat
//  10. Dirty flag
//  11. Storage guard
func New(cfg *config.Config, tokenManager *token.Manager, rateLimiter ratelimit.RateLimiter, v vault.Vault, queries *repository.Queries) *echo.Echo {
	e := echo.New()
	e.HideBanner = true
	e.HidePort = true

	// Centralized error handler — maps domain errors to HTTP status codes.
	e.HTTPErrorHandler = ErrorResponder

	// Middleware pipeline (execution order matters).
	e.Use(echomw.Recover())
	e.Use(middleware.RequestID())
	e.Use(middleware.SecurityHeaders())
	e.Use(echomw.CORSWithConfig(echomw.CORSConfig{
		AllowOrigins:     []string{cfg.CORSAllowedOrigin},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "PATCH", "OPTIONS"},
		AllowHeaders:     []string{"Authorization", "Content-Type", "X-Request-ID"},
		AllowCredentials: true,
		MaxAge:           86400,
	}))
	e.Use(middleware.SlogLogger())
	e.Use(middleware.BearerAuthEnforcer(tokenManager, queries))
	rateLimitCfg := middleware.DefaultRateLimitConfig()
	rateLimitCfg.UserLimit = cfg.RateLimitUserPerMinute
	rateLimitCfg.IPLimit = cfg.RateLimitIPPerMinute
	e.Use(middleware.RateLimitMiddleware(rateLimiter, rateLimitCfg))

	aiRateLimitCfg := middleware.DefaultAIRateLimitConfig()
	aiRateLimitCfg.Limit = cfg.AIRateLimitPerHour
	e.Use(middleware.AIRateLimitMiddleware(rateLimiter, aiRateLimitCfg))
	e.Use(middleware.VaultHeartbeatMiddleware(v, queries))
	e.Use(middleware.DirtyFlagMiddleware(queries))
	e.Use(middleware.StorageGuardMiddleware(queries))

	return e
}
