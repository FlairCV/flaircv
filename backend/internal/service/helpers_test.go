// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flaircv/flaircv/backend/internal/repository"
)

func TestUuidFromPgtype(t *testing.T) {
	t.Run("valid UUID", func(t *testing.T) {
		expected := uuid.New()
		pgUUID := pgtype.UUID{Bytes: expected, Valid: true}
		result := uuidFromPgtype(pgUUID)
		assert.Equal(t, expected, result)
	})

	t.Run("invalid UUID returns Nil", func(t *testing.T) {
		pgUUID := pgtype.UUID{Valid: false}
		result := uuidFromPgtype(pgUUID)
		assert.Equal(t, uuid.Nil, result)
	})
}

func TestNumericToString(t *testing.T) {
	tests := []struct {
		name     string
		input    pgtype.Numeric
		expected string
	}{
		{
			name:     "invalid numeric returns default",
			input:    pgtype.Numeric{Valid: false},
			expected: "0.0000",
		},
		{
			name: "valid numeric",
			input: func() pgtype.Numeric {
				n := pgtype.Numeric{}
				_ = n.Scan("1.0000")
				return n
			}(),
			expected: "1.0000",
		},
		{
			name: "zero numeric",
			input: func() pgtype.Numeric {
				n := pgtype.Numeric{}
				_ = n.Scan("0")
				return n
			}(),
			expected: "0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := numericToString(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestIsDuplicateKeyError(t *testing.T) {
	t.Run("unique violation error", func(t *testing.T) {
		err := &pgconn.PgError{Code: "23505"}
		assert.True(t, isDuplicateKeyError(err))
	})

	t.Run("other pg error", func(t *testing.T) {
		err := &pgconn.PgError{Code: "23503"} // foreign key violation
		assert.False(t, isDuplicateKeyError(err))
	})

	t.Run("non-pg error", func(t *testing.T) {
		err := assert.AnError
		assert.False(t, isDuplicateKeyError(err))
	})
}

func TestToExperienceData(t *testing.T) {
	id := uuid.New()
	userID := uuid.New()
	pgID := pgtype.UUID{Bytes: id, Valid: true}
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}

	data := toExperienceData(
		pgID, pgUserID,
		"Software Engineer", "Acme Corp",
		pgtype.Text{String: "New York", Valid: true},
		"2023-01",
		pgtype.Text{String: "2024-06", Valid: true},
		pgtype.Text{String: "Built things", Valid: true},
		int32(0),
		pgtype.Timestamptz{Valid: false},
		pgtype.Timestamptz{Valid: false},
		true,
	)

	assert.Equal(t, id, data.ID)
	assert.Equal(t, "Software Engineer", data.JobTitle)
	assert.Equal(t, "Acme Corp", data.CompanyName)
	assert.Equal(t, "New York", data.Location)
	assert.Equal(t, "2023-01", data.StartDate)
	assert.Equal(t, "2024-06", data.EndDate)
	assert.Equal(t, "Built things", data.Description)
	assert.Equal(t, 0, data.SortOrder)
}

func TestToAccomplishmentData(t *testing.T) {
	t.Run("with experience ID", func(t *testing.T) {
		id := uuid.New()
		userID := uuid.New()
		expID := uuid.New()
		pgID := pgtype.UUID{Bytes: id, Valid: true}
		pgUserID := pgtype.UUID{Bytes: userID, Valid: true}
		pgExpID := pgtype.UUID{Bytes: expID, Valid: true}

		data := toAccomplishmentData(
			pgID, pgUserID, pgExpID,
			"Built CI/CD pipeline",
			pgtype.Text{String: "Reduced deploy time 40%", Valid: true},
			pgtype.Text{String: "technical", Valid: true},
			[]string{"devops", "automation"},
			int32(1),
			pgtype.Timestamptz{Valid: false},
			pgtype.Timestamptz{Valid: false},
			true,
		)

		assert.Equal(t, id, data.ID)
		require.NotNil(t, data.ExperienceID)
		assert.Equal(t, expID, *data.ExperienceID)
		assert.Equal(t, "Built CI/CD pipeline", data.Description)
		assert.Equal(t, "Reduced deploy time 40%", data.Impact)
		assert.Equal(t, "technical", data.Category)
		assert.Equal(t, []string{"devops", "automation"}, data.Tags)
		assert.Equal(t, 1, data.SortOrder)
	})

	t.Run("without experience ID", func(t *testing.T) {
		data := toAccomplishmentData(
			pgtype.UUID{Bytes: uuid.New(), Valid: true},
			pgtype.UUID{Bytes: uuid.New(), Valid: true},
			pgtype.UUID{Valid: false}, // no experience
			"Generic accomplishment",
			pgtype.Text{Valid: false},
			pgtype.Text{Valid: false},
			nil,
			int32(0),
			pgtype.Timestamptz{Valid: false},
			pgtype.Timestamptz{Valid: false},
			true,
		)

		assert.Nil(t, data.ExperienceID)
	})
}

func TestSkillRowToData(t *testing.T) {
	t.Run("full skill with proficiency and years", func(t *testing.T) {
		id := uuid.New()
		row := repository.Skill{
			ID:              pgtype.UUID{Bytes: id, Valid: true},
			UserID:          pgtype.UUID{Bytes: uuid.New(), Valid: true},
			Name:            "Go",
			Category:        "technical",
			Proficiency:     pgtype.Text{String: "expert", Valid: true},
			YearsExperience: pgtype.Int4{Int32: 5, Valid: true},
			CreatedAt:       pgtype.Timestamptz{Valid: false},
		}
		data := skillRowToData(row)
		assert.Equal(t, id, data.ID)
		assert.Equal(t, "Go", data.Name)
		assert.Equal(t, "technical", data.Category)
		assert.Equal(t, "expert", data.Proficiency)
		require.NotNil(t, data.YearsExperience)
		assert.Equal(t, 5, *data.YearsExperience)
	})

	t.Run("skill without optional fields", func(t *testing.T) {
		id := uuid.New()
		row := repository.Skill{
			ID:              pgtype.UUID{Bytes: id, Valid: true},
			UserID:          pgtype.UUID{Bytes: uuid.New(), Valid: true},
			Name:            "Leadership",
			Category:        "soft",
			Proficiency:     pgtype.Text{Valid: false},
			YearsExperience: pgtype.Int4{Valid: false},
			CreatedAt:       pgtype.Timestamptz{Valid: false},
		}
		data := skillRowToData(row)
		assert.Equal(t, id, data.ID)
		assert.Equal(t, "Leadership", data.Name)
		assert.Equal(t, "soft", data.Category)
		assert.Equal(t, "", data.Proficiency)
		assert.Nil(t, data.YearsExperience)
	})
}

func TestEducationRowToData(t *testing.T) {
	id := uuid.New()
	data := educationRowToData(
		pgtype.UUID{Bytes: id, Valid: true},
		"MIT",
		pgtype.Text{String: "BSc", Valid: true},
		pgtype.Text{String: "Computer Science", Valid: true},
		pgtype.Text{String: "2019-09", Valid: true},
		pgtype.Text{String: "2023-06", Valid: true},
		pgtype.Text{String: "3.9", Valid: true},
		pgtype.Text{String: "Focused on AI", Valid: true},
		false,
		int32(0),
		pgtype.Timestamptz{Valid: false},
		pgtype.Timestamptz{Valid: false},
		true,
	)

	assert.Equal(t, id, data.ID)
	assert.Equal(t, "MIT", data.Institution)
	assert.Equal(t, "BSc", data.Degree)
	assert.Equal(t, "Computer Science", data.FieldOfStudy)
	assert.Equal(t, "2019-09", data.StartDate)
	assert.Equal(t, "2023-06", data.EndDate)
	assert.Equal(t, "3.9", data.GPA)
	assert.Equal(t, "Focused on AI", data.Description)
	assert.False(t, data.IsCertification)
}

func TestEducationRowToData_Certification(t *testing.T) {
	data := educationRowToData(
		pgtype.UUID{Bytes: uuid.New(), Valid: true},
		"AWS",
		pgtype.Text{String: "Solutions Architect", Valid: true},
		pgtype.Text{Valid: false},
		pgtype.Text{Valid: false},
		pgtype.Text{Valid: false},
		pgtype.Text{Valid: false},
		pgtype.Text{Valid: false},
		true,
		int32(1),
		pgtype.Timestamptz{Valid: false},
		pgtype.Timestamptz{Valid: false},
		true,
	)

	assert.True(t, data.IsCertification)
	assert.Equal(t, 1, data.SortOrder)
}
