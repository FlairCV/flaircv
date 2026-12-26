// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package handler

import (
	"fmt"
	"net/http"

	"github.com/flaircv/flaircv/backend/internal/api"
	"github.com/flaircv/flaircv/backend/internal/middleware"
	"github.com/flaircv/flaircv/backend/internal/service"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	openapi_types "github.com/oapi-codegen/runtime/types"
)

// CVTemplateHandler implements the CV template methods of api.ServerInterface.
type CVTemplateHandler struct {
	cvTemplateService *service.CVTemplateService
	pdfRenderer       *service.PDFRenderer
}

// NewCVTemplateHandler creates a new CV template handler.
func NewCVTemplateHandler(
	cvTemplateService *service.CVTemplateService,
	pdfRenderer *service.PDFRenderer,
) *CVTemplateHandler {
	return &CVTemplateHandler{
		cvTemplateService: cvTemplateService,
		pdfRenderer:       pdfRenderer,
	}
}

// ListCVTemplates handles GET /api/v1/templates.
func (h *CVTemplateHandler) ListCVTemplates(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	templates, err := h.cvTemplateService.ListTemplates(c.Request().Context(), userID)
	if err != nil {
		return err
	}

	apiTemplates := make([]api.CVTemplate, 0, len(templates))
	for _, t := range templates {
		ownerType := api.CVTemplateOwnerType(t.OwnerType)
		item := api.CVTemplate{
			Id:        t.ID,
			Name:      t.Name,
			IsActive:  t.IsActive,
			SortOrder: t.SortOrder,
			OwnerType: ownerType,
		}
		if t.Description != nil {
			item.Description = t.Description
		}
		apiTemplates = append(apiTemplates, item)
	}

	return c.JSON(http.StatusOK, api.CVTemplateListResponse{
		Data: apiTemplates,
	})
}

// ImportCVTemplate handles POST /api/v1/templates/import.
func (h *CVTemplateHandler) ImportCVTemplate(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	var req api.ImportCVTemplateRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	result, err := h.cvTemplateService.ImportTemplate(c.Request().Context(), userID, service.ImportCVTemplateInput{
		Name:         req.Name,
		Description:  derefString(req.Description),
		HtmlTemplate: req.HtmlTemplate,
	})
	if err != nil {
		return err
	}

	ownerType := api.CVTemplateOwnerType(result.OwnerType)
	item := api.CVTemplate{
		Id:        result.ID,
		Name:      result.Name,
		IsActive:  result.IsActive,
		SortOrder: result.SortOrder,
		OwnerType: ownerType,
	}
	if result.Description != nil {
		item.Description = result.Description
	}

	return c.JSON(http.StatusCreated, api.CVTemplateResponse{
		Data: item,
	})
}

// ExportCVTemplate handles GET /api/v1/templates/{id}/export.
func (h *CVTemplateHandler) ExportCVTemplate(c echo.Context, id string) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	result, err := h.cvTemplateService.ExportTemplate(c.Request().Context(), userID, id)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, api.ExportCVTemplateResponse{
		Data: api.ExportCVTemplateData{
			Name:         result.Name,
			Description:  ptrStringIfNonEmpty(result.Description),
			HtmlTemplate: result.HtmlTemplate,
		},
	})
}

// DeleteCVTemplate handles DELETE /api/v1/templates/{id}.
func (h *CVTemplateHandler) DeleteCVTemplate(c echo.Context, id string) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	if err := h.cvTemplateService.DeleteTemplate(c.Request().Context(), userID, id); err != nil {
		return err
	}

	return c.NoContent(http.StatusNoContent)
}

// derefString returns the string value of a *string, or "" if nil.
func derefString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// ptrStringIfNonEmpty returns a *string if the value is non-empty, otherwise nil.
func ptrStringIfNonEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// GetCVTemplateThumbnail handles GET /api/v1/templates/{id}/thumbnail.
// Returns the thumbnail as a raw PNG image for native browser lazy loading.
func (h *CVTemplateHandler) GetCVTemplateThumbnail(c echo.Context, id string) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	pngData, err := h.cvTemplateService.GetThumbnailPNG(c.Request().Context(), userID, id)
	if err != nil {
		return err
	}

	c.Response().Header().Set("Cache-Control", "public, max-age=3600, immutable")
	return c.Blob(http.StatusOK, "image/png", pngData)
}

// PreviewCVTemplate handles GET /api/v1/templates/{id}/preview.
// Returns the template rendered with sample CV data as HTML.
func (h *CVTemplateHandler) PreviewCVTemplate(c echo.Context, id string) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	result, err := h.cvTemplateService.PreviewTemplate(c.Request().Context(), userID, id)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, api.CVTemplatePreviewResponse{
		Data: api.CVTemplatePreviewData{
			Name:        result.Name,
			Description: ptrStringIfNonEmpty(result.Description),
			Html:        result.HTML,
		},
	})
}

// PreviewProfileCV handles GET /api/v1/profile/cv/preview.
// Renders the user's full profile with the chosen template, on demand.
func (h *CVTemplateHandler) PreviewProfileCV(c echo.Context, params api.PreviewProfileCVParams) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	templateID := ""
	if params.TemplateId != nil {
		templateID = *params.TemplateId
	}

	result, err := h.cvTemplateService.PreviewProfileCV(c.Request().Context(), userID, templateID)
	if err != nil {
		return err
	}

	meta := api.ProfileCVPreviewMeta{
		Experiences:     make([]api.ProfileCVPreviewExperience, 0, len(result.Meta.Experiences)),
		Accomplishments: previewItemsToAPI(result.Meta.Accomplishments),
		Education:       previewItemsToAPI(result.Meta.Education),
		Certifications:  previewItemsToAPI(result.Meta.Certifications),
		CustomSections:  make([]api.ProfileCVPreviewCustomSection, 0, len(result.Meta.CustomSections)),
	}
	for _, exp := range result.Meta.Experiences {
		meta.Experiences = append(meta.Experiences, api.ProfileCVPreviewExperience{
			Id:      openapi_types.UUID(exp.ID),
			Hidden:  exp.Hidden,
			Details: previewItemsToAPI(exp.Details),
		})
	}
	for _, cs := range result.Meta.CustomSections {
		meta.CustomSections = append(meta.CustomSections, api.ProfileCVPreviewCustomSection{
			Id:      openapi_types.UUID(cs.ID),
			Hidden:  cs.Hidden,
			Entries: previewItemsToAPI(cs.Entries),
		})
	}

	return c.JSON(http.StatusOK, api.ProfileCVPreviewResponse{
		Data: api.ProfileCVPreviewData{
			Html:         result.HTML,
			TemplateId:   result.TemplateID,
			TemplateName: result.TemplateName,
			Meta:         meta,
		},
	})
}

// previewItemsToAPI converts preview meta items; never returns nil, so the
// JSON field is always an array.
func previewItemsToAPI(items []service.ProfilePreviewItem) []api.ProfileCVPreviewItem {
	out := make([]api.ProfileCVPreviewItem, 0, len(items))
	for _, item := range items {
		out = append(out, api.ProfileCVPreviewItem{Id: openapi_types.UUID(item.ID), Hidden: item.Hidden})
	}
	return out
}

// RenderCV handles POST /api/v1/jobs/{id}/cv/render.
func (h *CVTemplateHandler) RenderCV(c echo.Context, id openapi_types.UUID) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	var req api.RenderCVJSONRequestBody
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	result, err := h.cvTemplateService.RenderCV(c.Request().Context(), userID, uuid.UUID(id), req.TemplateId)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, api.RenderCVResponse{
		Data: struct {
			CvHtml     string `json:"cv_html"`
			TemplateId string `json:"template_id"`
		}{
			CvHtml:     result.HTML,
			TemplateId: result.TemplateID,
		},
	})
}

// DownloadCV handles GET /api/v1/jobs/{id}/cv/download.
func (h *CVTemplateHandler) DownloadCV(c echo.Context, id openapi_types.UUID) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	ctx := c.Request().Context()
	jobID := uuid.UUID(id)
	prefix := jobID.String()[:8]

	// PDF export: use rendered HTML + headless Chrome.
	result, err := h.cvTemplateService.GetRenderedHTML(ctx, userID, jobID)
	if err != nil {
		return err
	}

	if result.HTML == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "CV has not been rendered yet. Call POST /jobs/{id}/cv/render first.")
	}

	pdfBytes, err := h.pdfRenderer.RenderPDF(ctx, result.HTML)
	if err != nil {
		return err
	}

	c.Response().Header().Set("Content-Type", "application/pdf")
	c.Response().Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="cv-%s.pdf"`, prefix))
	c.Response().Header().Set("Content-Length", fmt.Sprintf("%d", len(pdfBytes)))

	return c.Blob(http.StatusOK, "application/pdf", pdfBytes)
}
