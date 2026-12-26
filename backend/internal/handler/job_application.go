// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package handler

import (
	"net/http"
	"time"

	"github.com/flaircv/flaircv/backend/internal/api"
	"github.com/flaircv/flaircv/backend/internal/middleware"
	"github.com/flaircv/flaircv/backend/internal/service"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	openapi_types "github.com/oapi-codegen/runtime/types"
)

// JobApplicationHandler implements the job application methods of api.ServerInterface.
type JobApplicationHandler struct {
	jobApplicationService *service.JobApplicationService
}

// NewJobApplicationHandler creates a new job application handler.
func NewJobApplicationHandler(jobApplicationService *service.JobApplicationService) *JobApplicationHandler {
	return &JobApplicationHandler{jobApplicationService: jobApplicationService}
}

// ListJobApplications handles GET /api/v1/jobs.
func (h *JobApplicationHandler) ListJobApplications(c echo.Context, params api.ListJobApplicationsParams) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	var statusFilter string
	if params.Status != nil {
		statusFilter = string(*params.Status)
	}

	items, err := h.jobApplicationService.ListJobApplications(c.Request().Context(), userID, statusFilter)
	if err != nil {
		return err
	}

	result := make([]api.JobApplication, 0, len(items))
	for _, item := range items {
		result = append(result, jobApplicationToAPI(item))
	}

	return c.JSON(http.StatusOK, api.JobApplicationListResponse{Data: result})
}

// CreateJobApplication handles POST /api/v1/jobs.
func (h *JobApplicationHandler) CreateJobApplication(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	var req api.CreateJobApplicationRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request body.")
	}

	input := service.CreateJobApplicationInput{
		JobURL:         req.JobUrl,
		JobTitle:       req.JobTitle,
		CompanyName:    req.CompanyName,
		Location:       req.Location,
		JobDescription: req.JobDescription,
	}

	item, err := h.jobApplicationService.CreateJobApplication(c.Request().Context(), userID, input)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, api.JobApplicationResponse{Data: jobApplicationToAPI(*item)})
}

// GetJobApplication handles GET /api/v1/jobs/{id}.
func (h *JobApplicationHandler) GetJobApplication(c echo.Context, id openapi_types.UUID) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	item, err := h.jobApplicationService.GetJobApplication(c.Request().Context(), userID, uuid.UUID(id))
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, api.JobApplicationResponse{Data: jobApplicationToAPI(*item)})
}

// UpdateJobApplication handles PUT /api/v1/jobs/{id}.
func (h *JobApplicationHandler) UpdateJobApplication(c echo.Context, id openapi_types.UUID) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	var req api.UpdateJobApplicationRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request body.")
	}

	input := service.UpdateJobApplicationInput{
		JobTitle:         req.JobTitle,
		CompanyName:      req.CompanyName,
		Location:         req.Location,
		JobDescription:   req.JobDescription,
		ApplicationStage: (*string)(req.ApplicationStage),
	}

	item, err := h.jobApplicationService.UpdateJobApplication(c.Request().Context(), userID, uuid.UUID(id), input)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, api.JobApplicationResponse{Data: jobApplicationToAPI(*item)})
}

// DeleteJobApplication handles DELETE /api/v1/jobs/{id}.
func (h *JobApplicationHandler) DeleteJobApplication(c echo.Context, id openapi_types.UUID) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	if err := h.jobApplicationService.DeleteJobApplication(c.Request().Context(), userID, uuid.UUID(id)); err != nil {
		return err
	}

	return c.JSON(http.StatusOK, api.MessageResponse{
		Data: struct {
			Message string `json:"message"`
		}{
			Message: "Job application deleted successfully.",
		},
	})
}

// jobApplicationToAPI converts service JobApplicationData to the OpenAPI type.
func jobApplicationToAPI(job service.JobApplicationData) api.JobApplication {
	result := api.JobApplication{
		Id:          openapi_types.UUID(job.ID),
		FetchStatus: api.JobApplicationFetchStatus(job.FetchStatus),
		Status:      api.JobApplicationStatus(job.Status),
		CreatedAt:   job.CreatedAt.UTC().Truncate(time.Second),
		UpdatedAt:   job.UpdatedAt.UTC().Truncate(time.Second),
	}

	if job.JobURL != "" {
		result.JobUrl = &job.JobURL
	}
	if job.JobTitle != "" {
		result.JobTitle = &job.JobTitle
	}
	if job.CompanyName != "" {
		result.CompanyName = &job.CompanyName
	}
	if job.Location != "" {
		result.Location = &job.Location
	}
	if job.JobDescription != "" {
		result.JobDescription = &job.JobDescription
	}
	if job.FetchError != "" {
		result.FetchError = &job.FetchError
	}
	if job.GenerationStep != "" {
		step := api.JobApplicationGenerationStep(job.GenerationStep)
		result.GenerationStep = &step
	}
	if job.ApplicationStage != "" && job.ApplicationStage != "none" {
		stage := api.JobApplicationApplicationStage(job.ApplicationStage)
		result.ApplicationStage = &stage
	}
	hasCoverLetter := job.HasCoverLetter
	result.HasCoverLetter = &hasCoverLetter

	return result
}
