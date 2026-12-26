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

// SkillData holds the skill data returned to the caller.
type SkillData struct {
	ID              uuid.UUID
	Name            string
	Category        string
	Proficiency     string
	YearsExperience *int
	CreatedAt       time.Time
}

// CreateSkillInput holds the input for creating a skill.
type CreateSkillInput struct {
	Name            string
	Category        string
	Proficiency     *string
	YearsExperience *int
}

// UpdateSkillInput holds the input for updating a skill.
type UpdateSkillInput struct {
	Name            *string
	Category        *string
	Proficiency     **string // nil=no change, *nil=clear, *val=set
	YearsExperience **int    // nil=no change, *nil=clear, *val=set
}

// SkillService handles skill business logic.
type SkillService struct {
	queries *repository.Queries
}

// NewSkillService creates a new skill service.
func NewSkillService(queries *repository.Queries) *SkillService {
	return &SkillService{queries: queries}
}

// ListSkills returns all skills for the given user with optional category filter.
func (s *SkillService) ListSkills(ctx context.Context, userID uuid.UUID, category string) ([]SkillData, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}

	var rows []repository.Skill
	var err error

	if category != "" {
		rows, err = s.queries.ListSkillsByCategory(ctx, repository.ListSkillsByCategoryParams{
			UserID:   pgUserID,
			Category: category,
		})
	} else {
		rows, err = s.queries.ListSkillsByUserID(ctx, pgUserID)
	}

	if err != nil {
		return nil, fmt.Errorf("listing skills: %w", err)
	}

	skills := make([]SkillData, 0, len(rows))
	for _, row := range rows {
		skills = append(skills, skillRowToData(row))
	}

	return skills, nil
}

// GetSkill returns a single skill by ID for the given user.
func (s *SkillService) GetSkill(ctx context.Context, userID uuid.UUID, skillID uuid.UUID) (*SkillData, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}
	pgID := pgtype.UUID{Bytes: skillID, Valid: true}

	row, err := s.queries.GetSkillByID(ctx, repository.GetSkillByIDParams{
		ID:     pgID,
		UserID: pgUserID,
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("%w: skill not found", domain.ErrNotFound)
		}
		return nil, fmt.Errorf("getting skill: %w", err)
	}

	data := skillRowToData(row)
	return &data, nil
}

// CreateSkill creates a new skill for the given user.
func (s *SkillService) CreateSkill(ctx context.Context, userID uuid.UUID, input CreateSkillInput) (*SkillData, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}

	params := repository.CreateSkillParams{
		UserID:   pgUserID,
		Name:     input.Name,
		Category: input.Category,
	}

	if input.Proficiency != nil {
		params.Proficiency = pgtype.Text{String: *input.Proficiency, Valid: *input.Proficiency != ""}
	}
	if input.YearsExperience != nil {
		params.YearsExperience = pgtype.Int4{Int32: int32(*input.YearsExperience), Valid: true}
	}

	row, err := s.queries.CreateSkill(ctx, params)
	if err != nil {
		if isDuplicateKeyError(err) {
			return nil, fmt.Errorf("%w: skill with this name already exists", domain.ErrDuplicate)
		}
		return nil, fmt.Errorf("creating skill: %w", err)
	}

	slog.Info("skill created",
		slog.String("user_id", userID.String()),
		slog.String("skill_id", uuidFromPgtype(row.ID).String()),
	)

	data := skillRowToData(row)
	return &data, nil
}

// UpdateSkill updates an existing skill.
func (s *SkillService) UpdateSkill(ctx context.Context, userID uuid.UUID, skillID uuid.UUID, input UpdateSkillInput) (*SkillData, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}
	pgID := pgtype.UUID{Bytes: skillID, Valid: true}

	// Fetch current record.
	current, err := s.queries.GetSkillByID(ctx, repository.GetSkillByIDParams{
		ID:     pgID,
		UserID: pgUserID,
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("%w: skill not found", domain.ErrNotFound)
		}
		return nil, fmt.Errorf("getting current skill: %w", err)
	}

	// Merge updates.
	name := current.Name
	if input.Name != nil {
		name = *input.Name
	}

	category := current.Category
	if input.Category != nil {
		category = *input.Category
	}

	proficiency := current.Proficiency
	if input.Proficiency != nil {
		if *input.Proficiency == nil {
			proficiency = pgtype.Text{Valid: false}
		} else {
			proficiency = pgtype.Text{String: **input.Proficiency, Valid: **input.Proficiency != ""}
		}
	}

	yearsExperience := current.YearsExperience
	if input.YearsExperience != nil {
		if *input.YearsExperience == nil {
			yearsExperience = pgtype.Int4{Valid: false}
		} else {
			yearsExperience = pgtype.Int4{Int32: int32(**input.YearsExperience), Valid: true}
		}
	}

	row, err := s.queries.UpdateSkill(ctx, repository.UpdateSkillParams{
		ID:              pgID,
		UserID:          pgUserID,
		Name:            name,
		Category:        category,
		Proficiency:     proficiency,
		YearsExperience: yearsExperience,
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("%w: skill not found", domain.ErrNotFound)
		}
		if isDuplicateKeyError(err) {
			return nil, fmt.Errorf("%w: skill with this name already exists", domain.ErrDuplicate)
		}
		return nil, fmt.Errorf("updating skill: %w", err)
	}

	slog.Info("skill updated",
		slog.String("user_id", userID.String()),
		slog.String("skill_id", skillID.String()),
	)

	data := skillRowToData(row)
	return &data, nil
}

// DeleteSkill deletes a skill by ID.
func (s *SkillService) DeleteSkill(ctx context.Context, userID uuid.UUID, skillID uuid.UUID) error {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}
	pgID := pgtype.UUID{Bytes: skillID, Valid: true}

	rowsAffected, err := s.queries.DeleteSkill(ctx, repository.DeleteSkillParams{
		ID:     pgID,
		UserID: pgUserID,
	})
	if err != nil {
		return fmt.Errorf("deleting skill: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("%w: skill not found", domain.ErrNotFound)
	}

	slog.Info("skill deleted",
		slog.String("user_id", userID.String()),
		slog.String("skill_id", skillID.String()),
	)

	return nil
}

// BulkDeleteSkills deletes multiple skills by IDs for a given user.
func (s *SkillService) BulkDeleteSkills(ctx context.Context, userID uuid.UUID, ids []uuid.UUID) (int64, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}
	pgIDs := make([]pgtype.UUID, len(ids))
	for i, id := range ids {
		pgIDs[i] = pgtype.UUID{Bytes: id, Valid: true}
	}

	rowsAffected, err := s.queries.BulkDeleteSkills(ctx, repository.BulkDeleteSkillsParams{
		Ids:    pgIDs,
		UserID: pgUserID,
	})
	if err != nil {
		return 0, fmt.Errorf("bulk deleting skills: %w", err)
	}

	slog.Info("skills bulk deleted",
		slog.String("user_id", userID.String()),
		slog.Int64("deleted_count", rowsAffected),
	)

	return rowsAffected, nil
}

// ListSkillAccomplishments returns accomplishments linked to a skill.
func (s *SkillService) ListSkillAccomplishments(ctx context.Context, userID uuid.UUID, skillID uuid.UUID) ([]AccomplishmentData, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}
	pgSkillID := pgtype.UUID{Bytes: skillID, Valid: true}

	// Verify the skill exists and belongs to this user.
	_, err := s.queries.GetSkillByID(ctx, repository.GetSkillByIDParams{
		ID:     pgSkillID,
		UserID: pgUserID,
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("%w: skill not found", domain.ErrNotFound)
		}
		return nil, fmt.Errorf("verifying skill ownership: %w", err)
	}

	rows, err := s.queries.ListAccomplishmentsBySkillID(ctx, repository.ListAccomplishmentsBySkillIDParams{
		SkillID: pgSkillID,
		UserID:  pgUserID,
	})
	if err != nil {
		return nil, fmt.Errorf("listing accomplishments for skill: %w", err)
	}

	accomplishments := make([]AccomplishmentData, 0, len(rows))
	for _, row := range rows {
		accomplishments = append(accomplishments, toAccomplishmentData(row.ID, row.UserID, row.ExperienceID, row.Description, row.Impact, row.Category, row.Tags, row.SortOrder, row.CreatedAt, row.UpdatedAt, row.IsVisible))
	}

	return accomplishments, nil
}

// LinkSkillAccomplishment creates a link between a skill and an accomplishment.
func (s *SkillService) LinkSkillAccomplishment(ctx context.Context, userID uuid.UUID, skillID uuid.UUID, accomplishmentID uuid.UUID) error {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}
	pgSkillID := pgtype.UUID{Bytes: skillID, Valid: true}
	pgAccomplishmentID := pgtype.UUID{Bytes: accomplishmentID, Valid: true}

	// Verify skill belongs to user.
	_, err := s.queries.GetSkillByID(ctx, repository.GetSkillByIDParams{
		ID:     pgSkillID,
		UserID: pgUserID,
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return fmt.Errorf("%w: skill not found", domain.ErrNotFound)
		}
		return fmt.Errorf("verifying skill ownership: %w", err)
	}

	// Verify accomplishment belongs to user.
	_, err = s.queries.GetAccomplishmentByID(ctx, repository.GetAccomplishmentByIDParams{
		ID:     pgAccomplishmentID,
		UserID: pgUserID,
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return fmt.Errorf("%w: accomplishment not found", domain.ErrNotFound)
		}
		return fmt.Errorf("verifying accomplishment ownership: %w", err)
	}

	err = s.queries.LinkAccomplishmentSkill(ctx, repository.LinkAccomplishmentSkillParams{
		AccomplishmentID: pgAccomplishmentID,
		SkillID:          pgSkillID,
	})
	if err != nil {
		return fmt.Errorf("linking skill to accomplishment: %w", err)
	}

	slog.Info("skill linked to accomplishment",
		slog.String("user_id", userID.String()),
		slog.String("skill_id", skillID.String()),
		slog.String("accomplishment_id", accomplishmentID.String()),
	)

	return nil
}

// UnlinkSkillAccomplishment removes the link between a skill and an accomplishment.
func (s *SkillService) UnlinkSkillAccomplishment(ctx context.Context, userID uuid.UUID, skillID uuid.UUID, accomplishmentID uuid.UUID) error {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}
	pgSkillID := pgtype.UUID{Bytes: skillID, Valid: true}
	pgAccomplishmentID := pgtype.UUID{Bytes: accomplishmentID, Valid: true}

	// Verify skill belongs to user.
	_, err := s.queries.GetSkillByID(ctx, repository.GetSkillByIDParams{
		ID:     pgSkillID,
		UserID: pgUserID,
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return fmt.Errorf("%w: skill not found", domain.ErrNotFound)
		}
		return fmt.Errorf("verifying skill ownership: %w", err)
	}

	rowsAffected, err := s.queries.UnlinkAccomplishmentSkill(ctx, repository.UnlinkAccomplishmentSkillParams{
		AccomplishmentID: pgAccomplishmentID,
		SkillID:          pgSkillID,
	})
	if err != nil {
		return fmt.Errorf("unlinking skill from accomplishment: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("%w: link not found", domain.ErrNotFound)
	}

	slog.Info("skill unlinked from accomplishment",
		slog.String("user_id", userID.String()),
		slog.String("skill_id", skillID.String()),
		slog.String("accomplishment_id", accomplishmentID.String()),
	)

	return nil
}

// skillRowToData converts a repository Skill row to service data.
func skillRowToData(row repository.Skill) SkillData {
	data := SkillData{
		ID:        uuidFromPgtype(row.ID),
		Name:      row.Name,
		Category:  row.Category,
		CreatedAt: row.CreatedAt.Time,
	}

	if row.Proficiency.Valid {
		data.Proficiency = row.Proficiency.String
	}
	if row.YearsExperience.Valid {
		years := int(row.YearsExperience.Int32)
		data.YearsExperience = &years
	}

	return data
}
