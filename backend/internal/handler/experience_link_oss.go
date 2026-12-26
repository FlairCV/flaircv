// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build !enterprise

package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"
	openapi_types "github.com/oapi-codegen/runtime/types"
)

type ossExperienceLinkAPI struct{}

// NewExperienceLinkAPI returns a stub: full experience links are Enterprise
// Edition only.
func NewExperienceLinkAPI() ExperienceLinkAPI {
	return ossExperienceLinkAPI{}
}

func experienceLinkUnavailable() error {
	return echo.NewHTTPError(http.StatusNotFound, "Full experience links are not available in this edition.")
}

func (ossExperienceLinkAPI) GetExperienceLinkSettings(echo.Context) error {
	return experienceLinkUnavailable()
}

func (ossExperienceLinkAPI) UpdateExperienceLinkSettings(echo.Context) error {
	return experienceLinkUnavailable()
}

func (ossExperienceLinkAPI) ListExperienceLinks(echo.Context, openapi_types.UUID) error {
	return experienceLinkUnavailable()
}

func (ossExperienceLinkAPI) CreateExperienceLink(echo.Context, openapi_types.UUID, openapi_types.UUID) error {
	return experienceLinkUnavailable()
}

func (ossExperienceLinkAPI) UpdateApplicationExperienceLinkSettings(echo.Context, openapi_types.UUID) error {
	return experienceLinkUnavailable()
}

func (ossExperienceLinkAPI) DeleteExperienceLink(echo.Context, openapi_types.UUID) error {
	return experienceLinkUnavailable()
}

func (ossExperienceLinkAPI) PreviewExperienceLink(echo.Context, openapi_types.UUID) error {
	return experienceLinkUnavailable()
}
