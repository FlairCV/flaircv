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

// EducationHandler implements the education methods of api.ServerInterface.
type EducationHandler struct {
	educationService *service.EducationService
	polish           *service.EducationPolishService
}

// NewEducationHandler creates a new education handler.
func NewEducationHandler(educationService *service.EducationService, polish *service.EducationPolishService) *EducationHandler {
	return &EducationHandler{educationService: educationService, polish: polish}
}

// PolishEducation handles POST /api/v1/education/{id}/polish.
// Rewrites the education description into polished CV text, or drafts one
// from the degree, field of study and institution when it is empty. Inline
// fields in the body take precedence over the saved entry (create-mode).
func (h *EducationHandler) PolishEducation(c echo.Context, id openapi_types.UUID) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}
	var req api.PolishEducationRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request body.")
	}

	var inline *service.PolishEducationInput
	if req.Institution != nil || req.Degree != nil || req.FieldOfStudy != nil || req.Description != nil {
		inline = &service.PolishEducationInput{
			Institution:  derefString(req.Institution),
			Degree:       derefString(req.Degree),
			FieldOfStudy: derefString(req.FieldOfStudy),
			Description:  derefString(req.Description),
		}
		if req.IsCertification != nil {
			inline.IsCertification = *req.IsCertification
		}
	}

	result, err := h.polish.Polish(c.Request().Context(), userID, uuid.UUID(id), inline)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, api.PolishEducationResponse{
		Data: struct {
			Original string `json:"original"`
			Polished string `json:"polished"`
		}{
			Original: result.Original,
			Polished: result.Polished,
		},
	})
}

// ListEducation handles GET /api/v1/education.
func (h *EducationHandler) ListEducation(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	entries, err := h.educationService.ListEducation(c.Request().Context(), userID)
	if err != nil {
		return err
	}

	items := make([]api.Education, 0, len(entries))
	for _, entry := range entries {
		items = append(items, educationToAPI(entry))
	}

	return c.JSON(http.StatusOK, api.EducationListResponse{Data: items})
}

// CreateEducation handles POST /api/v1/education.
func (h *EducationHandler) CreateEducation(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	var req api.CreateEducationRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request body.")
	}

	input := service.CreateEducationInput{
		Institution:  req.Institution,
		Degree:       req.Degree,
		FieldOfStudy: req.FieldOfStudy,
		GPA:          req.Gpa,
		Description:  req.Description,
	}
	if req.IsCertification != nil {
		input.IsCertification = *req.IsCertification
	}

	if req.StartDate != nil {
		input.StartDate = req.StartDate
	}
	if req.EndDate != nil {
		input.EndDate = req.EndDate
	}

	entry, err := h.educationService.CreateEducation(c.Request().Context(), userID, input)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, api.EducationResponse{Data: educationToAPI(*entry)})
}

// GetEducation handles GET /api/v1/education/{id}.
func (h *EducationHandler) GetEducation(c echo.Context, id openapi_types.UUID) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	entry, err := h.educationService.GetEducation(c.Request().Context(), userID, uuid.UUID(id))
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, api.EducationResponse{Data: educationToAPI(*entry)})
}

// UpdateEducation handles PUT /api/v1/education/{id}.
func (h *EducationHandler) UpdateEducation(c echo.Context, id openapi_types.UUID) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	var req api.UpdateEducationRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request body.")
	}

	input := service.UpdateEducationInput{
		Institution: req.Institution,
	}

	// Handle nullable string fields with double-pointer pattern.
	if req.Degree != nil {
		if *req.Degree == "" {
			var nilStr *string
			input.Degree = &nilStr
		} else {
			val := *req.Degree
			ptr := &val
			input.Degree = &ptr
		}
	}

	if req.FieldOfStudy != nil {
		if *req.FieldOfStudy == "" {
			var nilStr *string
			input.FieldOfStudy = &nilStr
		} else {
			val := *req.FieldOfStudy
			ptr := &val
			input.FieldOfStudy = &ptr
		}
	}

	if req.Gpa != nil {
		if *req.Gpa == "" {
			var nilStr *string
			input.GPA = &nilStr
		} else {
			val := *req.Gpa
			ptr := &val
			input.GPA = &ptr
		}
	}

	if req.Description != nil {
		if *req.Description == "" {
			var nilStr *string
			input.Description = &nilStr
		} else {
			val := *req.Description
			ptr := &val
			input.Description = &ptr
		}
	}

	// Handle nullable date fields (double-pointer pattern: nil=no change, *nil=clear, *val=set).
	if req.StartDate != nil {
		if *req.StartDate == "" {
			var nilStr *string
			input.StartDate = &nilStr
		} else {
			val := *req.StartDate
			ptr := &val
			input.StartDate = &ptr
		}
	}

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

	if req.IsCertification != nil {
		input.IsCertification = req.IsCertification
	}
	input.IsVisible = req.IsVisible

	entry, err := h.educationService.UpdateEducation(c.Request().Context(), userID, uuid.UUID(id), input)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, api.EducationResponse{Data: educationToAPI(*entry)})
}

// DeleteEducation handles DELETE /api/v1/education/{id}.
func (h *EducationHandler) DeleteEducation(c echo.Context, id openapi_types.UUID) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	if err := h.educationService.DeleteEducation(c.Request().Context(), userID, uuid.UUID(id)); err != nil {
		return err
	}

	return c.JSON(http.StatusOK, api.MessageResponse{
		Data: struct {
			Message string `json:"message"`
		}{
			Message: "Education entry deleted successfully.",
		},
	})
}

// BulkDeleteEducation handles POST /api/v1/education/bulk-delete.
func (h *EducationHandler) BulkDeleteEducation(c echo.Context) error {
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

	deletedCount, err := h.educationService.BulkDeleteEducation(c.Request().Context(), userID, ids)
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

// educationToAPI converts service EducationData to the OpenAPI type.
func educationToAPI(edu service.EducationData) api.Education {
	result := api.Education{
		Id:          openapi_types.UUID(edu.ID),
		Institution: edu.Institution,
		SortOrder:   edu.SortOrder,
		IsVisible:   edu.IsVisible,
		CreatedAt:   edu.CreatedAt.UTC().Truncate(time.Second),
		UpdatedAt:   edu.UpdatedAt.UTC().Truncate(time.Second),
	}

	if edu.Degree != "" {
		result.Degree = &edu.Degree
	}
	if edu.FieldOfStudy != "" {
		result.FieldOfStudy = &edu.FieldOfStudy
	}
	if edu.StartDate != "" {
		result.StartDate = &edu.StartDate
	}
	if edu.EndDate != "" {
		result.EndDate = &edu.EndDate
	}
	if edu.GPA != "" {
		result.Gpa = &edu.GPA
	}
	if edu.Description != "" {
		result.Description = &edu.Description
	}
	if edu.IsCertification {
		result.IsCertification = &edu.IsCertification
	}

	return result
}
