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

// ExperienceDetailHandler implements the experience detail methods of api.ServerInterface.
type ExperienceDetailHandler struct {
	detailService      *service.ExperienceDetailService
	suggestionsService *service.ExperienceDetailSuggestionsService
}

// NewExperienceDetailHandler creates a new experience detail handler.
func NewExperienceDetailHandler(detailService *service.ExperienceDetailService, suggestionsService *service.ExperienceDetailSuggestionsService) *ExperienceDetailHandler {
	return &ExperienceDetailHandler{
		detailService:      detailService,
		suggestionsService: suggestionsService,
	}
}

// ListExperienceDetails handles GET /api/v1/experiences/{id}/details.
func (h *ExperienceDetailHandler) ListExperienceDetails(c echo.Context, id openapi_types.UUID) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	details, err := h.detailService.ListDetails(c.Request().Context(), userID, uuid.UUID(id))
	if err != nil {
		return err
	}

	items := make([]api.ExperienceDetail, 0, len(details))
	for _, d := range details {
		items = append(items, experienceDetailToAPI(d))
	}

	return c.JSON(http.StatusOK, api.ExperienceDetailListResponse{Data: items})
}

// CreateExperienceDetail handles POST /api/v1/experiences/{id}/details.
func (h *ExperienceDetailHandler) CreateExperienceDetail(c echo.Context, id openapi_types.UUID) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	var req api.CreateExperienceDetailRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request body.")
	}

	input := service.CreateExperienceDetailInput{
		Content: req.Content,
	}

	detail, err := h.detailService.CreateDetail(c.Request().Context(), userID, uuid.UUID(id), input)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, api.ExperienceDetailResponse{Data: experienceDetailToAPI(*detail)})
}

// BulkCreateExperienceDetails handles POST /api/v1/experiences/{id}/details/bulk.
func (h *ExperienceDetailHandler) BulkCreateExperienceDetails(c echo.Context, id openapi_types.UUID) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	var req api.BulkCreateExperienceDetailsRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request body.")
	}

	contents := make([]string, 0, len(req.Items))
	for _, item := range req.Items {
		contents = append(contents, item.Content)
	}

	details, err := h.detailService.BulkCreateDetails(c.Request().Context(), userID, uuid.UUID(id), contents)
	if err != nil {
		return err
	}

	items := make([]api.ExperienceDetail, 0, len(details))
	for _, d := range details {
		items = append(items, experienceDetailToAPI(d))
	}

	return c.JSON(http.StatusCreated, api.ExperienceDetailListResponse{Data: items})
}

// ReorderExperienceDetails handles PUT /api/v1/experiences/{id}/details/reorder.
func (h *ExperienceDetailHandler) ReorderExperienceDetails(c echo.Context, id openapi_types.UUID) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	var req api.ReorderExperienceDetailsRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request body.")
	}

	detailIDs := make([]uuid.UUID, 0, len(req.DetailIds))
	for _, detailID := range req.DetailIds {
		detailIDs = append(detailIDs, uuid.UUID(detailID))
	}

	details, err := h.detailService.ReorderDetails(c.Request().Context(), userID, uuid.UUID(id), detailIDs)
	if err != nil {
		return err
	}

	items := make([]api.ExperienceDetail, 0, len(details))
	for _, d := range details {
		items = append(items, experienceDetailToAPI(d))
	}

	return c.JSON(http.StatusOK, api.ExperienceDetailListResponse{Data: items})
}

// SuggestExperienceDetails handles POST /api/v1/experiences/{id}/details/suggest.
func (h *ExperienceDetailHandler) SuggestExperienceDetails(c echo.Context, id openapi_types.UUID) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	var req api.SuggestExperienceDetailsRequest
	// Request body is optional — ignore bind errors.
	_ = c.Bind(&req)

	var jobTitle, companyName string
	if req.JobTitle != nil {
		jobTitle = *req.JobTitle
	}
	if req.CompanyName != nil {
		companyName = *req.CompanyName
	}

	suggestions, err := h.suggestionsService.SuggestDetails(c.Request().Context(), userID, uuid.UUID(id), jobTitle, companyName)
	if err != nil {
		return err
	}

	items := make([]struct {
		Content string `json:"content"`
	}, 0, len(suggestions))
	for _, s := range suggestions {
		items = append(items, struct {
			Content string `json:"content"`
		}{Content: s.Content})
	}

	return c.JSON(http.StatusOK, api.SuggestExperienceDetailsResponse{Data: items})
}

// PolishExperienceDetail handles POST /api/v1/experiences/{id}/details/{detailId}/polish.
func (h *ExperienceDetailHandler) PolishExperienceDetail(c echo.Context, id openapi_types.UUID, detailId openapi_types.UUID) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	var req api.PolishExperienceDetailRequest
	// Request body is optional — ignore bind errors.
	_ = c.Bind(&req)

	var targetJobTitle string
	if req.JobTitle != nil {
		targetJobTitle = *req.JobTitle
	}

	result, err := h.suggestionsService.PolishDetail(c.Request().Context(), userID, uuid.UUID(id), uuid.UUID(detailId), targetJobTitle)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, api.PolishExperienceDetailResponse{
		Data: struct {
			Original string `json:"original"`
			Polished string `json:"polished"`
		}{
			Original: result.Original,
			Polished: result.Polished,
		},
	})
}

// UpdateExperienceDetail handles PUT /api/v1/experiences/{id}/details/{detailId}.
func (h *ExperienceDetailHandler) UpdateExperienceDetail(c echo.Context, id openapi_types.UUID, detailId openapi_types.UUID) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	var req api.UpdateExperienceDetailRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request body.")
	}

	input := service.UpdateExperienceDetailInput{
		Content:   req.Content,
		IsVisible: req.IsVisible,
	}

	detail, err := h.detailService.UpdateDetail(c.Request().Context(), userID, uuid.UUID(detailId), input)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, api.ExperienceDetailResponse{Data: experienceDetailToAPI(*detail)})
}

// DeleteExperienceDetail handles DELETE /api/v1/experiences/{id}/details/{detailId}.
func (h *ExperienceDetailHandler) DeleteExperienceDetail(c echo.Context, id openapi_types.UUID, detailId openapi_types.UUID) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	if err := h.detailService.DeleteDetail(c.Request().Context(), userID, uuid.UUID(detailId)); err != nil {
		return err
	}

	return c.JSON(http.StatusOK, api.MessageResponse{
		Data: struct {
			Message string `json:"message"`
		}{
			Message: "Experience detail deleted successfully.",
		},
	})
}

// experienceDetailToAPI converts a service ExperienceDetailData to the OpenAPI ExperienceDetail type.
func experienceDetailToAPI(d service.ExperienceDetailData) api.ExperienceDetail {
	result := api.ExperienceDetail{
		Id:           openapi_types.UUID(d.ID),
		ExperienceId: openapi_types.UUID(d.ExperienceID),
		Content:      d.Content,
		SortOrder:    d.SortOrder,
		IsVisible:    d.IsVisible,
		CreatedAt:    d.CreatedAt.UTC().Truncate(time.Second),
		UpdatedAt:    d.UpdatedAt.UTC().Truncate(time.Second),
	}
	return result
}
