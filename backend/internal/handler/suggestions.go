// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package handler

import (
	"net/http"

	"github.com/flaircv/flaircv/backend/internal/api"
	"github.com/flaircv/flaircv/backend/internal/middleware"
	"github.com/flaircv/flaircv/backend/internal/service"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

// SuggestionsHandler handles accomplishment suggestion HTTP requests.
type SuggestionsHandler struct {
	service *service.SuggestionsService
}

// NewSuggestionsHandler creates a new suggestions handler.
func NewSuggestionsHandler(service *service.SuggestionsService) *SuggestionsHandler {
	return &SuggestionsHandler{service: service}
}

// SuggestAccomplishments handles POST /api/v1/accomplishments/suggest.
func (h *SuggestionsHandler) SuggestAccomplishments(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	var req api.SuggestAccomplishmentsRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request body.")
	}

	var jobTitle string
	if req.JobTitle != nil {
		jobTitle = *req.JobTitle
	}

	includeJobDescriptions := true
	if req.IncludeJobDescriptions != nil {
		includeJobDescriptions = *req.IncludeJobDescriptions
	}

	includeRoleHighlights := true
	if req.IncludeRoleHighlights != nil {
		includeRoleHighlights = *req.IncludeRoleHighlights
	}

	if jobTitle == "" && !includeJobDescriptions && !includeRoleHighlights {
		return echo.NewHTTPError(http.StatusBadRequest, "At least one of job_title, include_job_descriptions, or include_role_highlights must be provided.")
	}

	suggestions, err := h.service.SuggestAccomplishments(c.Request().Context(), userID, jobTitle, includeJobDescriptions, includeRoleHighlights)
	if err != nil {
		return err
	}

	responseData := make([]struct {
		Category      *string   `json:"category,omitempty"`
		Description   string    `json:"description"`
		Impact        *string   `json:"impact,omitempty"`
		SuggestedTags *[]string `json:"suggested_tags,omitempty"`
	}, 0, len(suggestions))

	for _, suggestion := range suggestions {
		item := struct {
			Category      *string   `json:"category,omitempty"`
			Description   string    `json:"description"`
			Impact        *string   `json:"impact,omitempty"`
			SuggestedTags *[]string `json:"suggested_tags,omitempty"`
		}{
			Description: suggestion.Description,
		}

		if suggestion.Impact != "" {
			impact := suggestion.Impact
			item.Impact = &impact
		}
		if suggestion.Category != "" {
			category := suggestion.Category
			item.Category = &category
		}
		if len(suggestion.SuggestedTags) > 0 {
			tags := make([]string, len(suggestion.SuggestedTags))
			copy(tags, suggestion.SuggestedTags)
			item.SuggestedTags = &tags
		}

		responseData = append(responseData, item)
	}

	return c.JSON(http.StatusOK, api.SuggestAccomplishmentsResponse{
		Data: responseData,
	})
}

// SuggestSkills handles POST /api/v1/skills/suggest.
func (h *SuggestionsHandler) SuggestSkills(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	var req api.SuggestSkillsRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request body.")
	}

	var jobTitle string
	if req.JobTitle != nil {
		jobTitle = *req.JobTitle
	}

	includeExperiences := true
	if req.IncludeExperiences != nil {
		includeExperiences = *req.IncludeExperiences
	}

	includeAccomplishments := true
	if req.IncludeAccomplishments != nil {
		includeAccomplishments = *req.IncludeAccomplishments
	}

	// At least one context source must be provided.
	if jobTitle == "" && !includeExperiences && !includeAccomplishments {
		return echo.NewHTTPError(http.StatusBadRequest, "At least one of job_title, include_experiences, or include_accomplishments must be provided.")
	}

	suggestions, err := h.service.SuggestSkills(c.Request().Context(), userID, jobTitle, includeExperiences, includeAccomplishments)
	if err != nil {
		return err
	}

	responseData := make([]struct {
		Category    string  `json:"category"`
		Name        string  `json:"name"`
		Proficiency *string `json:"proficiency,omitempty"`
	}, 0, len(suggestions))

	for _, suggestion := range suggestions {
		item := struct {
			Category    string  `json:"category"`
			Name        string  `json:"name"`
			Proficiency *string `json:"proficiency,omitempty"`
		}{
			Name:     suggestion.Name,
			Category: suggestion.Category,
		}

		if suggestion.Proficiency != "" {
			prof := suggestion.Proficiency
			item.Proficiency = &prof
		}

		responseData = append(responseData, item)
	}

	return c.JSON(http.StatusOK, api.SuggestSkillsResponse{
		Data: responseData,
	})
}

// SuggestAccomplishmentTags handles POST /api/v1/accomplishments/suggest-tags.
func (h *SuggestionsHandler) SuggestAccomplishmentTags(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	var req api.SuggestAccomplishmentTagsRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request body.")
	}

	if req.Description == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "description is required.")
	}

	impact := ""
	if req.Impact != nil {
		impact = *req.Impact
	}
	category := ""
	if req.Category != nil {
		category = *req.Category
	}
	var existingTags []string
	if req.ExistingTags != nil {
		existingTags = *req.ExistingTags
	}

	tags, err := h.service.SuggestAccomplishmentTags(c.Request().Context(), userID, req.Description, impact, category, existingTags)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, api.SuggestAccomplishmentTagsResponse{
		Tags: tags,
	})
}

// BulkCreateAccomplishments handles POST /api/v1/accomplishments/bulk.
func (h *SuggestionsHandler) BulkCreateAccomplishments(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	var req api.BulkCreateAccomplishmentsRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request body.")
	}

	if len(req.Accomplishments) == 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "At least one accomplishment is required.")
	}

	inputs := make([]service.CreateAccomplishmentInput, 0, len(req.Accomplishments))
	for _, accomplishment := range req.Accomplishments {
		input := service.CreateAccomplishmentInput{
			Description: accomplishment.Description,
			Impact:      accomplishment.Impact,
			Category:    accomplishment.Category,
			Tags:        derefStringSlice(accomplishment.Tags),
		}

		if accomplishment.ExperienceId != nil {
			expID := uuid.UUID(*accomplishment.ExperienceId)
			input.ExperienceID = &expID
		}

		inputs = append(inputs, input)
	}

	accomplishments, err := h.service.BulkCreateAccomplishments(c.Request().Context(), userID, inputs)
	if err != nil {
		return err
	}

	items := make([]api.Accomplishment, 0, len(accomplishments))
	for _, accomplishment := range accomplishments {
		items = append(items, accomplishmentToAPI(accomplishment))
	}

	return c.JSON(http.StatusCreated, api.AccomplishmentListResponse{Data: items})
}
