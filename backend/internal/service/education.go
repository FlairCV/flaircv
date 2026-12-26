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
	"github.com/flaircv/flaircv/backend/internal/domain"
	"github.com/flaircv/flaircv/backend/internal/repository"
)

// EducationData holds the education data returned to the caller.
type EducationData struct {
	ID              uuid.UUID
	Institution     string
	Degree          string
	FieldOfStudy    string
	StartDate       string
	EndDate         string
	GPA             string
	Description     string
	IsCertification bool
	SortOrder       int
	// IsVisible is false when the user has hidden this entry from generated CVs.
	IsVisible bool
	CreatedAt time.Time
	UpdatedAt time.Time
}

// CreateEducationInput holds the input for creating an education entry.
type CreateEducationInput struct {
	Institution     string
	Degree          *string
	FieldOfStudy    *string
	StartDate       *string
	EndDate         *string
	GPA             *string
	Description     *string
	IsCertification bool
}

// UpdateEducationInput holds the input for updating an education entry.
type UpdateEducationInput struct {
	Institution     *string
	Degree          **string // nil=no change, *nil=clear, *val=set
	FieldOfStudy    **string // nil=no change, *nil=clear, *val=set
	StartDate       **string // nil=no change, *nil=clear, *val=set
	EndDate         **string // nil=no change, *nil=clear, *val=set
	GPA             **string // nil=no change, *nil=clear, *val=set
	Description     **string // nil=no change, *nil=clear, *val=set
	IsCertification *bool    // nil=no change
	IsVisible       *bool    // nil=no change; false hides the entry from generated CVs
}

// EducationService handles education business logic.
type EducationService struct {
	queries *repository.Queries
}

// NewEducationService creates a new education service.
func NewEducationService(queries *repository.Queries) *EducationService {
	return &EducationService{queries: queries}
}

// ListEducation returns all education entries for the given user.
func (s *EducationService) ListEducation(ctx context.Context, userID uuid.UUID) ([]EducationData, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}

	rows, err := s.queries.ListEducationByUserID(ctx, pgUserID)
	if err != nil {
		return nil, fmt.Errorf("listing education: %w", err)
	}

	entries := make([]EducationData, 0, len(rows))
	for _, row := range rows {
		entries = append(entries, educationRowToData(row.ID, row.Institution, row.Degree, row.FieldOfStudy, row.StartDate, row.EndDate, row.Gpa, row.Description, row.IsCertification, row.SortOrder, row.CreatedAt, row.UpdatedAt, row.IsVisible))
	}

	return entries, nil
}

// GetEducation returns a single education entry by ID for the given user.
func (s *EducationService) GetEducation(ctx context.Context, userID uuid.UUID, educationID uuid.UUID) (*EducationData, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}
	pgID := pgtype.UUID{Bytes: educationID, Valid: true}

	row, err := s.queries.GetEducationByID(ctx, repository.GetEducationByIDParams{
		ID:     pgID,
		UserID: pgUserID,
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("%w: education entry not found", domain.ErrNotFound)
		}
		return nil, fmt.Errorf("getting education: %w", err)
	}

	data := educationRowToData(row.ID, row.Institution, row.Degree, row.FieldOfStudy, row.StartDate, row.EndDate, row.Gpa, row.Description, row.IsCertification, row.SortOrder, row.CreatedAt, row.UpdatedAt, row.IsVisible)
	return &data, nil
}

// CreateEducation creates a new education entry for the given user.
func (s *EducationService) CreateEducation(ctx context.Context, userID uuid.UUID, input CreateEducationInput) (*EducationData, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}

	// Get the next sort order.
	maxSortOrder, err := s.queries.GetMaxEducationSortOrder(ctx, pgUserID)
	if err != nil {
		return nil, fmt.Errorf("getting max sort order: %w", err)
	}

	params := repository.CreateEducationParams{
		UserID:          pgUserID,
		Institution:     input.Institution,
		IsCertification: input.IsCertification,
		SortOrder:       maxSortOrder + 1,
	}

	if input.Degree != nil {
		params.Degree = pgtype.Text{String: *input.Degree, Valid: *input.Degree != ""}
	}
	if input.FieldOfStudy != nil {
		params.FieldOfStudy = pgtype.Text{String: *input.FieldOfStudy, Valid: *input.FieldOfStudy != ""}
	}
	if input.StartDate != nil {
		params.StartDate = pgtype.Text{String: *input.StartDate, Valid: *input.StartDate != ""}
	}
	if input.EndDate != nil {
		params.EndDate = pgtype.Text{String: *input.EndDate, Valid: *input.EndDate != ""}
	}
	if input.GPA != nil {
		params.Gpa = pgtype.Text{String: *input.GPA, Valid: *input.GPA != ""}
	}
	if input.Description != nil {
		params.Description = pgtype.Text{String: *input.Description, Valid: *input.Description != ""}
	}

	row, err := s.queries.CreateEducation(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("creating education: %w", err)
	}

	slog.Info("education created",
		slog.String("user_id", userID.String()),
		slog.String("education_id", uuidFromPgtype(row.ID).String()),
	)

	data := educationRowToData(row.ID, row.Institution, row.Degree, row.FieldOfStudy, row.StartDate, row.EndDate, row.Gpa, row.Description, row.IsCertification, row.SortOrder, row.CreatedAt, row.UpdatedAt, row.IsVisible)
	return &data, nil
}

// UpdateEducation updates an existing education entry.
func (s *EducationService) UpdateEducation(ctx context.Context, userID uuid.UUID, educationID uuid.UUID, input UpdateEducationInput) (*EducationData, error) {
	// The institution is required: it can be changed but not emptied. Every
	// other field is optional and an empty value clears it.
	if err := requireNotEmptied("institution", input.Institution); err != nil {
		return nil, err
	}

	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}
	pgID := pgtype.UUID{Bytes: educationID, Valid: true}

	// Fetch current record.
	current, err := s.queries.GetEducationByID(ctx, repository.GetEducationByIDParams{
		ID:     pgID,
		UserID: pgUserID,
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("%w: education entry not found", domain.ErrNotFound)
		}
		return nil, fmt.Errorf("getting current education: %w", err)
	}

	// Merge updates.
	institution := current.Institution
	if input.Institution != nil {
		institution = *input.Institution
	}

	degree := current.Degree
	if input.Degree != nil {
		if *input.Degree == nil {
			degree = pgtype.Text{Valid: false}
		} else {
			degree = pgtype.Text{String: **input.Degree, Valid: **input.Degree != ""}
		}
	}

	fieldOfStudy := current.FieldOfStudy
	if input.FieldOfStudy != nil {
		if *input.FieldOfStudy == nil {
			fieldOfStudy = pgtype.Text{Valid: false}
		} else {
			fieldOfStudy = pgtype.Text{String: **input.FieldOfStudy, Valid: **input.FieldOfStudy != ""}
		}
	}

	startDate := current.StartDate
	if input.StartDate != nil {
		if *input.StartDate == nil {
			startDate = pgtype.Text{Valid: false}
		} else {
			startDate = pgtype.Text{String: **input.StartDate, Valid: **input.StartDate != ""}
		}
	}

	endDate := current.EndDate
	if input.EndDate != nil {
		if *input.EndDate == nil {
			endDate = pgtype.Text{Valid: false}
		} else {
			endDate = pgtype.Text{String: **input.EndDate, Valid: **input.EndDate != ""}
		}
	}

	gpa := current.Gpa
	if input.GPA != nil {
		if *input.GPA == nil {
			gpa = pgtype.Text{Valid: false}
		} else {
			gpa = pgtype.Text{String: **input.GPA, Valid: **input.GPA != ""}
		}
	}

	description := current.Description
	if input.Description != nil {
		if *input.Description == nil {
			description = pgtype.Text{Valid: false}
		} else {
			description = pgtype.Text{String: **input.Description, Valid: **input.Description != ""}
		}
	}

	isCertification := current.IsCertification
	if input.IsCertification != nil {
		isCertification = *input.IsCertification
	}

	row, err := s.queries.UpdateEducation(ctx, repository.UpdateEducationParams{
		ID:              pgID,
		UserID:          pgUserID,
		Institution:     institution,
		Degree:          degree,
		FieldOfStudy:    fieldOfStudy,
		StartDate:       startDate,
		EndDate:         endDate,
		Gpa:             gpa,
		Description:     description,
		IsCertification: isCertification,
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("%w: education entry not found", domain.ErrNotFound)
		}
		return nil, fmt.Errorf("updating education: %w", err)
	}

	if input.IsVisible != nil && *input.IsVisible != row.IsVisible {
		row, err = s.queries.SetEducationVisibility(ctx, repository.SetEducationVisibilityParams{
			ID:        pgID,
			UserID:    pgUserID,
			IsVisible: *input.IsVisible,
		})
		if err != nil {
			if err == pgx.ErrNoRows {
				return nil, fmt.Errorf("%w: education entry not found", domain.ErrNotFound)
			}
			return nil, fmt.Errorf("updating education visibility: %w", err)
		}
	}

	slog.Info("education updated",
		slog.String("user_id", userID.String()),
		slog.String("education_id", educationID.String()),
	)

	data := educationRowToData(row.ID, row.Institution, row.Degree, row.FieldOfStudy, row.StartDate, row.EndDate, row.Gpa, row.Description, row.IsCertification, row.SortOrder, row.CreatedAt, row.UpdatedAt, row.IsVisible)
	return &data, nil
}

// DeleteEducation deletes an education entry by ID.
func (s *EducationService) DeleteEducation(ctx context.Context, userID uuid.UUID, educationID uuid.UUID) error {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}
	pgID := pgtype.UUID{Bytes: educationID, Valid: true}

	rowsAffected, err := s.queries.DeleteEducation(ctx, repository.DeleteEducationParams{
		ID:     pgID,
		UserID: pgUserID,
	})
	if err != nil {
		return fmt.Errorf("deleting education: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("%w: education entry not found", domain.ErrNotFound)
	}

	slog.Info("education deleted",
		slog.String("user_id", userID.String()),
		slog.String("education_id", educationID.String()),
	)

	return nil
}

// BulkDeleteEducation deletes multiple education entries by IDs for a given user.
func (s *EducationService) BulkDeleteEducation(ctx context.Context, userID uuid.UUID, ids []uuid.UUID) (int64, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}
	pgIDs := make([]pgtype.UUID, len(ids))
	for i, id := range ids {
		pgIDs[i] = pgtype.UUID{Bytes: id, Valid: true}
	}

	rowsAffected, err := s.queries.BulkDeleteEducation(ctx, repository.BulkDeleteEducationParams{
		Ids:    pgIDs,
		UserID: pgUserID,
	})
	if err != nil {
		return 0, fmt.Errorf("bulk deleting education: %w", err)
	}

	slog.Info("education bulk deleted",
		slog.String("user_id", userID.String()),
		slog.Int64("deleted_count", rowsAffected),
	)

	return rowsAffected, nil
}

// educationRowToData converts any sqlc-generated education row to service data.
// All education row types (Create/Get/List/Update) share the same field layout.
func educationRowToData(id pgtype.UUID, institution string, degree, fieldOfStudy, startDate, endDate, gpa, description pgtype.Text, isCertification bool, sortOrder int32, createdAt, updatedAt pgtype.Timestamptz, isVisible bool) EducationData {
	return EducationData{
		ID:              uuidFromPgtype(id),
		Institution:     institution,
		Degree:          degree.String,
		FieldOfStudy:    fieldOfStudy.String,
		StartDate:       startDate.String,
		EndDate:         endDate.String,
		GPA:             gpa.String,
		Description:     description.String,
		IsCertification: isCertification,
		SortOrder:       int(sortOrder),
		IsVisible:       isVisible,
		CreatedAt:       createdAt.Time,
		UpdatedAt:       updatedAt.Time,
	}
}
