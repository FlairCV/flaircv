// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/flaircv/flaircv/backend/internal/api"
	"github.com/flaircv/flaircv/backend/internal/middleware"
	"github.com/flaircv/flaircv/backend/internal/service"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	openapi_types "github.com/oapi-codegen/runtime/types"
)

// CVGenerationHandler implements the CV generation methods of api.ServerInterface.
type CVGenerationHandler struct {
	cvGenerationService *service.CVGenerationService
}

// NewCVGenerationHandler creates a new CV generation handler.
func NewCVGenerationHandler(cvGenerationService *service.CVGenerationService) *CVGenerationHandler {
	return &CVGenerationHandler{cvGenerationService: cvGenerationService}
}

// GenerateCV handles POST /api/v1/jobs/{id}/generate.
// The AI pipeline runs in a background goroutine — this handler returns 202
// Accepted immediately. The frontend polls GET /api/v1/jobs/{id} for status.
// Accepts an optional JSON body with per-generation overrides for
// max_accomplishments and max_experience_details.
func (h *CVGenerationHandler) GenerateCV(c echo.Context, id openapi_types.UUID) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	// Parse optional request body for generation overrides.
	var opts service.GenerateCVOptions
	var req api.GenerateCVRequest
	if bindErr := c.Bind(&req); bindErr != nil {
		slog.Debug("GenerateCV: body bind failed (may be empty body)",
			slog.String("error", bindErr.Error()),
			slog.String("content_type", c.Request().Header.Get("Content-Type")),
		)
	}
	if req.MaxAccomplishments != nil {
		opts.MaxAccomplishments = *req.MaxAccomplishments
	}
	if req.MaxExperienceDetails != nil {
		opts.MaxExperienceDetails = *req.MaxExperienceDetails
	}

	slog.Info("GenerateCV handler",
		slog.String("job_id", id.String()),
		slog.Any("max_accomplishments", req.MaxAccomplishments),
		slog.Any("max_experience_details", req.MaxExperienceDetails),
	)

	if err := h.cvGenerationService.GenerateCV(c.Request().Context(), userID, uuid.UUID(id), opts); err != nil {
		return err
	}

	return c.JSON(http.StatusAccepted, map[string]interface{}{
		"message": "CV generation started",
		"status":  "generating",
	})
}

// GetGeneratedCV handles GET /api/v1/jobs/{id}/cv.
func (h *CVGenerationHandler) GetGeneratedCV(c echo.Context, id openapi_types.UUID) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	cv, err := h.cvGenerationService.GetGeneratedCV(c.Request().Context(), userID, uuid.UUID(id))
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, api.GeneratedCVResponse{Data: generatedCVToAPI(*cv)})
}

// generatedCVToAPI converts service GeneratedCVData to the OpenAPI type.
func generatedCVToAPI(cv service.GeneratedCVData) api.GeneratedCV {
	result := api.GeneratedCV{
		Id:               openapi_types.UUID(cv.ID),
		JobApplicationId: openapi_types.UUID(cv.JobApplicationID),
		TemplateId:       cv.TemplateID,
		InputTokens:      cv.InputTokens,
		OutputTokens:     cv.OutputTokens,
		TotalCost:        cv.TotalCost,
		CreatedAt:        cv.CreatedAt.UTC().Truncate(time.Second),
	}

	// Parse CVContent from raw JSON into map.
	if len(cv.CVContent) > 0 {
		var content map[string]interface{}
		if err := json.Unmarshal(cv.CVContent, &content); err == nil {
			result.CvContent = content
		} else {
			result.CvContent = map[string]interface{}{
				"raw": string(cv.CVContent),
			}
		}
	}

	if cv.CVHtml != "" {
		result.CvHtml = &cv.CVHtml
	}
	if cv.AIModelUsed != "" {
		result.AiModelUsed = &cv.AIModelUsed
	}
	if cv.GenerationTimeMs > 0 {
		result.GenerationTimeMs = &cv.GenerationTimeMs
	}

	return result
}
