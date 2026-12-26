// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package handler

import (
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/flaircv/flaircv/backend/internal/api"
	"github.com/flaircv/flaircv/backend/internal/middleware"
	"github.com/flaircv/flaircv/backend/internal/service"
	openapi_types "github.com/oapi-codegen/runtime/types"
)

// ExperienceHandler implements the work experience methods of api.ServerInterface.
type ExperienceHandler struct {
	experienceService *service.ExperienceService
	polishService     *service.ExperiencePolishService
}

// NewExperienceHandler creates a new experience handler.
func NewExperienceHandler(experienceService *service.ExperienceService, polishService *service.ExperiencePolishService) *ExperienceHandler {
	return &ExperienceHandler{
		experienceService: experienceService,
		polishService:     polishService,
	}
}

// ListExperiences handles GET /api/v1/experiences.
func (h *ExperienceHandler) ListExperiences(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	experiences, err := h.experienceService.ListExperiences(c.Request().Context(), userID)
	if err != nil {
		return err
	}

	items := make([]api.WorkExperience, 0, len(experiences))
	for _, exp := range experiences {
		items = append(items, experienceToAPI(exp))
	}

	return c.JSON(http.StatusOK, api.ExperienceListResponse{Data: items})
}

// CreateExperience handles POST /api/v1/experiences.
func (h *ExperienceHandler) CreateExperience(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	var req api.CreateExperienceRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request body.")
	}

	input := service.CreateExperienceInput{
		JobTitle:    req.JobTitle,
		CompanyName: req.CompanyName,
		Location:    req.Location,
		StartDate:   req.StartDate,
		Description: req.Description,
	}

	if req.EndDate != nil {
		input.EndDate = req.EndDate
	}

	experience, err := h.experienceService.CreateExperience(c.Request().Context(), userID, input)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, api.ExperienceResponse{Data: experienceToAPI(*experience)})
}

// GetExperience handles GET /api/v1/experiences/{id}.
func (h *ExperienceHandler) GetExperience(c echo.Context, id openapi_types.UUID) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	experience, err := h.experienceService.GetExperience(c.Request().Context(), userID, uuid.UUID(id))
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, api.ExperienceResponse{Data: experienceToAPI(*experience)})
}

// UpdateExperience handles PUT /api/v1/experiences/{id}.
func (h *ExperienceHandler) UpdateExperience(c echo.Context, id openapi_types.UUID) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	var req api.UpdateExperienceRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request body.")
	}

	input := service.UpdateExperienceInput{
		JobTitle:    req.JobTitle,
		CompanyName: req.CompanyName,
		Location:    req.Location,
		Description: req.Description,
		IsVisible:   req.IsVisible,
	}

	if req.StartDate != nil {
		input.StartDate = req.StartDate
	}

	// Handle end_date: nil = not sent (no change), non-nil = set to value.
	if req.EndDate != nil {
		if *req.EndDate == "" {
			var nilStr *string
			input.EndDate = &nilStr
		} else {
			val := *req.EndDate
			ptr := &val
			input.EndDate = &ptr
		}
	}

	experience, err := h.experienceService.UpdateExperience(c.Request().Context(), userID, uuid.UUID(id), input)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, api.ExperienceResponse{Data: experienceToAPI(*experience)})
}

// DeleteExperience handles DELETE /api/v1/experiences/{id}.
func (h *ExperienceHandler) DeleteExperience(c echo.Context, id openapi_types.UUID) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	if err := h.experienceService.DeleteExperience(c.Request().Context(), userID, uuid.UUID(id)); err != nil {
		return err
	}

	return c.JSON(http.StatusOK, api.MessageResponse{
		Data: struct {
			Message string `json:"message"`
		}{
			Message: "Work experience deleted successfully.",
		},
	})
}

// BulkDeleteExperiences handles POST /api/v1/experiences/bulk-delete.
func (h *ExperienceHandler) BulkDeleteExperiences(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	var req api.BulkDeleteRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request body.")
	}

	if len(req.Ids) == 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "ids must not be empty.")
	}

	ids := make([]uuid.UUID, len(req.Ids))
	for i, id := range req.Ids {
		ids[i] = uuid.UUID(id)
	}

	deletedCount, err := h.experienceService.BulkDeleteExperiences(c.Request().Context(), userID, ids)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, api.BulkDeleteResponse{
		Data: struct {
			DeletedCount int `json:"deleted_count"`
		}{
			DeletedCount: int(deletedCount),
		},
	})
}

// ReorderExperiences handles PUT /api/v1/experiences/reorder.
func (h *ExperienceHandler) ReorderExperiences(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	var req api.ReorderExperiencesRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request body.")
	}

	experienceIDs := make([]uuid.UUID, 0, len(req.ExperienceIds))
	for _, id := range req.ExperienceIds {
		experienceIDs = append(experienceIDs, uuid.UUID(id))
	}

	experiences, err := h.experienceService.ReorderExperiences(c.Request().Context(), userID, experienceIDs)
	if err != nil {
		return err
	}

	items := make([]api.WorkExperience, 0, len(experiences))
	for _, exp := range experiences {
		items = append(items, experienceToAPI(exp))
	}

	return c.JSON(http.StatusOK, api.ExperienceListResponse{Data: items})
}

// experienceToAPI converts a service ExperienceData to the OpenAPI WorkExperience type.
func experienceToAPI(exp service.ExperienceData) api.WorkExperience {
	result := api.WorkExperience{
		Id:          openapi_types.UUID(exp.ID),
		JobTitle:    exp.JobTitle,
		CompanyName: exp.CompanyName,
		SortOrder:   exp.SortOrder,
		StartDate:   exp.StartDate,
		IsVisible:   exp.IsVisible,
		CreatedAt:   exp.CreatedAt.UTC().Truncate(time.Second),
		UpdatedAt:   exp.UpdatedAt.UTC().Truncate(time.Second),
	}

	if exp.Location != "" {
		result.Location = &exp.Location
	}
	if exp.Description != "" {
		result.Description = &exp.Description
	}
	if exp.EndDate != "" {
		result.EndDate = &exp.EndDate
	}

	return result
}

// PolishExperience handles POST /api/v1/experiences/{id}/polish.
func (h *ExperienceHandler) PolishExperience(c echo.Context, id openapi_types.UUID) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	var req api.PolishExperienceRequest
	// Request body is optional — ignore bind errors.
	_ = c.Bind(&req)

	var targetJobTitle string
	if req.JobTitle != nil {
		targetJobTitle = *req.JobTitle
	}

	// When the request includes a description, polish that text directly
	// (create-mode: the experience doesn't exist in DB yet).
	var inline *service.PolishExperienceInput
	if req.Description != nil && *req.Description != "" {
		inline = &service.PolishExperienceInput{
			Description: *req.Description,
		}
	}

	includeDetailLines := req.IncludeDetailLines != nil && *req.IncludeDetailLines

	result, err := h.polishService.PolishExperience(c.Request().Context(), userID, uuid.UUID(id), targetJobTitle, inline, includeDetailLines)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, api.PolishExperienceResponse{
		Data: struct {
			Original string `json:"original"`
			Polished string `json:"polished"`
		}{
			Original: result.Original,
			Polished: result.Polished,
		},
	})
}
