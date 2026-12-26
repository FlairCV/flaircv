// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/flaircv/flaircv/backend/internal/domain"
	"github.com/flaircv/flaircv/backend/internal/repository"
)

// ExperienceData holds the work experience data returned to the caller.
type ExperienceData struct {
	ID          uuid.UUID
	JobTitle    string
	CompanyName string
	Location    string
	StartDate   string
	EndDate     string
	Description string
	SortOrder   int
	// IsVisible is false when the user has hidden this job from generated CVs.
	IsVisible bool
	CreatedAt time.Time
	UpdatedAt time.Time
}

// CreateExperienceInput holds the input for creating a work experience.
type CreateExperienceInput struct {
	JobTitle    string
	CompanyName string
	Location    *string
	StartDate   string
	EndDate     *string
	Description *string
}

// UpdateExperienceInput holds the input for updating a work experience.
// Nil fields mean "keep current value".
type UpdateExperienceInput struct {
	JobTitle    *string
	CompanyName *string
	Location    *string
	StartDate   *string
	EndDate     **string // double pointer: nil=no change, *nil=clear, *val=set
	Description *string
	IsVisible   *bool // nil=no change; false hides the job from generated CVs
}

// ExperienceService handles work experience business logic.
type ExperienceService struct {
	pool    *pgxpool.Pool
	queries *repository.Queries
}

// NewExperienceService creates a new experience service.
func NewExperienceService(pool *pgxpool.Pool, queries *repository.Queries) *ExperienceService {
	return &ExperienceService{
		pool:    pool,
		queries: queries,
	}
}

// ListExperiences returns all work experiences for the given user.
func (s *ExperienceService) ListExperiences(ctx context.Context, userID uuid.UUID) ([]ExperienceData, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}

	rows, err := s.queries.ListWorkExperiencesByUserID(ctx, pgUserID)
	if err != nil {
		return nil, fmt.Errorf("listing work experiences: %w", err)
	}

	experiences := make([]ExperienceData, 0, len(rows))
	for _, row := range rows {
		experiences = append(experiences, toExperienceData(row.ID, row.UserID, row.JobTitle, row.CompanyName, row.Location, row.StartDate, row.EndDate, row.Description, row.SortOrder, row.CreatedAt, row.UpdatedAt, row.IsVisible))
	}

	return experiences, nil
}

// GetExperience returns a single work experience by ID for the given user.
func (s *ExperienceService) GetExperience(ctx context.Context, userID uuid.UUID, experienceID uuid.UUID) (*ExperienceData, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}
	pgExpID := pgtype.UUID{Bytes: experienceID, Valid: true}

	row, err := s.queries.GetWorkExperienceByID(ctx, repository.GetWorkExperienceByIDParams{
		ID:     pgExpID,
		UserID: pgUserID,
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("%w: work experience not found", domain.ErrNotFound)
		}
		return nil, fmt.Errorf("getting work experience: %w", err)
	}

	data := toExperienceData(row.ID, row.UserID, row.JobTitle, row.CompanyName, row.Location, row.StartDate, row.EndDate, row.Description, row.SortOrder, row.CreatedAt, row.UpdatedAt, row.IsVisible)
	return &data, nil
}

// CreateExperience creates a new work experience for the given user.
func (s *ExperienceService) CreateExperience(ctx context.Context, userID uuid.UUID, input CreateExperienceInput) (*ExperienceData, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}

	// Get the next sort order for this user.
	maxSortOrder, err := s.queries.GetMaxSortOrderForUser(ctx, pgUserID)
	if err != nil {
		return nil, fmt.Errorf("getting max sort order: %w", err)
	}
	nextSortOrder := maxSortOrder + 1

	params := repository.CreateWorkExperienceParams{
		UserID:      pgUserID,
		JobTitle:    input.JobTitle,
		CompanyName: input.CompanyName,
		StartDate:   input.StartDate,
		SortOrder:   nextSortOrder,
	}

	if input.Location != nil {
		params.Location = pgtype.Text{String: *input.Location, Valid: *input.Location != ""}
	}
	if input.EndDate != nil {
		params.EndDate = pgtype.Text{String: *input.EndDate, Valid: *input.EndDate != ""}
	}
	if input.Description != nil {
		params.Description = pgtype.Text{String: *input.Description, Valid: *input.Description != ""}
	}

	row, err := s.queries.CreateWorkExperience(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("creating work experience: %w", err)
	}

	slog.Info("work experience created",
		slog.String("user_id", userID.String()),
		slog.String("experience_id", uuidFromPgtype(row.ID).String()),
	)

	data := toExperienceData(row.ID, row.UserID, row.JobTitle, row.CompanyName, row.Location, row.StartDate, row.EndDate, row.Description, row.SortOrder, row.CreatedAt, row.UpdatedAt, row.IsVisible)
	return &data, nil
}

// UpdateExperience updates an existing work experience.
func (s *ExperienceService) UpdateExperience(ctx context.Context, userID uuid.UUID, experienceID uuid.UUID, input UpdateExperienceInput) (*ExperienceData, error) {
	// Required fields can be changed but not emptied. The end date is
	// optional: clearing it marks the job as current.
	for _, f := range []struct {
		name  string
		value *string
	}{
		{"job title", input.JobTitle},
		{"company name", input.CompanyName},
		{"start date", input.StartDate},
	} {
		if err := requireNotEmptied(f.name, f.value); err != nil {
			return nil, err
		}
	}

	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}
	pgExpID := pgtype.UUID{Bytes: experienceID, Valid: true}

	// Fetch current record.
	current, err := s.queries.GetWorkExperienceByID(ctx, repository.GetWorkExperienceByIDParams{
		ID:     pgExpID,
		UserID: pgUserID,
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("%w: work experience not found", domain.ErrNotFound)
		}
		return nil, fmt.Errorf("getting current work experience: %w", err)
	}

	// Merge updates with current values.
	jobTitle := current.JobTitle
	if input.JobTitle != nil {
		jobTitle = *input.JobTitle
	}

	companyName := current.CompanyName
	if input.CompanyName != nil {
		companyName = *input.CompanyName
	}

	location := current.Location
	if input.Location != nil {
		location = pgtype.Text{String: *input.Location, Valid: *input.Location != ""}
	}

	startDate := current.StartDate
	if input.StartDate != nil {
		startDate = *input.StartDate
	}

	endDate := current.EndDate
	if input.EndDate != nil {
		if *input.EndDate == nil {
			// Explicitly clearing end date (marking as current position).
			endDate = pgtype.Text{Valid: false}
		} else {
			endDate = pgtype.Text{String: **input.EndDate, Valid: **input.EndDate != ""}
		}
	}

	description := current.Description
	if input.Description != nil {
		description = pgtype.Text{String: *input.Description, Valid: *input.Description != ""}
	}

	row, err := s.queries.UpdateWorkExperience(ctx, repository.UpdateWorkExperienceParams{
		ID:          pgExpID,
		UserID:      pgUserID,
		JobTitle:    jobTitle,
		CompanyName: companyName,
		Location:    location,
		StartDate:   startDate,
		EndDate:     endDate,
		Description: description,
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("%w: work experience not found", domain.ErrNotFound)
		}
		return nil, fmt.Errorf("updating work experience: %w", err)
	}

	if input.IsVisible != nil && *input.IsVisible != row.IsVisible {
		row, err = s.queries.SetWorkExperienceVisibility(ctx, repository.SetWorkExperienceVisibilityParams{
			ID:        pgExpID,
			UserID:    pgUserID,
			IsVisible: *input.IsVisible,
		})
		if err != nil {
			if err == pgx.ErrNoRows {
				return nil, fmt.Errorf("%w: work experience not found", domain.ErrNotFound)
			}
			return nil, fmt.Errorf("updating work experience visibility: %w", err)
		}
	}

	slog.Info("work experience updated",
		slog.String("user_id", userID.String()),
		slog.String("experience_id", experienceID.String()),
	)

	data := toExperienceData(row.ID, row.UserID, row.JobTitle, row.CompanyName, row.Location, row.StartDate, row.EndDate, row.Description, row.SortOrder, row.CreatedAt, row.UpdatedAt, row.IsVisible)
	return &data, nil
}

// DeleteExperience deletes a work experience by ID for the given user.
func (s *ExperienceService) DeleteExperience(ctx context.Context, userID uuid.UUID, experienceID uuid.UUID) error {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}
	pgExpID := pgtype.UUID{Bytes: experienceID, Valid: true}

	rowsAffected, err := s.queries.DeleteWorkExperience(ctx, repository.DeleteWorkExperienceParams{
		ID:     pgExpID,
		UserID: pgUserID,
	})
	if err != nil {
		return fmt.Errorf("deleting work experience: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("%w: work experience not found", domain.ErrNotFound)
	}

	slog.Info("work experience deleted",
		slog.String("user_id", userID.String()),
		slog.String("experience_id", experienceID.String()),
	)

	return nil
}

// BulkDeleteExperiences deletes multiple work experiences by IDs for a given user.
func (s *ExperienceService) BulkDeleteExperiences(ctx context.Context, userID uuid.UUID, ids []uuid.UUID) (int64, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}
	pgIDs := make([]pgtype.UUID, len(ids))
	for i, id := range ids {
		pgIDs[i] = pgtype.UUID{Bytes: id, Valid: true}
	}

	rowsAffected, err := s.queries.BulkDeleteWorkExperiences(ctx, repository.BulkDeleteWorkExperiencesParams{
		Ids:    pgIDs,
		UserID: pgUserID,
	})
	if err != nil {
		return 0, fmt.Errorf("bulk deleting work experiences: %w", err)
	}

	slog.Info("work experiences bulk deleted",
		slog.String("user_id", userID.String()),
		slog.Int64("deleted_count", rowsAffected),
	)

	return rowsAffected, nil
}

// ReorderExperiences updates the sort order of all experiences for the given user.
// The experienceIDs slice determines the new order (index = sort_order).
func (s *ExperienceService) ReorderExperiences(ctx context.Context, userID uuid.UUID, experienceIDs []uuid.UUID) ([]ExperienceData, error) {
	if len(experienceIDs) == 0 {
		return nil, fmt.Errorf("%w: experience_ids must not be empty", domain.ErrValidation)
	}

	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}

	// Begin transaction for atomic reorder.
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("beginning transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	qtx := s.queries.WithTx(tx)

	// Verify all IDs belong to this user by fetching the current list.
	currentExperiences, err := qtx.ListWorkExperiencesByUserID(ctx, pgUserID)
	if err != nil {
		return nil, fmt.Errorf("listing current experiences: %w", err)
	}

	// Build a set of current experience IDs for validation.
	currentIDSet := make(map[uuid.UUID]bool, len(currentExperiences))
	for _, exp := range currentExperiences {
		currentIDSet[uuidFromPgtype(exp.ID)] = true
	}

	// Validate that all provided IDs exist and belong to this user.
	if len(experienceIDs) != len(currentExperiences) {
		return nil, fmt.Errorf("%w: experience_ids count does not match existing experiences", domain.ErrValidation)
	}

	seen := make(map[uuid.UUID]bool, len(experienceIDs))
	for _, expID := range experienceIDs {
		if !currentIDSet[expID] {
			return nil, fmt.Errorf("%w: experience %s not found", domain.ErrNotFound, expID.String())
		}
		if seen[expID] {
			return nil, fmt.Errorf("%w: duplicate experience ID in reorder list", domain.ErrValidation)
		}
		seen[expID] = true
	}

	// Update sort orders.
	for idx, expID := range experienceIDs {
		pgExpID := pgtype.UUID{Bytes: expID, Valid: true}
		if err := qtx.UpdateWorkExperienceSortOrder(ctx, repository.UpdateWorkExperienceSortOrderParams{
			ID:        pgExpID,
			UserID:    pgUserID,
			SortOrder: int32(idx),
		}); err != nil {
			return nil, fmt.Errorf("updating sort order for %s: %w", expID.String(), err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("committing reorder transaction: %w", err)
	}

	slog.Info("work experiences reordered",
		slog.String("user_id", userID.String()),
		slog.Int("count", len(experienceIDs)),
	)

	// Return the updated list.
	return s.ListExperiences(ctx, userID)
}

// toExperienceData constructs ExperienceData from the common fields present
// in all sqlc-generated work_experience row types (each query returns its own struct).
func toExperienceData(id, userID pgtype.UUID, jobTitle, companyName string, location pgtype.Text, startDate string, endDate, description pgtype.Text, sortOrder int32, createdAt, updatedAt pgtype.Timestamptz, isVisible bool) ExperienceData {
	return ExperienceData{
		ID:          uuidFromPgtype(id),
		JobTitle:    jobTitle,
		CompanyName: companyName,
		Location:    location.String,
		Description: description.String,
		SortOrder:   int(sortOrder),
		StartDate:   startDate,
		EndDate:     endDate.String,
		IsVisible:   isVisible,
		CreatedAt:   createdAt.Time,
		UpdatedAt:   updatedAt.Time,
	}
}
