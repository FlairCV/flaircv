// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"fmt"
	"log/slog"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/flaircv/flaircv/backend/internal/domain"
	"github.com/flaircv/flaircv/backend/internal/repository"
)

// leadingBulletRe matches common bullet / list-marker prefixes so we can strip
// them and keep only the plain text.  Handles:
//   - Unicode bullets: •◦▪▸►‣⁃◆◇○●★☆→⇒»
//   - ASCII list markers: - * – —
//   - Numbered prefixes: "1.", "2)", "(3)", "12."
var leadingBulletRe = regexp.MustCompile(`^[\s]*(?:[•◦▪▸►‣⁃◆◇○●★☆→⇒»\-\*–—]+|\(?[0-9]+[.\)]+)[\s]*`)

// cleanDetailContent strips bullet-point markers and surrounding whitespace
// from a detail line, returning only the clean text.
func cleanDetailContent(s string) string {
	s = strings.TrimSpace(s)
	s = leadingBulletRe.ReplaceAllString(s, "")
	s = strings.TrimSpace(s)
	return s
}

// ExperienceDetailData holds the experience detail data returned to the caller.
type ExperienceDetailData struct {
	ID           uuid.UUID
	ExperienceID uuid.UUID
	Content      string
	SortOrder    int
	// IsVisible is false when the user has hidden this highlight from generated CVs.
	IsVisible bool
	CreatedAt time.Time
	UpdatedAt time.Time
}

// CreateExperienceDetailInput holds the input for creating an experience detail line.
type CreateExperienceDetailInput struct {
	Content string
}

// UpdateExperienceDetailInput holds the input for updating an experience detail line.
// Nil fields mean "keep current value".
type UpdateExperienceDetailInput struct {
	Content   *string
	IsVisible *bool // nil=no change; false hides the highlight from generated CVs
}

// ExperienceDetailService handles experience detail business logic.
type ExperienceDetailService struct {
	pool    *pgxpool.Pool
	queries *repository.Queries
}

// NewExperienceDetailService creates a new experience detail service.
func NewExperienceDetailService(pool *pgxpool.Pool, queries *repository.Queries) *ExperienceDetailService {
	return &ExperienceDetailService{
		pool:    pool,
		queries: queries,
	}
}

// ListDetails returns all detail lines for a specific work experience.
func (s *ExperienceDetailService) ListDetails(ctx context.Context, userID uuid.UUID, experienceID uuid.UUID) ([]ExperienceDetailData, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}
	pgExpID := pgtype.UUID{Bytes: experienceID, Valid: true}

	// Verify the experience belongs to the user.
	if _, err := s.queries.GetWorkExperienceByID(ctx, repository.GetWorkExperienceByIDParams{
		ID:     pgExpID,
		UserID: pgUserID,
	}); err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("%w: work experience not found", domain.ErrNotFound)
		}
		return nil, fmt.Errorf("verifying work experience: %w", err)
	}

	rows, err := s.queries.ListExperienceDetailsByExperienceID(ctx, repository.ListExperienceDetailsByExperienceIDParams{
		ExperienceID: pgExpID,
		UserID:       pgUserID,
	})
	if err != nil {
		return nil, fmt.Errorf("listing experience details: %w", err)
	}

	details := make([]ExperienceDetailData, 0, len(rows))
	for _, row := range rows {
		details = append(details, toExperienceDetailData(row.ID, row.ExperienceID, row.Content, row.SortOrder, row.CreatedAt, row.UpdatedAt, row.IsVisible))
	}

	return details, nil
}

// GetDetail returns a single experience detail by ID.
func (s *ExperienceDetailService) GetDetail(ctx context.Context, userID uuid.UUID, detailID uuid.UUID) (*ExperienceDetailData, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}
	pgDetailID := pgtype.UUID{Bytes: detailID, Valid: true}

	row, err := s.queries.GetExperienceDetailByID(ctx, repository.GetExperienceDetailByIDParams{
		ID:     pgDetailID,
		UserID: pgUserID,
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("%w: experience detail not found", domain.ErrNotFound)
		}
		return nil, fmt.Errorf("getting experience detail: %w", err)
	}

	data := toExperienceDetailData(row.ID, row.ExperienceID, row.Content, row.SortOrder, row.CreatedAt, row.UpdatedAt, row.IsVisible)
	return &data, nil
}

// CreateDetail creates a new detail line for a work experience.
func (s *ExperienceDetailService) CreateDetail(ctx context.Context, userID uuid.UUID, experienceID uuid.UUID, input CreateExperienceDetailInput) (*ExperienceDetailData, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}
	pgExpID := pgtype.UUID{Bytes: experienceID, Valid: true}

	// Verify the experience belongs to the user.
	if _, err := s.queries.GetWorkExperienceByID(ctx, repository.GetWorkExperienceByIDParams{
		ID:     pgExpID,
		UserID: pgUserID,
	}); err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("%w: work experience not found", domain.ErrNotFound)
		}
		return nil, fmt.Errorf("verifying work experience: %w", err)
	}

	cleaned := cleanDetailContent(input.Content)
	if cleaned == "" {
		return nil, fmt.Errorf("%w: content must not be empty", domain.ErrValidation)
	}

	// Get the next sort order.
	maxSortOrder, err := s.queries.GetMaxExperienceDetailSortOrder(ctx, repository.GetMaxExperienceDetailSortOrderParams{
		ExperienceID: pgExpID,
		UserID:       pgUserID,
	})
	if err != nil {
		return nil, fmt.Errorf("getting max sort order: %w", err)
	}
	nextSortOrder := maxSortOrder + 1

	row, err := s.queries.CreateExperienceDetail(ctx, repository.CreateExperienceDetailParams{
		ExperienceID: pgExpID,
		UserID:       pgUserID,
		Content:      cleaned,
		SortOrder:    nextSortOrder,
	})
	if err != nil {
		return nil, fmt.Errorf("creating experience detail: %w", err)
	}

	slog.Info("experience detail created",
		slog.String("user_id", userID.String()),
		slog.String("experience_id", experienceID.String()),
		slog.String("detail_id", uuidFromPgtype(row.ID).String()),
	)

	data := toExperienceDetailData(row.ID, row.ExperienceID, row.Content, row.SortOrder, row.CreatedAt, row.UpdatedAt, row.IsVisible)
	return &data, nil
}

// BulkCreateDetails creates multiple detail lines at once for a work experience.
func (s *ExperienceDetailService) BulkCreateDetails(ctx context.Context, userID uuid.UUID, experienceID uuid.UUID, contents []string) ([]ExperienceDetailData, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}
	pgExpID := pgtype.UUID{Bytes: experienceID, Valid: true}

	if len(contents) == 0 {
		return nil, fmt.Errorf("%w: at least one detail line is required", domain.ErrValidation)
	}
	if len(contents) > 50 {
		return nil, fmt.Errorf("%w: maximum 50 detail lines per bulk create", domain.ErrValidation)
	}

	// Verify the experience belongs to the user.
	if _, err := s.queries.GetWorkExperienceByID(ctx, repository.GetWorkExperienceByIDParams{
		ID:     pgExpID,
		UserID: pgUserID,
	}); err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("%w: work experience not found", domain.ErrNotFound)
		}
		return nil, fmt.Errorf("verifying work experience: %w", err)
	}

	// Get the current max sort order.
	maxSortOrder, err := s.queries.GetMaxExperienceDetailSortOrder(ctx, repository.GetMaxExperienceDetailSortOrderParams{
		ExperienceID: pgExpID,
		UserID:       pgUserID,
	})
	if err != nil {
		return nil, fmt.Errorf("getting max sort order: %w", err)
	}

	results := make([]ExperienceDetailData, 0, len(contents))

	for i, content := range contents {
		cleaned := cleanDetailContent(content)
		if cleaned == "" {
			continue
		}

		row, err := s.queries.CreateExperienceDetail(ctx, repository.CreateExperienceDetailParams{
			ExperienceID: pgExpID,
			UserID:       pgUserID,
			Content:      cleaned,
			SortOrder:    maxSortOrder + int32(i) + 1,
		})
		if err != nil {
			return nil, fmt.Errorf("creating detail %d: %w", i+1, err)
		}

		results = append(results, toExperienceDetailData(row.ID, row.ExperienceID, row.Content, row.SortOrder, row.CreatedAt, row.UpdatedAt, row.IsVisible))
	}

	slog.Info("experience details bulk created",
		slog.String("user_id", userID.String()),
		slog.String("experience_id", experienceID.String()),
		slog.Int("count", len(results)),
	)

	return results, nil
}

// UpdateDetail updates an existing experience detail line.
func (s *ExperienceDetailService) UpdateDetail(ctx context.Context, userID uuid.UUID, detailID uuid.UUID, input UpdateExperienceDetailInput) (*ExperienceDetailData, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}
	pgDetailID := pgtype.UUID{Bytes: detailID, Valid: true}

	// Fetch current record.
	current, err := s.queries.GetExperienceDetailByID(ctx, repository.GetExperienceDetailByIDParams{
		ID:     pgDetailID,
		UserID: pgUserID,
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("%w: experience detail not found", domain.ErrNotFound)
		}
		return nil, fmt.Errorf("getting current experience detail: %w", err)
	}

	// Merge updates with current values.
	content := current.Content
	if input.Content != nil {
		content = cleanDetailContent(*input.Content)
	}

	if content == "" {
		return nil, fmt.Errorf("%w: content must not be empty", domain.ErrValidation)
	}

	row, err := s.queries.UpdateExperienceDetail(ctx, repository.UpdateExperienceDetailParams{
		ID:      pgDetailID,
		UserID:  pgUserID,
		Content: content,
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("%w: experience detail not found", domain.ErrNotFound)
		}
		return nil, fmt.Errorf("updating experience detail: %w", err)
	}

	if input.IsVisible != nil && *input.IsVisible != row.IsVisible {
		row, err = s.queries.SetExperienceDetailVisibility(ctx, repository.SetExperienceDetailVisibilityParams{
			ID:        pgDetailID,
			UserID:    pgUserID,
			IsVisible: *input.IsVisible,
		})
		if err != nil {
			if err == pgx.ErrNoRows {
				return nil, fmt.Errorf("%w: experience detail not found", domain.ErrNotFound)
			}
			return nil, fmt.Errorf("updating experience detail visibility: %w", err)
		}
	}

	slog.Info("experience detail updated",
		slog.String("user_id", userID.String()),
		slog.String("detail_id", detailID.String()),
	)

	data := toExperienceDetailData(row.ID, row.ExperienceID, row.Content, row.SortOrder, row.CreatedAt, row.UpdatedAt, row.IsVisible)
	return &data, nil
}

// DeleteDetail deletes an experience detail line by ID.
func (s *ExperienceDetailService) DeleteDetail(ctx context.Context, userID uuid.UUID, detailID uuid.UUID) error {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}
	pgDetailID := pgtype.UUID{Bytes: detailID, Valid: true}

	rowsAffected, err := s.queries.DeleteExperienceDetail(ctx, repository.DeleteExperienceDetailParams{
		ID:     pgDetailID,
		UserID: pgUserID,
	})
	if err != nil {
		return fmt.Errorf("deleting experience detail: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("%w: experience detail not found", domain.ErrNotFound)
	}

	slog.Info("experience detail deleted",
		slog.String("user_id", userID.String()),
		slog.String("detail_id", detailID.String()),
	)

	return nil
}

// ReorderDetails updates the sort order of detail lines for a work experience.
// The detailIDs slice determines the new order (index = sort_order).
func (s *ExperienceDetailService) ReorderDetails(ctx context.Context, userID uuid.UUID, experienceID uuid.UUID, detailIDs []uuid.UUID) ([]ExperienceDetailData, error) {
	if len(detailIDs) == 0 {
		return nil, fmt.Errorf("%w: detail_ids must not be empty", domain.ErrValidation)
	}

	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}
	pgExpID := pgtype.UUID{Bytes: experienceID, Valid: true}

	// Begin transaction for atomic reorder.
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("beginning transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	qtx := s.queries.WithTx(tx)

	// Verify the experience belongs to the user.
	if _, err := qtx.GetWorkExperienceByID(ctx, repository.GetWorkExperienceByIDParams{
		ID:     pgExpID,
		UserID: pgUserID,
	}); err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("%w: work experience not found", domain.ErrNotFound)
		}
		return nil, fmt.Errorf("verifying work experience: %w", err)
	}

	// Fetch current details to validate IDs.
	currentDetails, err := qtx.ListExperienceDetailsByExperienceID(ctx, repository.ListExperienceDetailsByExperienceIDParams{
		ExperienceID: pgExpID,
		UserID:       pgUserID,
	})
	if err != nil {
		return nil, fmt.Errorf("listing current details: %w", err)
	}

	// Build a set of current detail IDs for validation.
	currentIDSet := make(map[uuid.UUID]bool, len(currentDetails))
	for _, detail := range currentDetails {
		currentIDSet[uuidFromPgtype(detail.ID)] = true
	}

	// Validate that all provided IDs exist and belong to this experience.
	if len(detailIDs) != len(currentDetails) {
		return nil, fmt.Errorf("%w: detail_ids count does not match existing details", domain.ErrValidation)
	}

	seen := make(map[uuid.UUID]bool, len(detailIDs))
	for _, detailID := range detailIDs {
		if !currentIDSet[detailID] {
			return nil, fmt.Errorf("%w: detail %s not found", domain.ErrNotFound, detailID.String())
		}
		if seen[detailID] {
			return nil, fmt.Errorf("%w: duplicate detail ID in reorder list", domain.ErrValidation)
		}
		seen[detailID] = true
	}

	// Update sort orders.
	for idx, detailID := range detailIDs {
		pgDetailID := pgtype.UUID{Bytes: detailID, Valid: true}
		if err := qtx.UpdateExperienceDetailSortOrder(ctx, repository.UpdateExperienceDetailSortOrderParams{
			ID:        pgDetailID,
			UserID:    pgUserID,
			SortOrder: int32(idx),
		}); err != nil {
			return nil, fmt.Errorf("updating sort order for %s: %w", detailID.String(), err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("committing reorder transaction: %w", err)
	}

	slog.Info("experience details reordered",
		slog.String("user_id", userID.String()),
		slog.String("experience_id", experienceID.String()),
		slog.Int("count", len(detailIDs)),
	)

	// Return the updated list.
	return s.ListDetails(ctx, userID, experienceID)
}

// toExperienceDetailData is a helper that constructs ExperienceDetailData from
// the common fields present in every sqlc-generated experience detail row type.
func toExperienceDetailData(id, experienceID pgtype.UUID, content string, sortOrder int32, createdAt, updatedAt pgtype.Timestamptz, isVisible bool) ExperienceDetailData {
	return ExperienceDetailData{
		ID:           uuidFromPgtype(id),
		ExperienceID: uuidFromPgtype(experienceID),
		Content:      content,
		SortOrder:    int(sortOrder),
		IsVisible:    isVisible,
		CreatedAt:    createdAt.Time,
		UpdatedAt:    updatedAt.Time,
	}
}
