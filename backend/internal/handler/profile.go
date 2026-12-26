// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/flaircv/flaircv/backend/internal/api"
	"github.com/flaircv/flaircv/backend/internal/middleware"
	"github.com/flaircv/flaircv/backend/internal/service"
	"github.com/labstack/echo/v4"
	openapi_types "github.com/oapi-codegen/runtime/types"
)

// ProfileHandler implements the profile-related methods of api.ServerInterface.
type ProfileHandler struct {
	profileService *service.ProfileService
	polishService  *service.ProfileSummaryPolishService
}

// NewProfileHandler creates a new profile handler.
func NewProfileHandler(profileService *service.ProfileService, polishService *service.ProfileSummaryPolishService) *ProfileHandler {
	return &ProfileHandler{
		profileService: profileService,
		polishService:  polishService,
	}
}

// GetProfile handles GET /api/v1/profile.
func (h *ProfileHandler) GetProfile(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	profile, err := h.profileService.GetProfile(c.Request().Context(), userID)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, profileToResponse(profile))
}

// UpdateProfile handles PUT /api/v1/profile.
func (h *ProfileHandler) UpdateProfile(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	var req api.UpdateProfileRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request body.")
	}

	input := service.UpdateProfileInput{
		Name:                 req.Name,
		Phone:                req.Phone,
		Address:              req.Address,
		ProfessionalSummary:  req.ProfessionalSummary,
		LinkedinURL:          req.LinkedinUrl,
		GithubURL:            req.GithubUrl,
		PortfolioURL:         req.PortfolioUrl,
		CustomOutputLanguage: req.CustomOutputLanguage,
		PhotoURL:             req.PhotoUrl,
	}
	if req.OutputLanguageMode != nil {
		mode := string(*req.OutputLanguageMode)
		input.OutputLanguageMode = &mode
	}
	if req.PhotoSettings != nil {
		raw, _ := json.Marshal(req.PhotoSettings)
		input.PhotoSettings = raw
	}

	profile, err := h.profileService.UpdateProfile(c.Request().Context(), userID, input)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, profileToResponse(profile))
}

// PolishProfileSummary handles POST /api/v1/profile/polish-summary.
func (h *ProfileHandler) PolishProfileSummary(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	var req api.PolishProfileSummaryRequest
	if err := c.Bind(&req); err != nil {
		// Body is optional — ignore bind errors.
		req = api.PolishProfileSummaryRequest{}
	}

	var inlineSummary string
	if req.Summary != nil {
		inlineSummary = *req.Summary
	}

	includeExperiences := req.IncludeExperiences != nil && *req.IncludeExperiences

	result, err := h.polishService.PolishProfileSummary(c.Request().Context(), userID, inlineSummary, includeExperiences)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, api.PolishProfileSummaryResponse{
		Data: struct {
			Original string `json:"original"`
			Polished string `json:"polished"`
		}{
			Original: result.Original,
			Polished: result.Polished,
		},
	})
}

// profileToResponse converts a ProfileData to the OpenAPI ProfileResponse type.
func profileToResponse(profile *service.ProfileData) api.ProfileResponse {
	resp := api.ProfileResponse{}
	resp.Data.Id = openapi_types.UUID(profile.ID)
	resp.Data.Email = openapi_types.Email(profile.Email)
	resp.Data.AiProvider = api.ProfileAiProvider(profile.AiProvider)
	resp.Data.CreditBalance = profile.CreditBalance
	resp.Data.CreatedAt = profile.CreatedAt.UTC().Truncate(time.Second)

	if profile.Name != "" {
		resp.Data.Name = &profile.Name
	}
	if profile.Phone != "" {
		resp.Data.Phone = &profile.Phone
	}
	if profile.Address != "" {
		resp.Data.Address = &profile.Address
	}
	if profile.ProfessionalSummary != "" {
		resp.Data.ProfessionalSummary = &profile.ProfessionalSummary
	}
	if profile.LinkedinURL != "" {
		resp.Data.LinkedinUrl = &profile.LinkedinURL
	}
	if profile.GithubURL != "" {
		resp.Data.GithubUrl = &profile.GithubURL
	}
	if profile.PortfolioURL != "" {
		resp.Data.PortfolioUrl = &profile.PortfolioURL
	}
	if profile.DetectedCVLanguageCode != "" {
		resp.Data.DetectedCvLanguageCode = &profile.DetectedCVLanguageCode
	}
	if profile.DetectedCVLanguageLabel != "" {
		resp.Data.DetectedCvLanguageLabel = &profile.DetectedCVLanguageLabel
	}
	if profile.OutputLanguageMode != "" {
		mode := api.ProfileOutputLanguageMode(profile.OutputLanguageMode)
		resp.Data.OutputLanguageMode = &mode
	}
	if profile.CustomOutputLanguage != "" {
		resp.Data.CustomOutputLanguage = &profile.CustomOutputLanguage
	}
	if profile.PhotoURL != "" {
		resp.Data.PhotoUrl = &profile.PhotoURL
	}
	if len(profile.PhotoSettings) > 0 && string(profile.PhotoSettings) != "{}" {
		var ps api.PhotoSettings
		if err := json.Unmarshal(profile.PhotoSettings, &ps); err == nil {
			resp.Data.PhotoSettings = &ps
		}
	}

	if !profile.UpdatedAt.IsZero() {
		updatedAt := profile.UpdatedAt.UTC().Truncate(time.Second)
		resp.Data.UpdatedAt = &updatedAt
	}

	return resp
}
