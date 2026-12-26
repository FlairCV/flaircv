// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package middleware

import (
	"fmt"
	"strings"

	"github.com/flaircv/flaircv/backend/internal/domain"
	"github.com/flaircv/flaircv/backend/internal/pkg/token"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

const (
	// UserIDContextKey is the context key for the authenticated user's UUID.
	UserIDContextKey = "user_id"
)

// JWTAuth returns middleware that validates Bearer tokens in the Authorization header.
// On success, it sets the user_id in the Echo context for downstream handlers.
// On failure, it returns a 401 Unauthorized error via the centralized error responder.
func JWTAuth(tokenManager *token.Manager) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			authHeader := c.Request().Header.Get("Authorization")
			if authHeader == "" {
				return fmt.Errorf("%w: missing authorization header", domain.ErrUnauthorized)
			}

			// Expect "Bearer <token>".
			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) != 2 || !strings.EqualFold(parts[0], "bearer") {
				return fmt.Errorf("%w: invalid authorization header format", domain.ErrUnauthorized)
			}

			claims, err := tokenManager.ValidateAccessToken(parts[1])
			if err != nil {
				return fmt.Errorf("%w: %s", domain.ErrUnauthorized, err.Error())
			}

			// Set user_id in context for handlers and downstream middleware.
			c.Set(UserIDContextKey, claims.UserID)

			return next(c)
		}
	}
}

// GetUserID extracts the authenticated user's UUID from the Echo context.
// Returns an error if the user is not authenticated.
func GetUserID(c echo.Context) (uuid.UUID, error) {
	userID, ok := c.Get(UserIDContextKey).(uuid.UUID)
	if !ok || userID == uuid.Nil {
		return uuid.Nil, fmt.Errorf("%w: user not authenticated", domain.ErrUnauthorized)
	}
	return userID, nil
}
