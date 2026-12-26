// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package handler

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/flaircv/flaircv/backend/internal/api"
	"github.com/flaircv/flaircv/backend/internal/middleware"
	"github.com/flaircv/flaircv/backend/internal/service"
	openapi_types "github.com/oapi-codegen/runtime/types"
)

// CoverLetterHandler handles cover letter HTTP requests.
type CoverLetterHandler struct {
	service *service.CoverLetterService
}

// NewCoverLetterHandler creates a new cover letter handler.
func NewCoverLetterHandler(service *service.CoverLetterService) *CoverLetterHandler {
	return &CoverLetterHandler{service: service}
}

// GenerateCoverLetter handles POST /api/v1/jobs/{id}/cover-letter.
func (h *CoverLetterHandler) GenerateCoverLetter(c echo.Context, id openapi_types.UUID) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	result, err := h.service.GenerateCoverLetter(c.Request().Context(), userID, uuid.UUID(id))
	if err != nil {
		return err
	}

	inputTokens := result.InputTokens
	outputTokens := result.OutputTokens
	modelUsed := result.ModelUsed

	return c.JSON(http.StatusCreated, api.CoverLetterResponse{
		Data: struct {
			Content          string             `json:"content"`
			InputTokens      *int               `json:"input_tokens,omitempty"`
			JobApplicationId openapi_types.UUID `json:"job_application_id"`
			ModelUsed        *string            `json:"model_used,omitempty"`
			OutputTokens     *int               `json:"output_tokens,omitempty"`
		}{
			JobApplicationId: openapi_types.UUID(result.JobApplicationID),
			Content:          result.Content,
			ModelUsed:        &modelUsed,
			InputTokens:      &inputTokens,
			OutputTokens:     &outputTokens,
		},
	})
}

// GetCoverLetter handles GET /api/v1/jobs/{id}/cover-letter.
func (h *CoverLetterHandler) GetCoverLetter(c echo.Context, id openapi_types.UUID) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	result, err := h.service.GetCoverLetter(c.Request().Context(), userID, uuid.UUID(id))
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, api.CoverLetterResponse{
		Data: struct {
			Content          string             `json:"content"`
			InputTokens      *int               `json:"input_tokens,omitempty"`
			JobApplicationId openapi_types.UUID `json:"job_application_id"`
			ModelUsed        *string            `json:"model_used,omitempty"`
			OutputTokens     *int               `json:"output_tokens,omitempty"`
		}{
			JobApplicationId: openapi_types.UUID(result.JobApplicationID),
			Content:          result.Content,
		},
	})
}
