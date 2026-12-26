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

// AccomplishmentHandler implements the accomplishment methods of api.ServerInterface.
type AccomplishmentHandler struct {
	accomplishmentService *service.AccomplishmentService
	polishService         *service.AccomplishmentPolishService
}

// NewAccomplishmentHandler creates a new accomplishment handler.
func NewAccomplishmentHandler(accomplishmentService *service.AccomplishmentService, polishService *service.AccomplishmentPolishService) *AccomplishmentHandler {
	return &AccomplishmentHandler{
		accomplishmentService: accomplishmentService,
		polishService:         polishService,
	}
}

// ListAccomplishments handles GET /api/v1/accomplishments.
func (h *AccomplishmentHandler) ListAccomplishments(c echo.Context, params api.ListAccomplishmentsParams) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	filter := service.ListAccomplishmentsFilter{}
	if params.Search != nil {
		filter.Search = *params.Search
	}
	if params.Category != nil {
		filter.Category = *params.Category
	}
	if params.ExperienceId != nil {
		expID := uuid.UUID(*params.ExperienceId)
		filter.ExperienceID = &expID
	}

	accomplishments, err := h.accomplishmentService.ListAccomplishments(c.Request().Context(), userID, filter)
	if err != nil {
		return err
	}

	items := make([]api.Accomplishment, 0, len(accomplishments))
	for _, acc := range accomplishments {
		items = append(items, accomplishmentToAPI(acc))
	}

	return c.JSON(http.StatusOK, api.AccomplishmentListResponse{Data: items})
}

// CreateAccomplishment handles POST /api/v1/accomplishments.
func (h *AccomplishmentHandler) CreateAccomplishment(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	var req api.CreateAccomplishmentRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request body.")
	}

	input := service.CreateAccomplishmentInput{
		Description: req.Description,
		Impact:      req.Impact,
		Category:    req.Category,
		Tags:        derefStringSlice(req.Tags),
	}

	if req.ExperienceId != nil {
		expID := uuid.UUID(*req.ExperienceId)
		input.ExperienceID = &expID
	}

	accomplishment, err := h.accomplishmentService.CreateAccomplishment(c.Request().Context(), userID, input)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, api.AccomplishmentResponse{Data: accomplishmentToAPI(*accomplishment)})
}

// GetAccomplishment handles GET /api/v1/accomplishments/{id}.
func (h *AccomplishmentHandler) GetAccomplishment(c echo.Context, id openapi_types.UUID) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	accomplishment, err := h.accomplishmentService.GetAccomplishment(c.Request().Context(), userID, uuid.UUID(id))
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, api.AccomplishmentResponse{Data: accomplishmentToAPI(*accomplishment)})
}

// UpdateAccomplishment handles PUT /api/v1/accomplishments/{id}.
func (h *AccomplishmentHandler) UpdateAccomplishment(c echo.Context, id openapi_types.UUID) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	var req api.UpdateAccomplishmentRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request body.")
	}

	input := service.UpdateAccomplishmentInput{
		Description: req.Description,
		Impact:      req.Impact,
		Category:    req.Category,
		IsVisible:   req.IsVisible,
	}

	if req.Tags != nil {
		tags := derefStringSlice(req.Tags)
		input.Tags = &tags
	}

	if req.ExperienceId != nil {
		expID := uuid.UUID(*req.ExperienceId)
		expIDPtr := &expID
		input.ExperienceID = &expIDPtr
	}

	accomplishment, err := h.accomplishmentService.UpdateAccomplishment(c.Request().Context(), userID, uuid.UUID(id), input)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, api.AccomplishmentResponse{Data: accomplishmentToAPI(*accomplishment)})
}

// DeleteAccomplishment handles DELETE /api/v1/accomplishments/{id}.
func (h *AccomplishmentHandler) DeleteAccomplishment(c echo.Context, id openapi_types.UUID) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	if err := h.accomplishmentService.DeleteAccomplishment(c.Request().Context(), userID, uuid.UUID(id)); err != nil {
		return err
	}

	return c.JSON(http.StatusOK, api.MessageResponse{
		Data: struct {
			Message string `json:"message"`
		}{
			Message: "Accomplishment deleted successfully.",
		},
	})
}

// BulkDeleteAccomplishments handles POST /api/v1/accomplishments/bulk-delete.
func (h *AccomplishmentHandler) BulkDeleteAccomplishments(c echo.Context) error {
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

	deletedCount, err := h.accomplishmentService.BulkDeleteAccomplishments(c.Request().Context(), userID, ids)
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

// accomplishmentToAPI converts service AccomplishmentData to the OpenAPI type.
func accomplishmentToAPI(acc service.AccomplishmentData) api.Accomplishment {
	result := api.Accomplishment{
		Id:          openapi_types.UUID(acc.ID),
		Description: acc.Description,
		SortOrder:   acc.SortOrder,
		IsVisible:   acc.IsVisible,
		CreatedAt:   acc.CreatedAt.UTC().Truncate(time.Second),
		UpdatedAt:   acc.UpdatedAt.UTC().Truncate(time.Second),
	}

	if acc.ExperienceID != nil {
		expID := openapi_types.UUID(*acc.ExperienceID)
		result.ExperienceId = &expID
	}
	if acc.Impact != "" {
		result.Impact = &acc.Impact
	}
	if acc.Category != "" {
		result.Category = &acc.Category
	}
	if len(acc.Tags) > 0 {
		tags := make([]string, len(acc.Tags))
		copy(tags, acc.Tags)
		result.Tags = &tags
	}
	return result
}

// PolishAccomplishment handles POST /api/v1/accomplishments/{id}/polish.
func (h *AccomplishmentHandler) PolishAccomplishment(c echo.Context, id openapi_types.UUID) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	var req api.PolishAccomplishmentRequest
	// Request body is optional — ignore bind errors.
	_ = c.Bind(&req)

	var targetJobTitle string
	if req.JobTitle != nil {
		targetJobTitle = *req.JobTitle
	}

	// When the request includes a description, polish that text directly
	// (create-mode: the accomplishment doesn't exist in DB yet).
	var inline *service.PolishAccomplishmentInput
	if req.Description != nil && *req.Description != "" {
		input := service.PolishAccomplishmentInput{
			Description: *req.Description,
		}
		if req.Impact != nil {
			input.Impact = *req.Impact
		}
		if req.Category != nil {
			input.Category = *req.Category
		}
		inline = &input
	}

	result, err := h.polishService.PolishAccomplishment(c.Request().Context(), userID, uuid.UUID(id), targetJobTitle, inline)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, api.PolishAccomplishmentResponse{
		Data: struct {
			Original string `json:"original"`
			Polished string `json:"polished"`
		}{
			Original: result.Original,
			Polished: result.Polished,
		},
	})
}

// derefStringSlice converts *[]string to []string (nil-safe).
func derefStringSlice(s *[]string) []string {
	if s == nil {
		return nil
	}
	return *s
}
