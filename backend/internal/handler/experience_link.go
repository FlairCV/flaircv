// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package handler

import (
	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/labstack/echo/v4"
)

// ExperienceLinkAPI serves the full experience link endpoints. They answer 404
// in this edition.
type ExperienceLinkAPI interface {
	GetExperienceLinkSettings(c echo.Context) error
	UpdateExperienceLinkSettings(c echo.Context) error
	ListExperienceLinks(c echo.Context, jobID openapi_types.UUID) error
	UpdateApplicationExperienceLinkSettings(c echo.Context, jobID openapi_types.UUID) error
	CreateExperienceLink(c echo.Context, jobID openapi_types.UUID, cvID openapi_types.UUID) error
	DeleteExperienceLink(c echo.Context, linkID openapi_types.UUID) error
	PreviewExperienceLink(c echo.Context, linkID openapi_types.UUID) error
}
