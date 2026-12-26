// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/flaircv/flaircv/backend/internal/domain"
	"github.com/flaircv/flaircv/backend/internal/repository"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// JobApplicationData holds job application data returned to the caller.
type JobApplicationData struct {
	ID               uuid.UUID
	JobURL           string
	JobTitle         string
	CompanyName      string
	Location         string
	JobDescription   string
	FetchStatus      string
	FetchError       string
	Status           string
	GenerationStep   string
	ApplicationStage string
	HasCoverLetter   bool
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

// ValidApplicationStages lists the allowed values for the user-managed
// application lifecycle stage.
var ValidApplicationStages = map[string]bool{
	"none":      true,
	"saved":     true,
	"applied":   true,
	"interview": true,
	"offer":     true,
	"rejected":  true,
}

// CreateJobApplicationInput holds the input for creating a job application.
type CreateJobApplicationInput struct {
	JobURL         *string
	JobTitle       *string
	CompanyName    *string
	Location       *string
	JobDescription *string
}

// UpdateJobApplicationInput holds the input for updating a job application.
type UpdateJobApplicationInput struct {
	JobTitle         *string
	CompanyName      *string
	Location         *string
	JobDescription   *string
	ApplicationStage *string
}

// JobApplicationService handles job application business logic.
type JobApplicationService struct {
	queries      *repository.Queries
	deletionHook ApplicationDeletionHook
}

// NewJobApplicationService creates a new job application service.
func NewJobApplicationService(queries *repository.Queries) *JobApplicationService {
	return &JobApplicationService{queries: queries, deletionHook: noopApplicationDeletionHook{}}
}

// SetDeletionHook installs the edition's application deletion hook. Called
// once at startup.
func (s *JobApplicationService) SetDeletionHook(h ApplicationDeletionHook) {
	if h != nil {
		s.deletionHook = h
	}
}

// ListJobApplications returns all job applications for the given user.
// If statusFilter is non-empty, only applications with that status are returned.
func (s *JobApplicationService) ListJobApplications(ctx context.Context, userID uuid.UUID, statusFilter string) ([]JobApplicationData, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}

	if statusFilter != "" {
		rows, err := s.queries.ListJobApplicationsByUserIDAndStatus(ctx, repository.ListJobApplicationsByUserIDAndStatusParams{
			UserID: pgUserID,
			Status: statusFilter,
		})
		if err != nil {
			return nil, fmt.Errorf("listing job applications by status: %w", err)
		}

		items := make([]JobApplicationData, 0, len(rows))
		for _, row := range rows {
			items = append(items, listByStatusRowToData(row))
		}

		return items, nil
	}

	rows, err := s.queries.ListJobApplicationsByUserID(ctx, pgUserID)
	if err != nil {
		return nil, fmt.Errorf("listing job applications: %w", err)
	}

	items := make([]JobApplicationData, 0, len(rows))
	for _, row := range rows {
		items = append(items, listRowToData(row))
	}

	return items, nil
}

// GetJobApplication returns a single job application by ID for the given user.
func (s *JobApplicationService) GetJobApplication(ctx context.Context, userID uuid.UUID, jobID uuid.UUID) (*JobApplicationData, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}
	pgID := pgtype.UUID{Bytes: jobID, Valid: true}

	row, err := s.queries.GetJobApplicationByID(ctx, repository.GetJobApplicationByIDParams{
		ID:     pgID,
		UserID: pgUserID,
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("%w: job application not found", domain.ErrNotFound)
		}
		return nil, fmt.Errorf("getting job application: %w", err)
	}

	data := getRowToData(row)
	return &data, nil
}

// CreateJobApplication creates a new job application. If a URL is provided,
// it attempts to fetch and extract the job description text. If a job description
// is provided directly (paste), it stores it as-is.
func (s *JobApplicationService) CreateJobApplication(ctx context.Context, userID uuid.UUID, input CreateJobApplicationInput) (*JobApplicationData, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}

	// Validate: at least a URL or job description must be provided.
	hasURL := input.JobURL != nil && *input.JobURL != ""
	hasDescription := input.JobDescription != nil && *input.JobDescription != ""

	if !hasURL && !hasDescription {
		return nil, fmt.Errorf("%w: provide either a job URL or a job description", domain.ErrValidation)
	}

	params := repository.CreateJobApplicationParams{
		UserID: pgUserID,
	}

	if input.JobTitle != nil && *input.JobTitle != "" {
		params.JobTitle = pgtype.Text{String: *input.JobTitle, Valid: true}
	}
	if input.CompanyName != nil && *input.CompanyName != "" {
		params.CompanyName = pgtype.Text{String: *input.CompanyName, Valid: true}
	}
	if input.Location != nil && *input.Location != "" {
		params.Location = pgtype.Text{String: *input.Location, Valid: true}
	}

	var fetchError string

	if hasURL {
		params.JobUrl = pgtype.Text{String: *input.JobURL, Valid: true}

		// Attempt synchronous URL fetch.
		result := FetchJobURL(ctx, *input.JobURL)
		if result.Success {
			params.JobDescription = pgtype.Text{String: result.Content, Valid: true}
			params.FetchStatus = "fetched"
		} else {
			params.FetchStatus = "failed"
			fetchError = result.Error
			slog.Warn("job URL fetch failed",
				slog.String("user_id", userID.String()),
				slog.String("url", *input.JobURL),
				slog.String("error", result.Error),
			)
		}
	} else {
		// Direct paste — no URL fetch needed.
		params.JobDescription = pgtype.Text{String: *input.JobDescription, Valid: true}
		params.FetchStatus = "none"
	}

	row, err := s.queries.CreateJobApplication(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("creating job application: %w", err)
	}

	// If fetch failed, persist the fetch_error (CreateJobApplication query does not include fetch_error).
	if fetchError != "" {
		_ = s.queries.UpdateJobApplicationFetchStatus(ctx, repository.UpdateJobApplicationFetchStatusParams{
			ID:          row.ID,
			UserID:      pgUserID,
			FetchStatus: "failed",
			FetchError:  pgtype.Text{String: fetchError, Valid: true},
		})
		// Re-read the row to include the fetch_error.
		updatedRow, readErr := s.queries.GetJobApplicationByID(ctx, repository.GetJobApplicationByIDParams{
			ID:     row.ID,
			UserID: pgUserID,
		})
		if readErr == nil {
			slog.Info("job application created",
				slog.String("user_id", userID.String()),
				slog.String("job_id", uuidFromPgtype(updatedRow.ID).String()),
				slog.String("fetch_status", updatedRow.FetchStatus),
			)
			data := getRowToData(updatedRow)
			return &data, nil
		}
	}

	slog.Info("job application created",
		slog.String("user_id", userID.String()),
		slog.String("job_id", uuidFromPgtype(row.ID).String()),
		slog.String("fetch_status", row.FetchStatus),
	)

	data := createRowToData(row)
	return &data, nil
}

// UpdateJobApplication updates an existing job application.
// This is primarily used for manually pasting a job description after a failed URL fetch.
func (s *JobApplicationService) UpdateJobApplication(ctx context.Context, userID uuid.UUID, jobID uuid.UUID, input UpdateJobApplicationInput) (*JobApplicationData, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}
	pgID := pgtype.UUID{Bytes: jobID, Valid: true}

	// Verify the job application exists and belongs to the user.
	_, err := s.queries.GetJobApplicationByID(ctx, repository.GetJobApplicationByIDParams{
		ID:     pgID,
		UserID: pgUserID,
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("%w: job application not found", domain.ErrNotFound)
		}
		return nil, fmt.Errorf("getting job application: %w", err)
	}

	params := repository.UpdateJobApplicationParams{
		ID:     pgID,
		UserID: pgUserID,
	}

	if input.JobTitle != nil {
		params.JobTitle = pgtype.Text{String: *input.JobTitle, Valid: *input.JobTitle != ""}
	}
	if input.CompanyName != nil {
		params.CompanyName = pgtype.Text{String: *input.CompanyName, Valid: *input.CompanyName != ""}
	}
	if input.Location != nil {
		params.Location = pgtype.Text{String: *input.Location, Valid: *input.Location != ""}
	}
	if input.JobDescription != nil {
		params.JobDescription = pgtype.Text{String: *input.JobDescription, Valid: *input.JobDescription != ""}
	}
	if input.ApplicationStage != nil {
		stage := strings.ToLower(strings.TrimSpace(*input.ApplicationStage))
		if stage == "" {
			stage = "none"
		}
		if !ValidApplicationStages[stage] {
			return nil, fmt.Errorf("%w: invalid application stage", domain.ErrValidation)
		}
		params.ApplicationStage = pgtype.Text{String: stage, Valid: true}
	}

	row, err := s.queries.UpdateJobApplication(ctx, params)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("%w: job application not found", domain.ErrNotFound)
		}
		return nil, fmt.Errorf("updating job application: %w", err)
	}

	slog.Info("job application updated",
		slog.String("user_id", userID.String()),
		slog.String("job_id", jobID.String()),
	)

	data := updateRowToData(row)
	return &data, nil
}

// DeleteJobApplication deletes a job application by ID.
func (s *JobApplicationService) DeleteJobApplication(ctx context.Context, userID uuid.UUID, jobID uuid.UUID) error {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}
	pgID := pgtype.UUID{Bytes: jobID, Valid: true}

	rowsAffected, err := s.queries.DeleteJobApplication(ctx, repository.DeleteJobApplicationParams{
		ID:     pgID,
		UserID: pgUserID,
	})
	if err != nil {
		return fmt.Errorf("deleting job application: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("%w: job application not found", domain.ErrNotFound)
	}

	s.deletionHook.OnApplicationDeleted(ctx, userID, jobID)

	slog.Info("job application deleted",
		slog.String("user_id", userID.String()),
		slog.String("job_id", jobID.String()),
	)

	return nil
}

// jobApplicationFields holds the common fields shared by all sqlc-generated
// job application Row types. Using a helper that reads individual fields
// avoids depending on structural type identity between model and Row types.
type jobApplicationFields struct {
	ID                 pgtype.UUID
	JobUrl             pgtype.Text
	JobTitle           pgtype.Text
	CompanyName        pgtype.Text
	Location           pgtype.Text
	JobDescription     pgtype.Text
	FetchStatus        string
	FetchError         pgtype.Text
	Status             string
	ApplicationStage   string
	GenerationStep     string
	CoverLetterContent pgtype.Text
	CreatedAt          pgtype.Timestamptz
	UpdatedAt          pgtype.Timestamptz
}

func fieldsToData(f jobApplicationFields) JobApplicationData {
	return JobApplicationData{
		ID:               uuidFromPgtype(f.ID),
		JobURL:           f.JobUrl.String,
		JobTitle:         f.JobTitle.String,
		CompanyName:      f.CompanyName.String,
		Location:         f.Location.String,
		JobDescription:   f.JobDescription.String,
		FetchStatus:      f.FetchStatus,
		FetchError:       f.FetchError.String,
		Status:           f.Status,
		GenerationStep:   f.GenerationStep,
		ApplicationStage: f.ApplicationStage,
		HasCoverLetter:   f.CoverLetterContent.Valid && f.CoverLetterContent.String != "",
		CreatedAt:        f.CreatedAt.Time,
		UpdatedAt:        f.UpdatedAt.Time,
	}
}

func listRowToData(row repository.JobApplication) JobApplicationData {
	return fieldsToData(jobApplicationFields{
		ID: row.ID, JobUrl: row.JobUrl, JobTitle: row.JobTitle,
		CompanyName: row.CompanyName, Location: row.Location,
		JobDescription: row.JobDescription, FetchStatus: row.FetchStatus,
		FetchError: row.FetchError, Status: row.Status,
		ApplicationStage:   row.ApplicationStage,
		GenerationStep:     row.GenerationStep,
		CoverLetterContent: row.CoverLetterContent,
		CreatedAt:          row.CreatedAt, UpdatedAt: row.UpdatedAt,
	})
}

func listByStatusRowToData(row repository.JobApplication) JobApplicationData {
	return fieldsToData(jobApplicationFields{
		ID: row.ID, JobUrl: row.JobUrl, JobTitle: row.JobTitle,
		CompanyName: row.CompanyName, Location: row.Location,
		JobDescription: row.JobDescription, FetchStatus: row.FetchStatus,
		FetchError: row.FetchError, Status: row.Status,
		ApplicationStage:   row.ApplicationStage,
		GenerationStep:     row.GenerationStep,
		CoverLetterContent: row.CoverLetterContent,
		CreatedAt:          row.CreatedAt, UpdatedAt: row.UpdatedAt,
	})
}

func getRowToData(row repository.JobApplication) JobApplicationData {
	return fieldsToData(jobApplicationFields{
		ID: row.ID, JobUrl: row.JobUrl, JobTitle: row.JobTitle,
		CompanyName: row.CompanyName, Location: row.Location,
		JobDescription: row.JobDescription, FetchStatus: row.FetchStatus,
		FetchError: row.FetchError, Status: row.Status,
		ApplicationStage:   row.ApplicationStage,
		GenerationStep:     row.GenerationStep,
		CoverLetterContent: row.CoverLetterContent,
		CreatedAt:          row.CreatedAt, UpdatedAt: row.UpdatedAt,
	})
}

func createRowToData(row repository.JobApplication) JobApplicationData {
	return fieldsToData(jobApplicationFields{
		ID: row.ID, JobUrl: row.JobUrl, JobTitle: row.JobTitle,
		CompanyName: row.CompanyName, Location: row.Location,
		JobDescription: row.JobDescription, FetchStatus: row.FetchStatus,
		FetchError: row.FetchError, Status: row.Status,
		ApplicationStage:   row.ApplicationStage,
		GenerationStep:     row.GenerationStep,
		CoverLetterContent: row.CoverLetterContent,
		CreatedAt:          row.CreatedAt, UpdatedAt: row.UpdatedAt,
	})
}

func updateRowToData(row repository.JobApplication) JobApplicationData {
	return fieldsToData(jobApplicationFields{
		ID: row.ID, JobUrl: row.JobUrl, JobTitle: row.JobTitle,
		CompanyName: row.CompanyName, Location: row.Location,
		JobDescription: row.JobDescription, FetchStatus: row.FetchStatus,
		FetchError: row.FetchError, Status: row.Status,
		ApplicationStage:   row.ApplicationStage,
		GenerationStep:     row.GenerationStep,
		CoverLetterContent: row.CoverLetterContent,
		CreatedAt:          row.CreatedAt, UpdatedAt: row.UpdatedAt,
	})
}
