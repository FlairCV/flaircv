// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"

	"github.com/flaircv/flaircv/backend/internal/repository"
)

func TestSectionRowToData(t *testing.T) {
	id := uuid.New()
	now := time.Now()

	row := repository.CustomSection{
		ID:        pgtype.UUID{Bytes: id, Valid: true},
		Title:     "Languages",
		SortOrder: 2,
		IsVisible: true,
		CreatedAt: pgtype.Timestamptz{Time: now, Valid: true},
		UpdatedAt: pgtype.Timestamptz{Time: now, Valid: true},
	}

	data := sectionRowToData(row)
	assert.Equal(t, id, data.ID)
	assert.Equal(t, "Languages", data.Title)
	assert.Equal(t, 2, data.SortOrder)
	assert.True(t, data.IsVisible)
}

func TestEntryRowToData(t *testing.T) {
	id := uuid.New()
	sectionID := uuid.New()
	now := time.Now()

	row := repository.CustomSectionEntry{
		ID:          pgtype.UUID{Bytes: id, Valid: true},
		SectionID:   pgtype.UUID{Bytes: sectionID, Valid: true},
		Title:       pgtype.Text{String: "English", Valid: true},
		Subtitle:    pgtype.Text{String: "Native", Valid: true},
		Description: pgtype.Text{String: "Mother tongue", Valid: true},
		StartDate:   pgtype.Text{Valid: false},
		EndDate:     pgtype.Text{Valid: false},
		Url:         pgtype.Text{String: "https://example.com", Valid: true},
		SortOrder:   1,
		CreatedAt:   pgtype.Timestamptz{Time: now, Valid: true},
		UpdatedAt:   pgtype.Timestamptz{Time: now, Valid: true},
	}

	data := entryRowToData(row)
	assert.Equal(t, id, data.ID)
	assert.Equal(t, sectionID, data.SectionID)
	assert.Equal(t, "English", data.Title)
	assert.Equal(t, "Native", data.Subtitle)
	assert.Equal(t, "Mother tongue", data.Description)
	assert.Equal(t, "", data.StartDate)
	assert.Equal(t, "", data.EndDate)
	assert.Equal(t, "https://example.com", data.URL)
	assert.Equal(t, 1, data.SortOrder)
}

func TestOptionalStringToPgText(t *testing.T) {
	tests := []struct {
		name   string
		input  *string
		valid  bool
		strVal string
	}{
		{
			name:  "nil returns null",
			input: nil,
			valid: false,
		},
		{
			name:  "empty string returns null",
			input: strPtr(""),
			valid: false,
		},
		{
			name:   "non-empty returns valid text",
			input:  strPtr("hello"),
			valid:  true,
			strVal: "hello",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := optionalStringToPgText(tt.input)
			assert.Equal(t, tt.valid, result.Valid)
			if tt.valid {
				assert.Equal(t, tt.strVal, result.String)
			}
		})
	}
}

func TestCustomSectionWithEntries_StructFields(t *testing.T) {
	sec := CustomSectionData{
		ID:    uuid.New(),
		Title: "Publications",
	}
	entry := CustomSectionEntryData{
		ID:    uuid.New(),
		Title: "Paper A",
	}

	result := CustomSectionWithEntries{
		Section: sec,
		Entries: []CustomSectionEntryData{entry},
	}

	assert.Equal(t, "Publications", result.Section.Title)
	assert.Len(t, result.Entries, 1)
	assert.Equal(t, "Paper A", result.Entries[0].Title)
}

// strPtr is a helper to create a *string from a literal.
func strPtr(s string) *string {
	return &s
}
