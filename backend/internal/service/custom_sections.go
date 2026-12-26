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

// ---------------------------------------------------------------------------
// Data types
// ---------------------------------------------------------------------------

// CustomSectionData holds the service-layer representation of a custom section.
type CustomSectionData struct {
	ID        uuid.UUID
	Title     string
	SortOrder int
	IsVisible bool
	CreatedAt time.Time
	UpdatedAt time.Time
}

// CustomSectionEntryData holds the service-layer representation of a custom section entry.
type CustomSectionEntryData struct {
	ID          uuid.UUID
	SectionID   uuid.UUID
	Title       string
	Subtitle    string
	Description string
	StartDate   string
	EndDate     string
	URL         string
	SortOrder   int
	// IsVisible is false when the user has hidden this entry from generated CVs.
	IsVisible bool
	CreatedAt time.Time
	UpdatedAt time.Time
}

// ---------------------------------------------------------------------------
// Input types
// ---------------------------------------------------------------------------

// CreateCustomSectionInput is the input for creating a custom section.
type CreateCustomSectionInput struct {
	Title     string
	IsVisible *bool // defaults to true if nil
}

// UpdateCustomSectionInput is the input for updating a custom section.
type UpdateCustomSectionInput struct {
	Title     *string
	IsVisible *bool
}

// CreateCustomSectionEntryInput is the input for creating a custom section entry.
type CreateCustomSectionEntryInput struct {
	Title       *string
	Subtitle    *string
	Description *string
	StartDate   *string
	EndDate     *string
	URL         *string
}

// UpdateCustomSectionEntryInput is the input for updating a custom section entry.
// nil = no change, pointer-to-empty-string = clear.
type UpdateCustomSectionEntryInput struct {
	Title       **string
	Subtitle    **string
	Description **string
	StartDate   **string
	EndDate     **string
	URL         **string
	IsVisible   *bool // nil=no change; false hides the entry from generated CVs
}

// ---------------------------------------------------------------------------
// Service
// ---------------------------------------------------------------------------

// CustomSectionService handles CRUD for custom sections and their entries.
type CustomSectionService struct {
	queries *repository.Queries
}

// NewCustomSectionService creates a new custom section service.
func NewCustomSectionService(queries *repository.Queries) *CustomSectionService {
	return &CustomSectionService{queries: queries}
}

// ---------------------------------------------------------------------------
// Sections CRUD
// ---------------------------------------------------------------------------

// ListSections returns all custom sections for a user.
func (s *CustomSectionService) ListSections(ctx context.Context, userID uuid.UUID) ([]CustomSectionData, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}
	rows, err := s.queries.ListCustomSectionsByUserID(ctx, pgUserID)
	if err != nil {
		return nil, fmt.Errorf("listing custom sections: %w", err)
	}
	result := make([]CustomSectionData, len(rows))
	for i, r := range rows {
		result[i] = sectionRowToData(r)
	}
	return result, nil
}

// GetSection returns a custom section by ID.
func (s *CustomSectionService) GetSection(ctx context.Context, userID uuid.UUID, sectionID uuid.UUID) (*CustomSectionData, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}
	pgSectionID := pgtype.UUID{Bytes: sectionID, Valid: true}
	row, err := s.queries.GetCustomSectionByID(ctx, repository.GetCustomSectionByIDParams{
		ID:     pgSectionID,
		UserID: pgUserID,
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("%w: custom section not found", domain.ErrNotFound)
		}
		return nil, fmt.Errorf("getting custom section: %w", err)
	}
	data := sectionRowToData(row)
	return &data, nil
}

// CreateSection creates a new custom section.
func (s *CustomSectionService) CreateSection(ctx context.Context, userID uuid.UUID, input CreateCustomSectionInput) (*CustomSectionData, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}

	maxSort, err := s.queries.GetMaxCustomSectionSortOrder(ctx, pgUserID)
	if err != nil {
		return nil, fmt.Errorf("getting max sort order: %w", err)
	}

	isVisible := true
	if input.IsVisible != nil {
		isVisible = *input.IsVisible
	}

	row, err := s.queries.CreateCustomSection(ctx, repository.CreateCustomSectionParams{
		UserID:    pgUserID,
		Title:     input.Title,
		SortOrder: maxSort + 1,
		IsVisible: isVisible,
	})
	if err != nil {
		return nil, fmt.Errorf("creating custom section: %w", err)
	}

	slog.Info("custom section created",
		slog.String("user_id", userID.String()),
		slog.String("section_id", uuid.UUID(row.ID.Bytes).String()),
	)
	data := sectionRowToData(row)
	return &data, nil
}

// UpdateSection updates a custom section.
func (s *CustomSectionService) UpdateSection(ctx context.Context, userID uuid.UUID, sectionID uuid.UUID, input UpdateCustomSectionInput) (*CustomSectionData, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}
	pgSectionID := pgtype.UUID{Bytes: sectionID, Valid: true}

	// Fetch current row.
	current, err := s.queries.GetCustomSectionByID(ctx, repository.GetCustomSectionByIDParams{
		ID:     pgSectionID,
		UserID: pgUserID,
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("%w: custom section not found", domain.ErrNotFound)
		}
		return nil, fmt.Errorf("getting custom section: %w", err)
	}

	title := current.Title
	if input.Title != nil {
		title = *input.Title
	}
	isVisible := current.IsVisible
	if input.IsVisible != nil {
		isVisible = *input.IsVisible
	}

	row, err := s.queries.UpdateCustomSection(ctx, repository.UpdateCustomSectionParams{
		ID:        pgSectionID,
		UserID:    pgUserID,
		Title:     title,
		IsVisible: isVisible,
	})
	if err != nil {
		return nil, fmt.Errorf("updating custom section: %w", err)
	}

	slog.Info("custom section updated",
		slog.String("user_id", userID.String()),
		slog.String("section_id", sectionID.String()),
	)
	data := sectionRowToData(row)
	return &data, nil
}

// DeleteSection deletes a custom section (cascade deletes entries).
func (s *CustomSectionService) DeleteSection(ctx context.Context, userID uuid.UUID, sectionID uuid.UUID) error {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}
	pgSectionID := pgtype.UUID{Bytes: sectionID, Valid: true}

	affected, err := s.queries.DeleteCustomSection(ctx, repository.DeleteCustomSectionParams{
		ID:     pgSectionID,
		UserID: pgUserID,
	})
	if err != nil {
		return fmt.Errorf("deleting custom section: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("%w: custom section not found", domain.ErrNotFound)
	}

	slog.Info("custom section deleted",
		slog.String("user_id", userID.String()),
		slog.String("section_id", sectionID.String()),
	)
	return nil
}

// BulkDeleteSections deletes multiple custom sections.
func (s *CustomSectionService) BulkDeleteSections(ctx context.Context, userID uuid.UUID, ids []uuid.UUID) (int64, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}
	pgIDs := make([]pgtype.UUID, len(ids))
	for i, id := range ids {
		pgIDs[i] = pgtype.UUID{Bytes: id, Valid: true}
	}
	affected, err := s.queries.BulkDeleteCustomSections(ctx, repository.BulkDeleteCustomSectionsParams{
		Ids:    pgIDs,
		UserID: pgUserID,
	})
	if err != nil {
		return 0, fmt.Errorf("bulk deleting custom sections: %w", err)
	}

	slog.Info("custom sections bulk deleted",
		slog.String("user_id", userID.String()),
		slog.Int64("deleted", affected),
	)
	return affected, nil
}

// ---------------------------------------------------------------------------
// Entries CRUD
// ---------------------------------------------------------------------------

// ListEntries returns all entries for a custom section.
func (s *CustomSectionService) ListEntries(ctx context.Context, userID uuid.UUID, sectionID uuid.UUID) ([]CustomSectionEntryData, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}
	pgSectionID := pgtype.UUID{Bytes: sectionID, Valid: true}

	rows, err := s.queries.ListCustomSectionEntriesBySectionID(ctx, repository.ListCustomSectionEntriesBySectionIDParams{
		SectionID: pgSectionID,
		UserID:    pgUserID,
	})
	if err != nil {
		return nil, fmt.Errorf("listing custom section entries: %w", err)
	}
	result := make([]CustomSectionEntryData, len(rows))
	for i, r := range rows {
		result[i] = entryRowToData(r)
	}
	return result, nil
}

// GetEntry returns a custom section entry by ID.
func (s *CustomSectionService) GetEntry(ctx context.Context, userID uuid.UUID, entryID uuid.UUID) (*CustomSectionEntryData, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}
	pgEntryID := pgtype.UUID{Bytes: entryID, Valid: true}

	row, err := s.queries.GetCustomSectionEntryByID(ctx, repository.GetCustomSectionEntryByIDParams{
		ID:     pgEntryID,
		UserID: pgUserID,
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("%w: custom section entry not found", domain.ErrNotFound)
		}
		return nil, fmt.Errorf("getting custom section entry: %w", err)
	}
	data := entryRowToData(row)
	return &data, nil
}

// CreateEntry creates a new entry in a custom section.
func (s *CustomSectionService) CreateEntry(ctx context.Context, userID uuid.UUID, sectionID uuid.UUID, input CreateCustomSectionEntryInput) (*CustomSectionEntryData, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}
	pgSectionID := pgtype.UUID{Bytes: sectionID, Valid: true}

	// Verify the section exists and belongs to the user.
	_, err := s.queries.GetCustomSectionByID(ctx, repository.GetCustomSectionByIDParams{
		ID:     pgSectionID,
		UserID: pgUserID,
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("%w: custom section not found", domain.ErrNotFound)
		}
		return nil, fmt.Errorf("getting custom section: %w", err)
	}

	maxSort, err := s.queries.GetMaxCustomSectionEntrySortOrder(ctx, repository.GetMaxCustomSectionEntrySortOrderParams{
		SectionID: pgSectionID,
		UserID:    pgUserID,
	})
	if err != nil {
		return nil, fmt.Errorf("getting max entry sort order: %w", err)
	}

	row, err := s.queries.CreateCustomSectionEntry(ctx, repository.CreateCustomSectionEntryParams{
		SectionID:   pgSectionID,
		UserID:      pgUserID,
		Title:       optionalStringToPgText(input.Title),
		Subtitle:    optionalStringToPgText(input.Subtitle),
		Description: optionalStringToPgText(input.Description),
		StartDate:   optionalStringToPgText(input.StartDate),
		EndDate:     optionalStringToPgText(input.EndDate),
		Url:         optionalStringToPgText(input.URL),
		SortOrder:   maxSort + 1,
	})
	if err != nil {
		return nil, fmt.Errorf("creating custom section entry: %w", err)
	}

	slog.Info("custom section entry created",
		slog.String("user_id", userID.String()),
		slog.String("section_id", sectionID.String()),
		slog.String("entry_id", uuid.UUID(row.ID.Bytes).String()),
	)
	data := entryRowToData(row)
	return &data, nil
}

// UpdateEntry updates a custom section entry.
func (s *CustomSectionService) UpdateEntry(ctx context.Context, userID uuid.UUID, entryID uuid.UUID, input UpdateCustomSectionEntryInput) (*CustomSectionEntryData, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}
	pgEntryID := pgtype.UUID{Bytes: entryID, Valid: true}

	// Fetch current.
	current, err := s.queries.GetCustomSectionEntryByID(ctx, repository.GetCustomSectionEntryByIDParams{
		ID:     pgEntryID,
		UserID: pgUserID,
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("%w: custom section entry not found", domain.ErrNotFound)
		}
		return nil, fmt.Errorf("getting custom section entry: %w", err)
	}

	// Merge fields using double-pointer pattern.
	title := current.Title
	if input.Title != nil {
		if *input.Title == nil {
			title = pgtype.Text{Valid: false}
		} else {
			title = pgtype.Text{String: **input.Title, Valid: **input.Title != ""}
		}
	}
	subtitle := current.Subtitle
	if input.Subtitle != nil {
		if *input.Subtitle == nil {
			subtitle = pgtype.Text{Valid: false}
		} else {
			subtitle = pgtype.Text{String: **input.Subtitle, Valid: **input.Subtitle != ""}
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
	url := current.Url
	if input.URL != nil {
		if *input.URL == nil {
			url = pgtype.Text{Valid: false}
		} else {
			url = pgtype.Text{String: **input.URL, Valid: **input.URL != ""}
		}
	}

	row, err := s.queries.UpdateCustomSectionEntry(ctx, repository.UpdateCustomSectionEntryParams{
		ID:          pgEntryID,
		UserID:      pgUserID,
		Title:       title,
		Subtitle:    subtitle,
		Description: description,
		StartDate:   startDate,
		EndDate:     endDate,
		Url:         url,
	})
	if err != nil {
		return nil, fmt.Errorf("updating custom section entry: %w", err)
	}

	if input.IsVisible != nil && *input.IsVisible != row.IsVisible {
		row, err = s.queries.SetCustomSectionEntryVisibility(ctx, repository.SetCustomSectionEntryVisibilityParams{
			ID:        pgEntryID,
			UserID:    pgUserID,
			IsVisible: *input.IsVisible,
		})
		if err != nil {
			if err == pgx.ErrNoRows {
				return nil, fmt.Errorf("%w: custom section entry not found", domain.ErrNotFound)
			}
			return nil, fmt.Errorf("updating custom section entry visibility: %w", err)
		}
	}

	slog.Info("custom section entry updated",
		slog.String("user_id", userID.String()),
		slog.String("entry_id", entryID.String()),
	)
	data := entryRowToData(row)
	return &data, nil
}

// DeleteEntry deletes a custom section entry.
func (s *CustomSectionService) DeleteEntry(ctx context.Context, userID uuid.UUID, entryID uuid.UUID) error {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}
	pgEntryID := pgtype.UUID{Bytes: entryID, Valid: true}

	affected, err := s.queries.DeleteCustomSectionEntry(ctx, repository.DeleteCustomSectionEntryParams{
		ID:     pgEntryID,
		UserID: pgUserID,
	})
	if err != nil {
		return fmt.Errorf("deleting custom section entry: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("%w: custom section entry not found", domain.ErrNotFound)
	}

	slog.Info("custom section entry deleted",
		slog.String("user_id", userID.String()),
		slog.String("entry_id", entryID.String()),
	)
	return nil
}

// BulkDeleteEntries deletes multiple custom section entries.
func (s *CustomSectionService) BulkDeleteEntries(ctx context.Context, userID uuid.UUID, ids []uuid.UUID) (int64, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}
	pgIDs := make([]pgtype.UUID, len(ids))
	for i, id := range ids {
		pgIDs[i] = pgtype.UUID{Bytes: id, Valid: true}
	}
	affected, err := s.queries.BulkDeleteCustomSectionEntries(ctx, repository.BulkDeleteCustomSectionEntriesParams{
		Ids:    pgIDs,
		UserID: pgUserID,
	})
	if err != nil {
		return 0, fmt.Errorf("bulk deleting custom section entries: %w", err)
	}

	slog.Info("custom section entries bulk deleted",
		slog.String("user_id", userID.String()),
		slog.Int64("deleted", affected),
	)
	return affected, nil
}

// ---------------------------------------------------------------------------
// Visible sections with entries (for CV assembly)
// ---------------------------------------------------------------------------

// CustomSectionWithEntries holds a section and its entries for CV assembly.
type CustomSectionWithEntries struct {
	Section CustomSectionData
	Entries []CustomSectionEntryData
}

// ListVisibleSectionsWithEntries returns the custom sections and entries that
// may appear in a generated CV: hidden sections and hidden entries are left
// out, and so is any section left without entries (it would print as a bare
// heading).
func (s *CustomSectionService) ListVisibleSectionsWithEntries(ctx context.Context, userID uuid.UUID) ([]CustomSectionWithEntries, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}

	sections, err := s.queries.ListVisibleCustomSectionsByUserID(ctx, pgUserID)
	if err != nil {
		return nil, fmt.Errorf("listing visible custom sections: %w", err)
	}
	if len(sections) == 0 {
		return nil, nil
	}

	entries, err := s.queries.ListEntriesForVisibleSections(ctx, pgUserID)
	if err != nil {
		return nil, fmt.Errorf("listing entries for visible sections: %w", err)
	}

	// Group entries by section ID.
	entryMap := make(map[uuid.UUID][]CustomSectionEntryData)
	for _, e := range entries {
		sID := uuid.UUID(e.SectionID.Bytes)
		entryMap[sID] = append(entryMap[sID], entryRowToData(e))
	}

	result := make([]CustomSectionWithEntries, 0, len(sections))
	for _, sec := range sections {
		sID := uuid.UUID(sec.ID.Bytes)
		if len(entryMap[sID]) == 0 {
			continue
		}
		result = append(result, CustomSectionWithEntries{
			Section: sectionRowToData(sec),
			Entries: entryMap[sID],
		})
	}
	return result, nil
}

// ListAllSectionsWithEntries returns every custom section with every entry,
// hidden ones included, in display order. Used by the CV preview, which shows
// the whole profile and labels hidden items.
func (s *CustomSectionService) ListAllSectionsWithEntries(ctx context.Context, userID uuid.UUID) ([]CustomSectionWithEntries, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}

	sections, err := s.queries.ListCustomSectionsByUserID(ctx, pgUserID)
	if err != nil {
		return nil, fmt.Errorf("listing custom sections: %w", err)
	}
	if len(sections) == 0 {
		return nil, nil
	}

	entries, err := s.queries.ListAllCustomSectionEntriesByUserID(ctx, pgUserID)
	if err != nil {
		return nil, fmt.Errorf("listing custom section entries: %w", err)
	}

	entryMap := make(map[uuid.UUID][]CustomSectionEntryData)
	for _, e := range entries {
		sID := uuid.UUID(e.SectionID.Bytes)
		entryMap[sID] = append(entryMap[sID], entryRowToData(e))
	}

	result := make([]CustomSectionWithEntries, len(sections))
	for i, sec := range sections {
		sID := uuid.UUID(sec.ID.Bytes)
		result[i] = CustomSectionWithEntries{
			Section: sectionRowToData(sec),
			Entries: entryMap[sID],
		}
	}
	return result, nil
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func sectionRowToData(r repository.CustomSection) CustomSectionData {
	return CustomSectionData{
		ID:        uuid.UUID(r.ID.Bytes),
		Title:     r.Title,
		SortOrder: int(r.SortOrder),
		IsVisible: r.IsVisible,
		CreatedAt: r.CreatedAt.Time,
		UpdatedAt: r.UpdatedAt.Time,
	}
}

func entryRowToData(r repository.CustomSectionEntry) CustomSectionEntryData {
	return CustomSectionEntryData{
		ID:          uuid.UUID(r.ID.Bytes),
		SectionID:   uuid.UUID(r.SectionID.Bytes),
		Title:       r.Title.String,
		Subtitle:    r.Subtitle.String,
		Description: r.Description.String,
		StartDate:   r.StartDate.String,
		EndDate:     r.EndDate.String,
		URL:         r.Url.String,
		SortOrder:   int(r.SortOrder),
		IsVisible:   r.IsVisible,
		CreatedAt:   r.CreatedAt.Time,
		UpdatedAt:   r.UpdatedAt.Time,
	}
}

// optionalStringToPgText converts a *string to pgtype.Text.
// nil -> NULL, empty string -> NULL, non-empty -> valid text.
func optionalStringToPgText(s *string) pgtype.Text {
	if s == nil || *s == "" {
		return pgtype.Text{Valid: false}
	}
	return pgtype.Text{String: *s, Valid: true}
}
