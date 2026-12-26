// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/flaircv/flaircv/backend/internal/audit"
	"github.com/flaircv/flaircv/backend/internal/domain"
	"github.com/flaircv/flaircv/backend/internal/repository"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// AccomplishmentData holds the accomplishment data returned to the caller.
type AccomplishmentData struct {
	ID           uuid.UUID
	ExperienceID *uuid.UUID
	Description  string
	Impact       string
	Category     string
	Tags         []string
	SortOrder    int
	// IsVisible is false when the user has hidden this accomplishment from generated CVs.
	IsVisible bool
	CreatedAt time.Time
	UpdatedAt time.Time
}

// CreateAccomplishmentInput holds the input for creating an accomplishment.
type CreateAccomplishmentInput struct {
	ExperienceID *uuid.UUID
	Description  string
	Impact       *string
	Category     *string
	Tags         []string
}

// UpdateAccomplishmentInput holds the input for updating an accomplishment.
type UpdateAccomplishmentInput struct {
	ExperienceID **uuid.UUID // nil=no change, *nil=clear, *val=set
	Description  *string
	Impact       *string
	Category     *string
	Tags         *[]string
	IsVisible    *bool // nil=no change; false hides the accomplishment from generated CVs
}

// ListAccomplishmentsFilter holds optional filters for listing accomplishments.
type ListAccomplishmentsFilter struct {
	Search       string
	Category     string
	ExperienceID *uuid.UUID
}

// AccomplishmentService handles accomplishment business logic.
type AccomplishmentService struct {
	queries     *repository.Queries
	auditLogger audit.Logger
}

// NewAccomplishmentService creates a new accomplishment service.
func NewAccomplishmentService(queries *repository.Queries, auditLogger audit.Logger) *AccomplishmentService {
	return &AccomplishmentService{queries: queries, auditLogger: auditLogger}
}

// ListAccomplishments returns all accomplishments for the given user with optional filters.
func (s *AccomplishmentService) ListAccomplishments(ctx context.Context, userID uuid.UUID, filter ListAccomplishmentsFilter) ([]AccomplishmentData, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}

	if filter.ExperienceID != nil {
		pgExpID := pgtype.UUID{Bytes: *filter.ExperienceID, Valid: true}
		rows, err := s.queries.ListAccomplishmentsByExperienceID(ctx, repository.ListAccomplishmentsByExperienceIDParams{
			UserID:       pgUserID,
			ExperienceID: pgExpID,
		})
		if err != nil {
			return nil, fmt.Errorf("listing accomplishments: %w", err)
		}
		accomplishments := make([]AccomplishmentData, 0, len(rows))
		for _, row := range rows {
			accomplishments = append(accomplishments, toAccomplishmentData(row.ID, row.UserID, row.ExperienceID, row.Description, row.Impact, row.Category, row.Tags, row.SortOrder, row.CreatedAt, row.UpdatedAt, row.IsVisible))
		}
		return accomplishments, nil
	}

	if filter.Search != "" || filter.Category != "" {
		rows, err := s.queries.SearchAccomplishments(ctx, repository.SearchAccomplishmentsParams{
			UserID:  pgUserID,
			Column2: filter.Search,
			Column3: filter.Category,
		})
		if err != nil {
			return nil, fmt.Errorf("listing accomplishments: %w", err)
		}
		accomplishments := make([]AccomplishmentData, 0, len(rows))
		for _, row := range rows {
			accomplishments = append(accomplishments, toAccomplishmentData(row.ID, row.UserID, row.ExperienceID, row.Description, row.Impact, row.Category, row.Tags, row.SortOrder, row.CreatedAt, row.UpdatedAt, row.IsVisible))
		}
		return accomplishments, nil
	}

	rows, err := s.queries.ListAccomplishmentsByUserID(ctx, pgUserID)
	if err != nil {
		return nil, fmt.Errorf("listing accomplishments: %w", err)
	}
	accomplishments := make([]AccomplishmentData, 0, len(rows))
	for _, row := range rows {
		accomplishments = append(accomplishments, toAccomplishmentData(row.ID, row.UserID, row.ExperienceID, row.Description, row.Impact, row.Category, row.Tags, row.SortOrder, row.CreatedAt, row.UpdatedAt, row.IsVisible))
	}
	return accomplishments, nil
}

// GetAccomplishment returns a single accomplishment by ID for the given user.
func (s *AccomplishmentService) GetAccomplishment(ctx context.Context, userID uuid.UUID, accomplishmentID uuid.UUID) (*AccomplishmentData, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}
	pgID := pgtype.UUID{Bytes: accomplishmentID, Valid: true}

	row, err := s.queries.GetAccomplishmentByID(ctx, repository.GetAccomplishmentByIDParams{
		ID:     pgID,
		UserID: pgUserID,
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("%w: accomplishment not found", domain.ErrNotFound)
		}
		return nil, fmt.Errorf("getting accomplishment: %w", err)
	}

	data := toAccomplishmentData(row.ID, row.UserID, row.ExperienceID, row.Description, row.Impact, row.Category, row.Tags, row.SortOrder, row.CreatedAt, row.UpdatedAt, row.IsVisible)
	return &data, nil
}

// CreateAccomplishment creates a new accomplishment for the given user.
func (s *AccomplishmentService) CreateAccomplishment(ctx context.Context, userID uuid.UUID, input CreateAccomplishmentInput) (*AccomplishmentData, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}

	// Get the next sort order.
	maxSortOrder, err := s.queries.GetMaxAccomplishmentSortOrder(ctx, pgUserID)
	if err != nil {
		return nil, fmt.Errorf("getting max sort order: %w", err)
	}

	params := repository.CreateAccomplishmentParams{
		UserID:      pgUserID,
		Description: input.Description,
		SortOrder:   maxSortOrder + 1,
		Tags:        input.Tags,
	}

	if input.ExperienceID != nil {
		params.ExperienceID = pgtype.UUID{Bytes: *input.ExperienceID, Valid: true}
	}
	if input.Impact != nil {
		params.Impact = pgtype.Text{String: *input.Impact, Valid: *input.Impact != ""}
	}
	if input.Category != nil {
		params.Category = pgtype.Text{String: *input.Category, Valid: *input.Category != ""}
	}

	row, err := s.queries.CreateAccomplishment(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("creating accomplishment: %w", err)
	}

	accomplishmentID := uuidFromPgtype(row.ID)

	// Best-effort email lookup for audit.
	var actorEmail string
	if u, err := s.queries.GetUserByID(ctx, pgUserID); err == nil {
		actorEmail = u.Email
	}

	slog.Info("accomplishment created",
		slog.String("user_id", userID.String()),
		slog.String("accomplishment_id", accomplishmentID.String()),
	)

	_ = s.auditLogger.Log(ctx, audit.Event{
		ActorType:    "user",
		ActorID:      userID,
		ActorEmail:   actorEmail,
		EventType:    "accomplishment",
		Action:       "accomplishment.created",
		ResourceType: "accomplishment",
		ResourceID:   accomplishmentID,
	})

	data := toAccomplishmentData(row.ID, row.UserID, row.ExperienceID, row.Description, row.Impact, row.Category, row.Tags, row.SortOrder, row.CreatedAt, row.UpdatedAt, row.IsVisible)
	return &data, nil
}

// UpdateAccomplishment updates an existing accomplishment.
func (s *AccomplishmentService) UpdateAccomplishment(ctx context.Context, userID uuid.UUID, accomplishmentID uuid.UUID, input UpdateAccomplishmentInput) (*AccomplishmentData, error) {
	// The description is required: it can be changed but not emptied.
	if err := requireNotEmptied("description", input.Description); err != nil {
		return nil, err
	}

	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}
	pgID := pgtype.UUID{Bytes: accomplishmentID, Valid: true}

	// Fetch current record.
	current, err := s.queries.GetAccomplishmentByID(ctx, repository.GetAccomplishmentByIDParams{
		ID:     pgID,
		UserID: pgUserID,
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("%w: accomplishment not found", domain.ErrNotFound)
		}
		return nil, fmt.Errorf("getting current accomplishment: %w", err)
	}

	// Merge updates.
	description := current.Description
	if input.Description != nil {
		description = *input.Description
	}

	impact := current.Impact
	if input.Impact != nil {
		impact = pgtype.Text{String: *input.Impact, Valid: *input.Impact != ""}
	}

	category := current.Category
	if input.Category != nil {
		category = pgtype.Text{String: *input.Category, Valid: *input.Category != ""}
	}

	tags := current.Tags
	if input.Tags != nil {
		tags = *input.Tags
	}

	experienceID := current.ExperienceID
	if input.ExperienceID != nil {
		if *input.ExperienceID == nil {
			experienceID = pgtype.UUID{Valid: false}
		} else {
			experienceID = pgtype.UUID{Bytes: **input.ExperienceID, Valid: true}
		}
	}

	row, err := s.queries.UpdateAccomplishment(ctx, repository.UpdateAccomplishmentParams{
		ID:           pgID,
		UserID:       pgUserID,
		ExperienceID: experienceID,
		Description:  description,
		Impact:       impact,
		Category:     category,
		Tags:         tags,
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("%w: accomplishment not found", domain.ErrNotFound)
		}
		return nil, fmt.Errorf("updating accomplishment: %w", err)
	}

	// Best-effort email lookup for audit.
	var actorEmail string
	if u, err := s.queries.GetUserByID(ctx, pgUserID); err == nil {
		actorEmail = u.Email
	}

	if input.IsVisible != nil && *input.IsVisible != row.IsVisible {
		row, err = s.queries.SetAccomplishmentVisibility(ctx, repository.SetAccomplishmentVisibilityParams{
			ID:        pgID,
			UserID:    pgUserID,
			IsVisible: *input.IsVisible,
		})
		if err != nil {
			if err == pgx.ErrNoRows {
				return nil, fmt.Errorf("%w: accomplishment not found", domain.ErrNotFound)
			}
			return nil, fmt.Errorf("updating accomplishment visibility: %w", err)
		}
	}

	slog.Info("accomplishment updated",
		slog.String("user_id", userID.String()),
		slog.String("accomplishment_id", accomplishmentID.String()),
	)

	_ = s.auditLogger.Log(ctx, audit.Event{
		ActorType:    "user",
		ActorID:      userID,
		ActorEmail:   actorEmail,
		EventType:    "accomplishment",
		Action:       "accomplishment.updated",
		ResourceType: "accomplishment",
		ResourceID:   accomplishmentID,
	})

	data := toAccomplishmentData(row.ID, row.UserID, row.ExperienceID, row.Description, row.Impact, row.Category, row.Tags, row.SortOrder, row.CreatedAt, row.UpdatedAt, row.IsVisible)
	return &data, nil
}

// DeleteAccomplishment deletes an accomplishment by ID.
func (s *AccomplishmentService) DeleteAccomplishment(ctx context.Context, userID uuid.UUID, accomplishmentID uuid.UUID) error {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}
	pgID := pgtype.UUID{Bytes: accomplishmentID, Valid: true}

	rowsAffected, err := s.queries.DeleteAccomplishment(ctx, repository.DeleteAccomplishmentParams{
		ID:     pgID,
		UserID: pgUserID,
	})
	if err != nil {
		return fmt.Errorf("deleting accomplishment: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("%w: accomplishment not found", domain.ErrNotFound)
	}

	// Best-effort email lookup for audit.
	var actorEmail string
	if u, err := s.queries.GetUserByID(ctx, pgUserID); err == nil {
		actorEmail = u.Email
	}

	slog.Info("accomplishment deleted",
		slog.String("user_id", userID.String()),
		slog.String("accomplishment_id", accomplishmentID.String()),
	)

	_ = s.auditLogger.Log(ctx, audit.Event{
		ActorType:    "user",
		ActorID:      userID,
		ActorEmail:   actorEmail,
		EventType:    "accomplishment",
		Action:       "accomplishment.deleted",
		ResourceType: "accomplishment",
		ResourceID:   accomplishmentID,
	})

	return nil
}

// BulkDeleteAccomplishments deletes multiple accomplishments by IDs for a given user.
func (s *AccomplishmentService) BulkDeleteAccomplishments(ctx context.Context, userID uuid.UUID, ids []uuid.UUID) (int64, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}
	pgIDs := make([]pgtype.UUID, len(ids))
	for i, id := range ids {
		pgIDs[i] = pgtype.UUID{Bytes: id, Valid: true}
	}

	rowsAffected, err := s.queries.BulkDeleteAccomplishments(ctx, repository.BulkDeleteAccomplishmentsParams{
		Ids:    pgIDs,
		UserID: pgUserID,
	})
	if err != nil {
		return 0, fmt.Errorf("bulk deleting accomplishments: %w", err)
	}

	slog.Info("accomplishments bulk deleted",
		slog.String("user_id", userID.String()),
		slog.Int64("deleted_count", rowsAffected),
	)

	return rowsAffected, nil
}

// toAccomplishmentData constructs AccomplishmentData from the common fields present
// in every sqlc-generated accomplishment row type.
func toAccomplishmentData(id, userID, experienceID pgtype.UUID, description string, impact, category pgtype.Text, tags []string, sortOrder int32, createdAt, updatedAt pgtype.Timestamptz, isVisible bool) AccomplishmentData {
	data := AccomplishmentData{
		ID:          uuidFromPgtype(id),
		Description: description,
		Impact:      impact.String,
		Category:    category.String,
		Tags:        tags,
		SortOrder:   int(sortOrder),
		IsVisible:   isVisible,
		CreatedAt:   createdAt.Time,
		UpdatedAt:   updatedAt.Time,
	}

	if experienceID.Valid {
		expID := uuidFromPgtype(experienceID)
		data.ExperienceID = &expID
	}

	return data
}
