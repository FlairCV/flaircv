// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package handler

import (
	"net/http"

	"github.com/flaircv/flaircv/backend/internal/api"
	"github.com/flaircv/flaircv/backend/internal/middleware"
	"github.com/flaircv/flaircv/backend/internal/service"
	"github.com/labstack/echo/v4"
)

// GetSkillGroupNames handles GET /api/v1/settings/skill-group-names.
func (h *CVTemplateHandler) GetSkillGroupNames(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}
	names, err := h.cvTemplateService.GetSkillGroupNames(c.Request().Context(), userID)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, skillGroupNamesToAPI(names))
}

// UpdateSkillGroupNames handles PUT /api/v1/settings/skill-group-names.
func (h *CVTemplateHandler) UpdateSkillGroupNames(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}
	var req api.UpdateSkillGroupNamesRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request body.")
	}
	names, err := h.cvTemplateService.SetSkillGroupNames(c.Request().Context(), userID, req.Names)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, skillGroupNamesToAPI(names))
}

func skillGroupNamesToAPI(n *service.SkillGroupNames) api.SkillGroupNamesResponse {
	groups := make([]api.SkillGroupName, 0, len(n.Groups))
	for _, g := range n.Groups {
		out := api.SkillGroupName{Key: g.Key, Category: g.Category, Automatic: g.Automatic}
		if g.Custom != "" {
			custom := g.Custom
			out.Custom = &custom
		}
		groups = append(groups, out)
	}
	return api.SkillGroupNamesResponse{Data: api.SkillGroupNames{
		LanguageCode:  n.LanguageCode,
		LanguageLabel: n.LanguageLabel,
		Groups:        groups,
	}}
}
