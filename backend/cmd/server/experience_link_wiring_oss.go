// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build !enterprise

package main

import (
	"github.com/flaircv/flaircv/backend/internal/handler"
	"github.com/labstack/echo/v4"
)

// wireExperienceLinks returns the OSS stub: full experience links are
// Enterprise only.
func wireExperienceLinks(_ experienceLinkDeps) experienceLinkWiring {
	return experienceLinkWiring{
		API:            handler.NewExperienceLinkAPI(),
		RegisterRoutes: func(*echo.Echo) {},
	}
}
