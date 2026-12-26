// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package handler

import (
	"net/http"

	"github.com/flaircv/flaircv/backend/internal/api"
	"github.com/flaircv/flaircv/backend/internal/middleware"
	"github.com/flaircv/flaircv/backend/internal/repository"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/labstack/echo/v4"
)

// CVPreferencesHandler implements the CV preferences settings endpoints.
type CVPreferencesHandler struct {
	queries *repository.Queries
}

// NewCVPreferencesHandler creates a new CV preferences handler.
func NewCVPreferencesHandler(queries *repository.Queries) *CVPreferencesHandler {
	return &CVPreferencesHandler{queries: queries}
}

// GetCVPreferences handles GET /api/v1/settings/cv-preferences.
func (h *CVPreferencesHandler) GetCVPreferences(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	pgUserID := pgtype.UUID{Bytes: uuid.UUID(userID), Valid: true}
	row, err := h.queries.GetCVPreferences(c.Request().Context(), pgUserID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Failed to load CV preferences.")
	}

	return c.JSON(http.StatusOK, api.CVPreferencesResponse{
		Data: api.CVPreferences{
			MaxAccomplishments:   int(row.CvMaxAccomplishments),
			MaxExperienceDetails: int(row.CvMaxExperienceDetails),
		},
	})
}

// UpdateCVPreferences handles PUT /api/v1/settings/cv-preferences.
func (h *CVPreferencesHandler) UpdateCVPreferences(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	var req api.UpdateCVPreferencesRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request body.")
	}

	pgUserID := pgtype.UUID{Bytes: uuid.UUID(userID), Valid: true}

	// Load current values so we can do a partial update.
	current, err := h.queries.GetCVPreferences(c.Request().Context(), pgUserID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Failed to load CV preferences.")
	}

	maxAcc := current.CvMaxAccomplishments
	maxDet := current.CvMaxExperienceDetails

	if req.MaxAccomplishments != nil {
		v := *req.MaxAccomplishments
		if v < 1 || v > 20 {
			return echo.NewHTTPError(http.StatusBadRequest, "max_accomplishments must be between 1 and 20.")
		}
		maxAcc = int32(v)
	}
	if req.MaxExperienceDetails != nil {
		v := *req.MaxExperienceDetails
		if v < 1 || v > 30 {
			return echo.NewHTTPError(http.StatusBadRequest, "max_experience_details must be between 1 and 30.")
		}
		maxDet = int32(v)
	}

	if err := h.queries.UpdateCVPreferences(c.Request().Context(), repository.UpdateCVPreferencesParams{
		ID:                     pgUserID,
		CvMaxAccomplishments:   maxAcc,
		CvMaxExperienceDetails: maxDet,
	}); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Failed to update CV preferences.")
	}

	return c.JSON(http.StatusOK, api.CVPreferencesResponse{
		Data: api.CVPreferences{
			MaxAccomplishments:   int(maxAcc),
			MaxExperienceDetails: int(maxDet),
		},
	})
}
