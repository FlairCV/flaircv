// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package handler

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/flaircv/flaircv/backend/internal/api"
	"github.com/flaircv/flaircv/backend/internal/middleware"
	"github.com/flaircv/flaircv/backend/internal/service"
)

// CustomSectionHandler handles custom section and entry CRUD.
type CustomSectionHandler struct {
	svc          *service.CustomSectionService
	grammarCheck *service.CustomSectionGrammarCheckService
	polish       *service.CustomSectionPolishService
}

// NewCustomSectionHandler creates a new custom section handler.
func NewCustomSectionHandler(svc *service.CustomSectionService, grammarCheck *service.CustomSectionGrammarCheckService, polish *service.CustomSectionPolishService) *CustomSectionHandler {
	return &CustomSectionHandler{svc: svc, grammarCheck: grammarCheck, polish: polish}
}

// ---------------------------------------------------------------------------
// Sections
// ---------------------------------------------------------------------------

func (h *CustomSectionHandler) ListCustomSections(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}
	sections, err := h.svc.ListSections(c.Request().Context(), userID)
	if err != nil {
		return err
	}
	items := make([]api.CustomSection, len(sections))
	for i, s := range sections {
		items[i] = customSectionToAPI(s)
	}
	return c.JSON(http.StatusOK, api.CustomSectionListResponse{Data: items})
}

func (h *CustomSectionHandler) CreateCustomSection(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}
	var req api.CreateCustomSectionRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request body.")
	}
	input := service.CreateCustomSectionInput{
		Title:     req.Title,
		IsVisible: req.IsVisible,
	}
	data, err := h.svc.CreateSection(c.Request().Context(), userID, input)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, api.CustomSectionResponse{Data: customSectionToAPI(*data)})
}

func (h *CustomSectionHandler) GetCustomSection(c echo.Context, id openapi_types.UUID) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}
	data, err := h.svc.GetSection(c.Request().Context(), userID, uuid.UUID(id))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, api.CustomSectionResponse{Data: customSectionToAPI(*data)})
}

func (h *CustomSectionHandler) UpdateCustomSection(c echo.Context, id openapi_types.UUID) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}
	var req api.UpdateCustomSectionRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request body.")
	}
	input := service.UpdateCustomSectionInput{
		Title:     req.Title,
		IsVisible: req.IsVisible,
	}
	data, err := h.svc.UpdateSection(c.Request().Context(), userID, uuid.UUID(id), input)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, api.CustomSectionResponse{Data: customSectionToAPI(*data)})
}

func (h *CustomSectionHandler) DeleteCustomSection(c echo.Context, id openapi_types.UUID) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}
	if err := h.svc.DeleteSection(c.Request().Context(), userID, uuid.UUID(id)); err != nil {
		return err
	}
	return c.JSON(http.StatusOK, api.MessageResponse{
		Data: struct {
			Message string `json:"message"`
		}{
			Message: "Custom section deleted successfully.",
		},
	})
}

func (h *CustomSectionHandler) BulkDeleteCustomSections(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}
	var req api.BulkDeleteRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request body.")
	}
	if len(req.Ids) == 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "ids must not be empty")
	}
	ids := make([]uuid.UUID, len(req.Ids))
	for i, id := range req.Ids {
		ids[i] = uuid.UUID(id)
	}
	count, err := h.svc.BulkDeleteSections(c.Request().Context(), userID, ids)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, api.BulkDeleteResponse{
		Data: struct {
			DeletedCount int `json:"deleted_count"`
		}{
			DeletedCount: int(count),
		},
	})
}

// ---------------------------------------------------------------------------
// Entries
// ---------------------------------------------------------------------------

func (h *CustomSectionHandler) ListCustomSectionEntries(c echo.Context, sectionId openapi_types.UUID) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}
	entries, err := h.svc.ListEntries(c.Request().Context(), userID, uuid.UUID(sectionId))
	if err != nil {
		return err
	}
	items := make([]api.CustomSectionEntry, len(entries))
	for i, e := range entries {
		items[i] = customSectionEntryToAPI(e)
	}
	return c.JSON(http.StatusOK, api.CustomSectionEntryListResponse{Data: items})
}

func (h *CustomSectionHandler) CreateCustomSectionEntry(c echo.Context, sectionId openapi_types.UUID) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}
	var req api.CreateCustomSectionEntryRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request body.")
	}
	input := service.CreateCustomSectionEntryInput{
		Title:       req.Title,
		Subtitle:    req.Subtitle,
		Description: req.Description,
		StartDate:   req.StartDate,
		EndDate:     req.EndDate,
		URL:         req.Url,
	}
	data, err := h.svc.CreateEntry(c.Request().Context(), userID, uuid.UUID(sectionId), input)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, api.CustomSectionEntryResponse{Data: customSectionEntryToAPI(*data)})
}

func (h *CustomSectionHandler) GetCustomSectionEntry(c echo.Context, sectionId openapi_types.UUID, entryId openapi_types.UUID) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}
	data, err := h.svc.GetEntry(c.Request().Context(), userID, uuid.UUID(entryId))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, api.CustomSectionEntryResponse{Data: customSectionEntryToAPI(*data)})
}

func (h *CustomSectionHandler) UpdateCustomSectionEntry(c echo.Context, sectionId openapi_types.UUID, entryId openapi_types.UUID) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}
	var req api.UpdateCustomSectionEntryRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request body.")
	}
	input := service.UpdateCustomSectionEntryInput{}
	if req.Title != nil {
		if *req.Title == "" {
			var nilPtr *string
			input.Title = &nilPtr
		} else {
			input.Title = &req.Title
		}
	}
	if req.Subtitle != nil {
		if *req.Subtitle == "" {
			var nilPtr *string
			input.Subtitle = &nilPtr
		} else {
			input.Subtitle = &req.Subtitle
		}
	}
	if req.Description != nil {
		if *req.Description == "" {
			var nilPtr *string
			input.Description = &nilPtr
		} else {
			input.Description = &req.Description
		}
	}
	if req.StartDate != nil {
		if *req.StartDate == "" {
			var nilPtr *string
			input.StartDate = &nilPtr
		} else {
			input.StartDate = &req.StartDate
		}
	}
	if req.EndDate != nil {
		if *req.EndDate == "" {
			var nilPtr *string
			input.EndDate = &nilPtr
		} else {
			input.EndDate = &req.EndDate
		}
	}
	if req.Url != nil {
		if *req.Url == "" {
			var nilPtr *string
			input.URL = &nilPtr
		} else {
			input.URL = &req.Url
		}
	}
	input.IsVisible = req.IsVisible

	data, err := h.svc.UpdateEntry(c.Request().Context(), userID, uuid.UUID(entryId), input)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, api.CustomSectionEntryResponse{Data: customSectionEntryToAPI(*data)})
}

func (h *CustomSectionHandler) DeleteCustomSectionEntry(c echo.Context, sectionId openapi_types.UUID, entryId openapi_types.UUID) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}
	if err := h.svc.DeleteEntry(c.Request().Context(), userID, uuid.UUID(entryId)); err != nil {
		return err
	}
	return c.JSON(http.StatusOK, api.MessageResponse{
		Data: struct {
			Message string `json:"message"`
		}{
			Message: "Entry deleted successfully.",
		},
	})
}

func (h *CustomSectionHandler) BulkDeleteCustomSectionEntries(c echo.Context, sectionId openapi_types.UUID) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}
	var req api.BulkDeleteRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request body.")
	}
	if len(req.Ids) == 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "ids must not be empty")
	}
	ids := make([]uuid.UUID, len(req.Ids))
	for i, id := range req.Ids {
		ids[i] = uuid.UUID(id)
	}
	count, err := h.svc.BulkDeleteEntries(c.Request().Context(), userID, ids)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, api.BulkDeleteResponse{
		Data: struct {
			DeletedCount int `json:"deleted_count"`
		}{
			DeletedCount: int(count),
		},
	})
}

// ---------------------------------------------------------------------------
// Grammar Check
// ---------------------------------------------------------------------------

func (h *CustomSectionHandler) GrammarCheckCustomSectionEntry(c echo.Context, sectionId openapi_types.UUID, entryId openapi_types.UUID) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}
	var req api.GrammarCheckEntryRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request body.")
	}

	var inline *service.GrammarCheckInlineInput
	if req.Description != nil && *req.Description != "" {
		inline = &service.GrammarCheckInlineInput{Description: *req.Description}
	}

	result, err := h.grammarCheck.GrammarCheck(c.Request().Context(), userID, uuid.UUID(entryId), inline)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, api.GrammarCheckEntryResponse{
		Data: struct {
			Corrected string `json:"corrected"`
			Original  string `json:"original"`
		}{
			Original:  result.Original,
			Corrected: result.Corrected,
		},
	})
}

// PolishCustomSectionEntry handles POST /api/v1/custom-sections/{sectionId}/entries/{entryId}/polish.
// Rewrites the entry description into polished CV text, or drafts one from the
// title/subtitle when the description is empty. Inline fields in the body take
// precedence over the saved entry (create-mode).
func (h *CustomSectionHandler) PolishCustomSectionEntry(c echo.Context, sectionId openapi_types.UUID, entryId openapi_types.UUID) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}
	var req api.PolishCustomSectionEntryRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request body.")
	}

	var inline *service.PolishCustomSectionEntryInput
	if req.Title != nil || req.Subtitle != nil || req.Description != nil {
		inline = &service.PolishCustomSectionEntryInput{
			Title:       derefString(req.Title),
			Subtitle:    derefString(req.Subtitle),
			Description: derefString(req.Description),
		}
	}

	result, err := h.polish.Polish(c.Request().Context(), userID, uuid.UUID(sectionId), uuid.UUID(entryId), inline)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, api.PolishCustomSectionEntryResponse{
		Data: struct {
			Original string `json:"original"`
			Polished string `json:"polished"`
		}{
			Original: result.Original,
			Polished: result.Polished,
		},
	})
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func customSectionToAPI(s service.CustomSectionData) api.CustomSection {
	return api.CustomSection{
		Id:        openapi_types.UUID(s.ID),
		Title:     s.Title,
		SortOrder: s.SortOrder,
		IsVisible: s.IsVisible,
		CreatedAt: s.CreatedAt,
		UpdatedAt: s.UpdatedAt,
	}
}

func customSectionEntryToAPI(e service.CustomSectionEntryData) api.CustomSectionEntry {
	entry := api.CustomSectionEntry{
		Id:        openapi_types.UUID(e.ID),
		SectionId: openapi_types.UUID(e.SectionID),
		SortOrder: e.SortOrder,
		IsVisible: e.IsVisible,
		CreatedAt: e.CreatedAt,
		UpdatedAt: e.UpdatedAt,
	}
	if e.Title != "" {
		entry.Title = &e.Title
	}
	if e.Subtitle != "" {
		entry.Subtitle = &e.Subtitle
	}
	if e.Description != "" {
		entry.Description = &e.Description
	}
	if e.StartDate != "" {
		entry.StartDate = &e.StartDate
	}
	if e.EndDate != "" {
		entry.EndDate = &e.EndDate
	}
	if e.URL != "" {
		entry.Url = &e.URL
	}
	return entry
}
