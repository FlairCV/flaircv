// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/flaircv/flaircv/backend/internal/api"
	"github.com/flaircv/flaircv/backend/internal/middleware"
	"github.com/flaircv/flaircv/backend/internal/service"
)

// DashboardHandler implements the dashboard method of api.ServerInterface.
type DashboardHandler struct {
	dashboardService *service.DashboardService
}

// NewDashboardHandler creates a new dashboard handler.
func NewDashboardHandler(dashboardService *service.DashboardService) *DashboardHandler {
	return &DashboardHandler{dashboardService: dashboardService}
}

// GetDashboard handles GET /api/v1/dashboard.
func (h *DashboardHandler) GetDashboard(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	data, err := h.dashboardService.GetDashboard(c.Request().Context(), userID)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, api.DashboardResponse{
		Data: api.DashboardSummary{
			ExperienceCount:     data.ExperienceCount,
			AccomplishmentCount: data.AccomplishmentCount,
			SkillCount:          data.SkillCount,
			EducationCount:      data.EducationCount,
			CreditBalance:       data.CreditBalance,
		},
	})
}
