// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"

	"github.com/flaircv/flaircv/backend/internal/domain"
)

func TestExperienceService_ReorderExperiences_Validation(t *testing.T) {
	svc := NewExperienceService(nil, nil)

	_, err := svc.ReorderExperiences(nil, uuid.New(), []uuid.UUID{})
	assert.ErrorIs(t, err, domain.ErrValidation)
}

func TestExperienceData_StructFields(t *testing.T) {
	data := ExperienceData{
		ID:          uuid.New(),
		JobTitle:    "Senior Engineer",
		CompanyName: "Acme",
		Location:    "Remote",
		StartDate:   "2023-01",
		EndDate:     "2024-01",
		Description: "Led team",
		SortOrder:   0,
	}
	assert.Equal(t, "Senior Engineer", data.JobTitle)
	assert.Equal(t, "Acme", data.CompanyName)
	assert.Equal(t, "Remote", data.Location)
}

func TestToExperienceData_AllFields(t *testing.T) {
	id := uuid.New()
	userID := uuid.New()

	data := toExperienceData(
		pgtype.UUID{Bytes: id, Valid: true},
		pgtype.UUID{Bytes: userID, Valid: true},
		"Software Engineer", "Acme Corp",
		pgtype.Text{String: "New York", Valid: true},
		"2023-01",
		pgtype.Text{String: "2024-06", Valid: true},
		pgtype.Text{String: "Built things", Valid: true},
		int32(2),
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
	assert.Equal(t, 2, data.SortOrder)
}

func TestToExperienceData_NullOptionalFields(t *testing.T) {
	data := toExperienceData(
		pgtype.UUID{Bytes: uuid.New(), Valid: true},
		pgtype.UUID{Bytes: uuid.New(), Valid: true},
		"Engineer", "Company",
		pgtype.Text{Valid: false}, // no location
		"2020-01",
		pgtype.Text{Valid: false}, // no end date
		pgtype.Text{Valid: false}, // no description
		int32(0),
		pgtype.Timestamptz{Valid: false},
		pgtype.Timestamptz{Valid: false},
		true,
	)

	assert.Equal(t, "", data.Location)
	assert.Equal(t, "", data.EndDate)
	assert.Equal(t, "", data.Description)
}
