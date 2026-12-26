// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build !enterprise

package platform

import (
	"github.com/flaircv/flaircv/backend/internal/pkg/token"
	"github.com/flaircv/flaircv/backend/internal/repository"
	"github.com/labstack/echo/v4"
)

// noopRouter does not register any platform routes in the OSS build.
type noopRouter struct{}

// NewRouter returns a no-op router. Platform admin routes are not
// registered in this build.
func NewRouter(_ *repository.Queries, _ *token.Manager, _ Config) Router {
	return &noopRouter{}
}

// Register is a no-op — no platform routes in the OSS build.
func (r *noopRouter) Register(_ *echo.Group) {}
