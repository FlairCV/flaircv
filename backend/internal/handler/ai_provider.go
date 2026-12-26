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

// AIProviderHandler implements the AI provider methods of api.ServerInterface.
type AIProviderHandler struct {
	aiProviderService *service.AIProviderService
}

// NewAIProviderHandler creates a new AI provider handler.
func NewAIProviderHandler(aiProviderService *service.AIProviderService) *AIProviderHandler {
	return &AIProviderHandler{aiProviderService: aiProviderService}
}

// GetAIProvider handles GET /api/v1/ai-provider.
func (h *AIProviderHandler) GetAIProvider(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	data, err := h.aiProviderService.GetAIProvider(c.Request().Context(), userID)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, api.AIProviderResponse{
		Data: aiProviderToAPI(data),
	})
}

// UpdateAIProvider handles PUT /api/v1/ai-provider.
func (h *AIProviderHandler) UpdateAIProvider(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	var req api.UpdateAIProviderRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request body.")
	}

	input := service.UpdateAIProviderInput{
		Provider: string(req.Provider),
	}
	if req.ApiKey != nil {
		input.APIKey = req.ApiKey
	}
	if req.EndpointUrl != nil {
		input.EndpointURL = req.EndpointUrl
	}
	if req.Model != nil {
		input.Model = req.Model
	}
	if req.MaxTokens != nil {
		input.MaxTokens = req.MaxTokens
	}

	data, err := h.aiProviderService.UpdateAIProvider(c.Request().Context(), userID, input)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, api.AIProviderResponse{
		Data: aiProviderToAPI(data),
	})
}

// DeleteAIProviderKey handles DELETE /api/v1/ai-provider/key.
func (h *AIProviderHandler) DeleteAIProviderKey(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	data, err := h.aiProviderService.RemoveAIProviderKey(c.Request().Context(), userID)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, api.AIProviderResponse{
		Data: aiProviderToAPI(data),
	})
}

// ValidateAIProvider handles POST /api/v1/ai-provider/validate.
func (h *AIProviderHandler) ValidateAIProvider(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	if err := h.aiProviderService.ValidateAIProvider(c.Request().Context(), userID); err != nil {
		return err
	}

	return c.JSON(http.StatusOK, api.MessageResponse{
		Data: struct {
			Message string `json:"message"`
		}{
			Message: "API key is valid.",
		},
	})
}

// TestAIEndpoint handles POST /api/v1/ai-provider/test-endpoint.
func (h *AIProviderHandler) TestAIEndpoint(c echo.Context) error {
	_, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	var req api.TestAIEndpointRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request body.")
	}

	input := service.TestAIEndpointInput{
		APIKey:      req.ApiKey,
		EndpointURL: req.EndpointUrl,
	}

	if err := h.aiProviderService.TestAIEndpoint(c.Request().Context(), input); err != nil {
		return err
	}

	return c.JSON(http.StatusOK, api.MessageResponse{
		Data: struct {
			Message string `json:"message"`
		}{
			Message: "Endpoint is reachable and API key is valid.",
		},
	})
}

// ListAIModels handles POST /api/v1/ai-provider/models.
func (h *AIProviderHandler) ListAIModels(c echo.Context) error {
	_, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	var req api.ListAIModelsRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request body.")
	}

	input := service.ListAIModelsInput{
		Provider: string(req.Provider),
		APIKey:   req.ApiKey,
	}
	if req.EndpointUrl != nil {
		input.EndpointURL = *req.EndpointUrl
	}

	models, err := h.aiProviderService.ListAIModels(c.Request().Context(), input)
	if err != nil {
		return err
	}

	apiModels := make([]api.AIModel, 0, len(models))
	for _, m := range models {
		am := api.AIModel{Id: m.ID}
		if m.Name != "" {
			am.Name = &m.Name
		}
		apiModels = append(apiModels, am)
	}

	return c.JSON(http.StatusOK, api.ListAIModelsResponse{
		Data: apiModels,
	})
}

// aiProviderToAPI converts service AIProviderData to the OpenAPI type.
func aiProviderToAPI(data *service.AIProviderData) api.AIProviderSettings {
	result := api.AIProviderSettings{
		Provider:    api.AIProviderSettingsProvider(data.Provider),
		ByokEnabled: data.BYOKEnabled,
		HasApiKey:   data.HasAPIKey,
	}

	if data.ServerProvider != "" {
		result.ServerProvider = &data.ServerProvider
	}

	if data.MaskedAPIKey != "" {
		result.MaskedApiKey = &data.MaskedAPIKey
	}

	if data.EndpointURL != "" {
		result.EndpointUrl = &data.EndpointURL
	}

	if data.Model != "" {
		result.Model = &data.Model
	}

	if data.MaxTokens > 0 {
		result.MaxTokens = &data.MaxTokens
	}

	return result
}
