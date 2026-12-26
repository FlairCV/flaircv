// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build !enterprise

package middleware

import (
	"fmt"
	"strings"

	"github.com/flaircv/flaircv/backend/internal/audit"
	"github.com/flaircv/flaircv/backend/internal/domain"
	"github.com/flaircv/flaircv/backend/internal/pkg/token"
	"github.com/labstack/echo/v4"
)

// BearerAuthEnforcer returns middleware that validates JWT Bearer tokens
// on all routes except explicitly public ones. On success, it sets user_id
// in the Echo context for downstream handlers.
//
// Email verification is not enforced in this build — users are seeded as
// verified and self-registration is disabled.
func BearerAuthEnforcer(tokenManager *token.Manager, _ interface{}) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			requestPath := c.Path()

			// Skip auth for public paths.
			if publicPaths[requestPath] {
				return next(c)
			}

			// Non-API paths (static files, etc.) also skip auth.
			if !strings.HasPrefix(requestPath, "/api/") {
				return next(c)
			}

			// Extract and validate the Bearer token.
			authHeader := c.Request().Header.Get("Authorization")
			if authHeader == "" {
				return fmt.Errorf("%w: missing authorization header", domain.ErrUnauthorized)
			}

			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) != 2 || !strings.EqualFold(parts[0], "bearer") {
				return fmt.Errorf("%w: invalid authorization header format", domain.ErrUnauthorized)
			}

			claims, err := tokenManager.ValidateAccessToken(parts[1])
			if err != nil {
				return fmt.Errorf("%w: invalid or expired token", domain.ErrUnauthorized)
			}

			// Set user_id in context for downstream handlers.
			c.Set(UserIDContextKey, claims.UserID)

			// Carry request attribution into the request context so the service
			// layer — which only sees a context.Context — can attach the client
			// IP and user agent to its audit events.
			c.SetRequest(c.Request().WithContext(audit.WithRequestInfo(
				c.Request().Context(),
				audit.RequestInfo{
					IPAddress: c.RealIP(),
					UserAgent: c.Request().UserAgent(),
				},
			)))

			return next(c)
		}
	}
}
