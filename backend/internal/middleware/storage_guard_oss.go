// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build !enterprise

package middleware

import "github.com/labstack/echo/v4"

// StorageGuardMiddleware is a no-op pass-through (no cloud storage requirement).
func StorageGuardMiddleware(_ interface{}) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return next
	}
}
