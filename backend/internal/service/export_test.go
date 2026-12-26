// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"encoding/csv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExportUUID(t *testing.T) {
	t.Run("valid UUID", func(t *testing.T) {
		id := uuid.New()
		pgUUID := pgtype.UUID{Bytes: id, Valid: true}
		assert.Equal(t, id.String(), exportUUID(pgUUID))
	})

	t.Run("invalid UUID", func(t *testing.T) {
		pgUUID := pgtype.UUID{Valid: false}
		assert.Equal(t, "", exportUUID(pgUUID))
	})
}

func TestFormatTimestamptz(t *testing.T) {
	t.Run("valid timestamp", func(t *testing.T) {
		ts := pgtype.Timestamptz{Time: time.Date(2025, 6, 15, 10, 30, 0, 0, time.UTC), Valid: true}
		result := formatTimestamptz(ts)
		assert.Equal(t, "2025-06-15T10:30:00Z", result)
	})

	t.Run("invalid timestamp", func(t *testing.T) {
		ts := pgtype.Timestamptz{Valid: false}
		assert.Equal(t, "", formatTimestamptz(ts))
	})
}

func TestExportService_AccomplishmentsToCSV(t *testing.T) {
	svc := &ExportService{}

	accomplishments := []ExportAccomplishment{
		{
			ID:           "acc-1",
			ExperienceID: "exp-1",
			Description:  "Built CI/CD pipeline",
			Impact:       "Reduced deploy time 40%",
			Category:     "technical",
			Tags:         []string{"devops", "automation"},
			SortOrder:    0,
			CreatedAt:    "2025-01-01T00:00:00Z",
		},
		{
			ID:          "acc-2",
			Description: "Led team of 5",
			Category:    "leadership",
			SortOrder:   1,
			CreatedAt:   "2025-02-01T00:00:00Z",
		},
	}

	csvBytes, err := svc.accomplishmentsToCSV(accomplishments)
	require.NoError(t, err)

	// Parse the CSV.
	reader := csv.NewReader(strings.NewReader(string(csvBytes)))
	records, err := reader.ReadAll()
	require.NoError(t, err)

	// Header + 2 data rows.
	assert.Len(t, records, 3)
	assert.Equal(t, "id", records[0][0])
	assert.Equal(t, "acc-1", records[1][0])
	assert.Equal(t, "Built CI/CD pipeline", records[1][2])
	assert.Equal(t, "acc-2", records[2][0])
}

func TestExportService_SkillsToCSV(t *testing.T) {
	svc := &ExportService{}

	years5 := 5
	skills := []ExportSkill{
		{
			ID:              "skill-1",
			Name:            "Go",
			Category:        "technical",
			Proficiency:     "expert",
			YearsExperience: &years5,
			CreatedAt:       "2025-01-01T00:00:00Z",
		},
		{
			ID:        "skill-2",
			Name:      "Leadership",
			Category:  "soft",
			CreatedAt: "2025-02-01T00:00:00Z",
		},
	}

	csvBytes, err := svc.skillsToCSV(skills)
	require.NoError(t, err)

	reader := csv.NewReader(strings.NewReader(string(csvBytes)))
	records, err := reader.ReadAll()
	require.NoError(t, err)

	assert.Len(t, records, 3)
	assert.Equal(t, "name", records[0][1])
	assert.Equal(t, "Go", records[1][1])
	assert.Equal(t, "expert", records[1][3])
	assert.Equal(t, "5", records[1][4])
	assert.Equal(t, "Leadership", records[2][1])
	assert.Equal(t, "", records[2][4]) // no years experience
}

func TestExportService_EmptyCSV(t *testing.T) {
	svc := &ExportService{}

	csvBytes, err := svc.accomplishmentsToCSV(nil)
	require.NoError(t, err)

	reader := csv.NewReader(strings.NewReader(string(csvBytes)))
	records, err := reader.ReadAll()
	require.NoError(t, err)

	// Just the header.
	assert.Len(t, records, 1)
}

func TestExportData_StructFields(t *testing.T) {
	data := ExportData{
		ExportedAt: time.Now(),
		Profile: &ExportProfile{
			Email: "test@example.com",
			Name:  "John",
		},
	}
	assert.Equal(t, "test@example.com", data.Profile.Email)
	assert.NotNil(t, data.Profile)
}
