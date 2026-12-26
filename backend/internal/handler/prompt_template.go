// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package handler

import (
	"net/http"

	"github.com/flaircv/flaircv/backend/internal/api"
	"github.com/flaircv/flaircv/backend/internal/middleware"
	"github.com/flaircv/flaircv/backend/internal/service"
	"github.com/labstack/echo/v4"
	openapi_types "github.com/oapi-codegen/runtime/types"
)

// PromptTemplateHandler implements the prompt template methods of api.ServerInterface.
type PromptTemplateHandler struct {
	promptTemplateService *service.PromptTemplateService
	enabled               bool
}

// NewPromptTemplateHandler creates a new prompt template handler.
// When enabled is false all user prompt template endpoints return 404;
// platform-managed templates continue to be used for AI generation.
func NewPromptTemplateHandler(promptTemplateService *service.PromptTemplateService, enabled bool) *PromptTemplateHandler {
	return &PromptTemplateHandler{promptTemplateService: promptTemplateService, enabled: enabled}
}

// requireEnabled returns a 404 when user prompt templates are disabled on
// this deployment, hiding the feature entirely from the API surface.
func (h *PromptTemplateHandler) requireEnabled() error {
	if !h.enabled {
		return echo.NewHTTPError(http.StatusNotFound, "Not found.")
	}
	return nil
}

// ListPromptTemplates handles GET /api/v1/prompts.
// Returns both platform templates (without prompt_body) and user custom templates (with prompt_body).
func (h *PromptTemplateHandler) ListPromptTemplates(c echo.Context) error {
	if err := h.requireEnabled(); err != nil {
		return err
	}

	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	platformTemplates, err := h.promptTemplateService.ListPlatformTemplates(c.Request().Context())
	if err != nil {
		return err
	}

	customTemplates, err := h.promptTemplateService.ListCustomTemplates(c.Request().Context(), userID)
	if err != nil {
		return err
	}

	platformAPI := make([]api.PlatformTemplate, 0, len(platformTemplates))
	for _, template := range platformTemplates {
		platformAPI = append(platformAPI, platformToAPI(template))
	}

	customAPI := make([]api.CustomTemplate, 0, len(customTemplates))
	for _, template := range customTemplates {
		customAPI = append(customAPI, customToAPI(template))
	}

	return c.JSON(http.StatusOK, api.PromptTemplateListResponse{
		Data: struct {
			Custom   []api.CustomTemplate   `json:"custom"`
			Platform []api.PlatformTemplate `json:"platform"`
		}{
			Platform: platformAPI,
			Custom:   customAPI,
		},
	})
}

// ListCustomTemplates handles GET /api/v1/prompts/custom.
func (h *PromptTemplateHandler) ListCustomTemplates(c echo.Context) error {
	if err := h.requireEnabled(); err != nil {
		return err
	}

	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	templates, err := h.promptTemplateService.ListCustomTemplates(c.Request().Context(), userID)
	if err != nil {
		return err
	}

	items := make([]api.CustomTemplate, 0, len(templates))
	for _, template := range templates {
		items = append(items, customToAPI(template))
	}

	return c.JSON(http.StatusOK, api.CustomTemplateListResponse{
		Data: items,
	})
}

// CreateCustomTemplate handles POST /api/v1/prompts/custom.
func (h *PromptTemplateHandler) CreateCustomTemplate(c echo.Context) error {
	if err := h.requireEnabled(); err != nil {
		return err
	}

	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	var req api.CreateCustomTemplateRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request body.")
	}

	input := service.CreateCustomTemplateInput{
		PipelineStep: string(req.PipelineStep),
		Name:         req.Name,
		PromptBody:   req.PromptBody,
		Description:  req.Description,
		ModelHint:    req.ModelHint,
	}

	data, err := h.promptTemplateService.CreateCustomTemplate(c.Request().Context(), userID, input)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, api.CustomTemplateResponse{
		Data: customToAPI(*data),
	})
}

// UpdateCustomTemplate handles PUT /api/v1/prompts/custom/{id}.
func (h *PromptTemplateHandler) UpdateCustomTemplate(c echo.Context, id openapi_types.UUID) error {
	if err := h.requireEnabled(); err != nil {
		return err
	}

	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	var req api.UpdateCustomTemplateRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request body.")
	}

	input := service.UpdateCustomTemplateInput{
		Name:        req.Name,
		PromptBody:  req.PromptBody,
		Description: req.Description,
		ModelHint:   req.ModelHint,
	}

	data, err := h.promptTemplateService.UpdateCustomTemplate(c.Request().Context(), userID, id, input)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, api.CustomTemplateResponse{
		Data: customToAPI(*data),
	})
}

// DeleteCustomTemplate handles DELETE /api/v1/prompts/custom/{id}.
func (h *PromptTemplateHandler) DeleteCustomTemplate(c echo.Context, id openapi_types.UUID) error {
	if err := h.requireEnabled(); err != nil {
		return err
	}

	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	if err := h.promptTemplateService.DeleteCustomTemplate(c.Request().Context(), userID, id); err != nil {
		return err
	}

	return c.JSON(http.StatusOK, api.MessageResponse{
		Data: struct {
			Message string `json:"message"`
		}{
			Message: "Custom template deleted.",
		},
	})
}

// GetActiveTemplates handles GET /api/v1/prompts/active.
func (h *PromptTemplateHandler) GetActiveTemplates(c echo.Context) error {
	if err := h.requireEnabled(); err != nil {
		return err
	}

	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	templates, err := h.promptTemplateService.GetActiveTemplates(c.Request().Context(), userID)
	if err != nil {
		return err
	}

	items := make([]api.ActiveTemplateSummary, 0, len(templates))
	for _, template := range templates {
		items = append(items, activeToAPI(template))
	}

	return c.JSON(http.StatusOK, api.ActiveTemplateListResponse{
		Data: items,
	})
}

// GetActiveTemplateByStep handles GET /api/v1/prompts/active/{step}.
// Returns the full active template for a single pipeline step, including the
// prompt body and required placeholders. Used to pre-fill the custom template form.
func (h *PromptTemplateHandler) GetActiveTemplateByStep(c echo.Context, step api.PipelineStep) error {
	if err := h.requireEnabled(); err != nil {
		return err
	}

	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	data, err := h.promptTemplateService.GetActiveTemplateByStep(c.Request().Context(), userID, string(step))
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, api.ActiveTemplateDetailResponse{
		Data: activeDetailToAPI(*data),
	})
}

// SetActiveTemplate handles PUT /api/v1/prompts/active.
func (h *PromptTemplateHandler) SetActiveTemplate(c echo.Context) error {
	if err := h.requireEnabled(); err != nil {
		return err
	}

	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	var req api.SetActiveTemplateRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request body.")
	}

	input := service.SetActiveTemplateInput{
		PipelineStep: string(req.PipelineStep),
	}
	if req.TemplateId != nil {
		templateID := *req.TemplateId
		input.TemplateID = &templateID
	}

	templates, err := h.promptTemplateService.SetActiveTemplate(c.Request().Context(), userID, input)
	if err != nil {
		return err
	}

	items := make([]api.ActiveTemplateSummary, 0, len(templates))
	for _, template := range templates {
		items = append(items, activeToAPI(template))
	}

	return c.JSON(http.StatusOK, api.ActiveTemplateListResponse{
		Data: items,
	})
}

// platformToAPI converts service PlatformTemplateData to the OpenAPI type.
func platformToAPI(data service.PlatformTemplateData) api.PlatformTemplate {
	result := api.PlatformTemplate{
		Id:           data.ID,
		PipelineStep: api.PipelineStep(data.PipelineStep),
		Name:         data.Name,
		Version:      data.Version,
		IsActive:     data.IsActive,
		CreatedAt:    data.CreatedAt,
		UpdatedAt:    data.UpdatedAt,
	}

	if data.Description != "" {
		result.Description = &data.Description
	}
	if data.ModelHint != "" {
		result.ModelHint = &data.ModelHint
	}

	return result
}

// customToAPI converts service CustomTemplateData to the OpenAPI type.
func customToAPI(data service.CustomTemplateData) api.CustomTemplate {
	result := api.CustomTemplate{
		Id:           data.ID,
		PipelineStep: api.PipelineStep(data.PipelineStep),
		Name:         data.Name,
		PromptBody:   data.PromptBody,
		Version:      data.Version,
		IsActive:     data.IsActive,
		CreatedAt:    data.CreatedAt,
		UpdatedAt:    data.UpdatedAt,
	}

	if data.Description != "" {
		result.Description = &data.Description
	}
	if data.ModelHint != "" {
		result.ModelHint = &data.ModelHint
	}

	return result
}

// activeToAPI converts service ActiveTemplateData to the OpenAPI type.
func activeToAPI(data service.ActiveTemplateData) api.ActiveTemplateSummary {
	result := api.ActiveTemplateSummary{
		PipelineStep: api.PipelineStep(data.PipelineStep),
		TemplateId:   data.TemplateID,
		Name:         data.Name,
		OwnerType:    api.ActiveTemplateSummaryOwnerType(data.OwnerType),
		Version:      data.Version,
	}

	if data.Description != "" {
		result.Description = &data.Description
	}
	if data.ModelHint != "" {
		result.ModelHint = &data.ModelHint
	}

	return result
}

// activeDetailToAPI converts service ActiveTemplateDetailData to the OpenAPI type.
func activeDetailToAPI(data service.ActiveTemplateDetailData) api.ActiveTemplateDetail {
	result := api.ActiveTemplateDetail{
		PipelineStep:         api.PipelineStep(data.PipelineStep),
		TemplateId:           data.TemplateID,
		Name:                 data.Name,
		OwnerType:            api.ActiveTemplateDetailOwnerType(data.OwnerType),
		PromptBody:           data.PromptBody,
		Version:              data.Version,
		RequiredPlaceholders: data.RequiredPlaceholders,
	}

	if data.Description != "" {
		result.Description = &data.Description
	}
	if data.ModelHint != "" {
		result.ModelHint = &data.ModelHint
	}

	return result
}
