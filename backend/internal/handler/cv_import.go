// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package handler

import (
	"encoding/json"
	"net/http"

	"github.com/flaircv/flaircv/backend/internal/api"
	"github.com/flaircv/flaircv/backend/internal/middleware"
	"github.com/flaircv/flaircv/backend/internal/service"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	openapi_types "github.com/oapi-codegen/runtime/types"
)

// CVImportHandler implements the CV import methods of api.ServerInterface.
type CVImportHandler struct {
	cvImportService *service.CVImportService
}

// NewCVImportHandler creates a new CV import handler.
func NewCVImportHandler(cvImportService *service.CVImportService) *CVImportHandler {
	return &CVImportHandler{cvImportService: cvImportService}
}

// ImportCV handles POST /api/v1/profile/import-cv.
// Accepts a multipart file upload (PDF, DOC, or DOCX), extracts text, and parses with AI.
func (h *CVImportHandler) ImportCV(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	// Parse the multipart form file.
	fileHeader, err := c.FormFile("file")
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Missing file in upload. Provide a PDF, DOC, or DOCX file in the 'file' field.")
	}

	// Open the uploaded file.
	src, err := fileHeader.Open()
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Failed to read uploaded file.")
	}
	defer src.Close()

	// Detect content type from the header (browsers set this).
	contentType := fileHeader.Header.Get("Content-Type")

	// Fallback: if content type is generic, infer from file extension.
	if contentType == "" || contentType == "application/octet-stream" {
		name := fileHeader.Filename
		switch {
		case len(name) > 4 && name[len(name)-4:] == ".pdf":
			contentType = "application/pdf"
		case len(name) > 5 && name[len(name)-5:] == ".docx":
			contentType = "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
		case len(name) > 4 && name[len(name)-4:] == ".doc":
			contentType = "application/msword"
		}
	}

	result, err := h.cvImportService.ImportCV(
		c.Request().Context(),
		userID,
		fileHeader.Filename,
		int(fileHeader.Size),
		contentType,
		src,
	)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, api.CVImportResponse{Data: cvImportToAPI(*result)})
}

// GetCVImport handles GET /api/v1/profile/import-cv/{id}.
func (h *CVImportHandler) GetCVImport(c echo.Context, id openapi_types.UUID) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	result, err := h.cvImportService.GetCVImport(c.Request().Context(), userID, uuid.UUID(id))
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, api.CVImportResponse{Data: cvImportToAPI(*result)})
}

// ConfirmCVImport handles POST /api/v1/profile/import-cv/{id}/confirm.
func (h *CVImportHandler) ConfirmCVImport(c echo.Context, id openapi_types.UUID) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	// Parse optional request body with edited parsed data.
	var overrideParsedData *service.CVImportParsedData
	var req api.ConfirmCVImportRequest
	if err := c.Bind(&req); err == nil && req.ParsedData != nil {
		overrideParsedData = apiParsedDataToService(req.ParsedData)
	}

	counts, err := h.cvImportService.ConfirmCVImport(c.Request().Context(), userID, uuid.UUID(id), overrideParsedData)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, api.ConfirmCVImportResponse{
		Data: struct {
			Counts struct {
				Accomplishments      *int `json:"accomplishments,omitempty"`
				Certifications       *int `json:"certifications,omitempty"`
				CustomSectionEntries *int `json:"custom_section_entries,omitempty"`
				CustomSections       *int `json:"custom_sections,omitempty"`
				DetailLines          *int `json:"detail_lines,omitempty"`
				Education            *int `json:"education,omitempty"`
				Experiences          *int `json:"experiences,omitempty"`
				Skills               *int `json:"skills,omitempty"`
			} `json:"counts"`
			Message string `json:"message"`
		}{
			Message: "CV import confirmed. Records created successfully.",
			Counts: struct {
				Accomplishments      *int `json:"accomplishments,omitempty"`
				Certifications       *int `json:"certifications,omitempty"`
				CustomSectionEntries *int `json:"custom_section_entries,omitempty"`
				CustomSections       *int `json:"custom_sections,omitempty"`
				DetailLines          *int `json:"detail_lines,omitempty"`
				Education            *int `json:"education,omitempty"`
				Experiences          *int `json:"experiences,omitempty"`
				Skills               *int `json:"skills,omitempty"`
			}{
				Experiences:          &counts.Experiences,
				DetailLines:          &counts.DetailLines,
				Skills:               &counts.Skills,
				Education:            &counts.Education,
				Certifications:       &counts.Certifications,
				Accomplishments:      &counts.Accomplishments,
				CustomSections:       &counts.CustomSections,
				CustomSectionEntries: &counts.CustomSectionEntries,
			},
		},
	})
}

// CancelCVImport handles DELETE /api/v1/profile/import-cv/{id}.
// Deletes the CV import record, removing all extracted text and parsed data.
func (h *CVImportHandler) CancelCVImport(c echo.Context, id openapi_types.UUID) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	if err := h.cvImportService.CancelCVImport(c.Request().Context(), userID, uuid.UUID(id)); err != nil {
		return err
	}

	return c.NoContent(http.StatusNoContent)
}

// cvImportToAPI converts service CVImportData to the OpenAPI type.
func cvImportToAPI(d service.CVImportData) api.CVImport {
	result := api.CVImport{
		Id:          openapi_types.UUID(d.ID),
		Filename:    d.Filename,
		FileSize:    d.FileSize,
		ContentType: d.ContentType,
		Status:      api.CVImportStatus(d.Status),
		CreatedAt:   d.CreatedAt,
	}

	if d.ErrorMessage != "" {
		result.ErrorMessage = &d.ErrorMessage
	}
	if d.AIModelUsed != "" {
		result.AiModelUsed = &d.AIModelUsed
	}
	if d.InputTokens > 0 {
		result.InputTokens = &d.InputTokens
	}
	if d.OutputTokens > 0 {
		result.OutputTokens = &d.OutputTokens
	}
	if d.DetectedLanguageCode != "" {
		result.DetectedLanguageCode = &d.DetectedLanguageCode
	}
	if d.DetectedLanguageLabel != "" {
		result.DetectedLanguageLabel = &d.DetectedLanguageLabel
	}

	// Parse the raw JSON into the API struct.
	if len(d.ParsedData) > 0 {
		var parsed api.CVImportParsedData
		if err := json.Unmarshal(d.ParsedData, &parsed); err == nil {
			result.ParsedData = &parsed
		}
	}

	return result
}

// apiParsedDataToService converts the API parsed data type to the service type.
func apiParsedDataToService(data *api.CVImportParsedData) *service.CVImportParsedData {
	if data == nil {
		return nil
	}

	result := &service.CVImportParsedData{}

	if data.Name != nil {
		result.Name = *data.Name
	}
	if data.Email != nil {
		result.Email = *data.Email
	}
	if data.Phone != nil {
		result.Phone = *data.Phone
	}
	if data.ProfessionalSummary != nil {
		result.ProfessionalSummary = *data.ProfessionalSummary
	}
	if data.LinkedinUrl != nil {
		result.LinkedinURL = *data.LinkedinUrl
	}
	if data.GithubUrl != nil {
		result.GithubURL = *data.GithubUrl
	}
	if data.PortfolioUrl != nil {
		result.PortfolioURL = *data.PortfolioUrl
	}
	if data.DetectedLanguage != nil {
		result.DetectedLanguage = *data.DetectedLanguage
	}

	if data.WorkExperiences != nil {
		for _, exp := range *data.WorkExperiences {
			we := service.CVImportWorkExperience{}
			if exp.Company != nil {
				we.Company = *exp.Company
			}
			if exp.Title != nil {
				we.Title = *exp.Title
			}
			we.StartDate = exp.StartDate
			we.EndDate = exp.EndDate
			we.Location = exp.Location
			we.Description = exp.Description
			if exp.Accomplishments != nil {
				we.Accomplishments = *exp.Accomplishments
			}
			result.WorkExperiences = append(result.WorkExperiences, we)
		}
	}

	if data.Education != nil {
		for _, edu := range *data.Education {
			e := service.CVImportEducation{}
			if edu.Institution != nil {
				e.Institution = *edu.Institution
			}
			e.Degree = edu.Degree
			e.Field = edu.Field
			e.StartDate = edu.StartDate
			e.EndDate = edu.EndDate
			if edu.IsCertification != nil {
				e.IsCertification = *edu.IsCertification
			}
			result.Education = append(result.Education, e)
		}
	}

	if data.Certifications != nil {
		for _, cert := range *data.Certifications {
			c := service.CVImportCertification{}
			if cert.Name != nil {
				c.Name = *cert.Name
			}
			c.IssuingBody = cert.IssuingBody
			c.Date = cert.Date
			result.Certifications = append(result.Certifications, c)
		}
	}

	if data.Skills != nil {
		for _, skill := range *data.Skills {
			s := service.CVImportSkill{}
			if skill.Name != nil {
				s.Name = *skill.Name
			}
			s.Category = skill.Category
			result.Skills = append(result.Skills, s)
		}
	}

	if data.Accomplishments != nil {
		for _, acc := range *data.Accomplishments {
			a := service.CVImportAccomplishment{}
			if acc.Description != nil {
				a.Description = *acc.Description
			}
			a.Impact = acc.Impact
			a.Category = acc.Category
			if acc.Tags != nil {
				a.Tags = *acc.Tags
			}
			result.Accomplishments = append(result.Accomplishments, a)
		}
	}

	if data.CustomSections != nil {
		for _, sec := range *data.CustomSections {
			cs := service.CVImportCustomSection{
				Title: sec.Title,
			}
			if sec.Entries != nil {
				for _, entry := range *sec.Entries {
					e := service.CVImportCustomSectionEntry{
						Title:       entry.Title,
						Subtitle:    entry.Subtitle,
						Description: entry.Description,
						StartDate:   entry.StartDate,
						EndDate:     entry.EndDate,
						URL:         entry.Url,
					}
					cs.Entries = append(cs.Entries, e)
				}
			}
			result.CustomSections = append(result.CustomSections, cs)
		}
	}

	return result
}
