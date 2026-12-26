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

// SkillHandler implements the skill methods of api.ServerInterface.
type SkillHandler struct {
	skillService *service.SkillService
}

// NewSkillHandler creates a new skill handler.
func NewSkillHandler(skillService *service.SkillService) *SkillHandler {
	return &SkillHandler{skillService: skillService}
}

// ListSkills handles GET /api/v1/skills.
func (h *SkillHandler) ListSkills(c echo.Context, params api.ListSkillsParams) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	category := ""
	if params.Category != nil {
		category = *params.Category
	}

	skills, err := h.skillService.ListSkills(c.Request().Context(), userID, category)
	if err != nil {
		return err
	}

	items := make([]api.Skill, 0, len(skills))
	for _, skill := range skills {
		items = append(items, skillToAPI(skill))
	}

	return c.JSON(http.StatusOK, api.SkillListResponse{Data: items})
}

// CreateSkill handles POST /api/v1/skills.
func (h *SkillHandler) CreateSkill(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	var req api.CreateSkillRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request body.")
	}

	input := service.CreateSkillInput{
		Name:            req.Name,
		Category:        req.Category,
		Proficiency:     req.Proficiency,
		YearsExperience: req.YearsExperience,
	}

	skill, err := h.skillService.CreateSkill(c.Request().Context(), userID, input)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, api.SkillResponse{Data: skillToAPI(*skill)})
}

// GetSkill handles GET /api/v1/skills/{id}.
func (h *SkillHandler) GetSkill(c echo.Context, id openapi_types.UUID) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	skill, err := h.skillService.GetSkill(c.Request().Context(), userID, uuid.UUID(id))
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, api.SkillResponse{Data: skillToAPI(*skill)})
}

// UpdateSkill handles PUT /api/v1/skills/{id}.
func (h *SkillHandler) UpdateSkill(c echo.Context, id openapi_types.UUID) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	var req api.UpdateSkillRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request body.")
	}

	input := service.UpdateSkillInput{
		Name:     req.Name,
		Category: req.Category,
	}

	// Proficiency uses double-pointer: nullable field.
	if req.Proficiency != nil {
		if *req.Proficiency == "" {
			// Sent as empty string → clear the field.
			var nilStr *string
			input.Proficiency = &nilStr
		} else {
			val := *req.Proficiency
			ptr := &val
			input.Proficiency = &ptr
		}
	}

	// YearsExperience uses double-pointer: nullable field.
	if req.YearsExperience != nil {
		val := *req.YearsExperience
		ptr := &val
		input.YearsExperience = &ptr
	}

	skill, err := h.skillService.UpdateSkill(c.Request().Context(), userID, uuid.UUID(id), input)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, api.SkillResponse{Data: skillToAPI(*skill)})
}

// DeleteSkill handles DELETE /api/v1/skills/{id}.
func (h *SkillHandler) DeleteSkill(c echo.Context, id openapi_types.UUID) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	if err := h.skillService.DeleteSkill(c.Request().Context(), userID, uuid.UUID(id)); err != nil {
		return err
	}

	return c.JSON(http.StatusOK, api.MessageResponse{
		Data: struct {
			Message string `json:"message"`
		}{
			Message: "Skill deleted successfully.",
		},
	})
}

// BulkDeleteSkills handles POST /api/v1/skills/bulk-delete.
func (h *SkillHandler) BulkDeleteSkills(c echo.Context) error {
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

	deletedCount, err := h.skillService.BulkDeleteSkills(c.Request().Context(), userID, ids)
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

// ListSkillAccomplishments handles GET /api/v1/skills/{id}/accomplishments.
func (h *SkillHandler) ListSkillAccomplishments(c echo.Context, id openapi_types.UUID) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	accomplishments, err := h.skillService.ListSkillAccomplishments(c.Request().Context(), userID, uuid.UUID(id))
	if err != nil {
		return err
	}

	items := make([]api.Accomplishment, 0, len(accomplishments))
	for _, acc := range accomplishments {
		items = append(items, accomplishmentToAPI(acc))
	}

	return c.JSON(http.StatusOK, api.AccomplishmentListResponse{Data: items})
}

// LinkSkillAccomplishment handles PUT /api/v1/skills/{id}/accomplishments/{accomplishmentId}.
func (h *SkillHandler) LinkSkillAccomplishment(c echo.Context, id openapi_types.UUID, accomplishmentId openapi_types.UUID) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	if err := h.skillService.LinkSkillAccomplishment(c.Request().Context(), userID, uuid.UUID(id), uuid.UUID(accomplishmentId)); err != nil {
		return err
	}

	return c.JSON(http.StatusOK, api.MessageResponse{
		Data: struct {
			Message string `json:"message"`
		}{
			Message: "Accomplishment linked to skill.",
		},
	})
}

// UnlinkSkillAccomplishment handles DELETE /api/v1/skills/{id}/accomplishments/{accomplishmentId}.
func (h *SkillHandler) UnlinkSkillAccomplishment(c echo.Context, id openapi_types.UUID, accomplishmentId openapi_types.UUID) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	if err := h.skillService.UnlinkSkillAccomplishment(c.Request().Context(), userID, uuid.UUID(id), uuid.UUID(accomplishmentId)); err != nil {
		return err
	}

	return c.JSON(http.StatusOK, api.MessageResponse{
		Data: struct {
			Message string `json:"message"`
		}{
			Message: "Accomplishment unlinked from skill.",
		},
	})
}

// skillToAPI converts service SkillData to the OpenAPI type.
func skillToAPI(skill service.SkillData) api.Skill {
	result := api.Skill{
		Id:        openapi_types.UUID(skill.ID),
		Name:      skill.Name,
		Category:  skill.Category,
		CreatedAt: skill.CreatedAt.UTC().Truncate(time.Second),
	}

	if skill.Proficiency != "" {
		result.Proficiency = &skill.Proficiency
	}
	if skill.YearsExperience != nil {
		result.YearsExperience = skill.YearsExperience
	}

	return result
}
