// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"

	"github.com/flaircv/flaircv/backend/internal/domain"
	"github.com/flaircv/flaircv/backend/internal/repository"
)

func TestJobApplicationService_CreateJobApplication_Validation(t *testing.T) {
	svc := NewJobApplicationService(nil)

	t.Run("no URL and no description returns validation error", func(t *testing.T) {
		_, err := svc.CreateJobApplication(context.Background(), uuid.New(), CreateJobApplicationInput{})
		assert.True(t, errors.Is(err, domain.ErrValidation))
	})

	t.Run("empty URL and empty description returns validation error", func(t *testing.T) {
		empty := ""
		_, err := svc.CreateJobApplication(context.Background(), uuid.New(), CreateJobApplicationInput{
			JobURL:         &empty,
			JobDescription: &empty,
		})
		assert.True(t, errors.Is(err, domain.ErrValidation))
	})
}

func TestFieldsToData(t *testing.T) {
	id := uuid.New()
	now := time.Now()

	f := jobApplicationFields{
		ID:                 pgtype.UUID{Bytes: id, Valid: true},
		JobUrl:             pgtype.Text{String: "https://example.com/job", Valid: true},
		JobTitle:           pgtype.Text{String: "Software Engineer", Valid: true},
		CompanyName:        pgtype.Text{String: "Acme Corp", Valid: true},
		Location:           pgtype.Text{String: "Remote", Valid: true},
		JobDescription:     pgtype.Text{String: "Build things", Valid: true},
		FetchStatus:        "fetched",
		FetchError:         pgtype.Text{Valid: false},
		Status:             "pending",
		GenerationStep:     "none",
		CoverLetterContent: pgtype.Text{Valid: false},
		CreatedAt:          pgtype.Timestamptz{Time: now, Valid: true},
		UpdatedAt:          pgtype.Timestamptz{Time: now, Valid: true},
	}

	data := fieldsToData(f)

	assert.Equal(t, id, data.ID)
	assert.Equal(t, "https://example.com/job", data.JobURL)
	assert.Equal(t, "Software Engineer", data.JobTitle)
	assert.Equal(t, "Acme Corp", data.CompanyName)
	assert.Equal(t, "Remote", data.Location)
	assert.Equal(t, "Build things", data.JobDescription)
	assert.Equal(t, "fetched", data.FetchStatus)
	assert.Equal(t, "", data.FetchError)
	assert.Equal(t, "pending", data.Status)
	assert.Equal(t, "none", data.GenerationStep)
	assert.False(t, data.HasCoverLetter)
}

func TestFieldsToData_WithCoverLetter(t *testing.T) {
	f := jobApplicationFields{
		ID:                 pgtype.UUID{Bytes: uuid.New(), Valid: true},
		CoverLetterContent: pgtype.Text{String: "Dear hiring manager...", Valid: true},
		FetchStatus:        "none",
		Status:             "applied",
		GenerationStep:     "complete",
	}

	data := fieldsToData(f)
	assert.True(t, data.HasCoverLetter)
}

func TestListRowToData(t *testing.T) {
	id := uuid.New()
	row := repository.JobApplication{
		ID:                 pgtype.UUID{Bytes: id, Valid: true},
		JobTitle:           pgtype.Text{String: "Engineer", Valid: true},
		CompanyName:        pgtype.Text{String: "Corp", Valid: true},
		FetchStatus:        "none",
		Status:             "draft",
		GenerationStep:     "none",
		CoverLetterContent: pgtype.Text{Valid: false},
	}

	data := listRowToData(row)
	assert.Equal(t, id, data.ID)
	assert.Equal(t, "Engineer", data.JobTitle)
}

func TestCreateRowToData(t *testing.T) {
	row := repository.JobApplication{
		ID:             pgtype.UUID{Bytes: uuid.New(), Valid: true},
		FetchStatus:    "fetched",
		Status:         "pending",
		GenerationStep: "none",
	}
	data := createRowToData(row)
	assert.Equal(t, "fetched", data.FetchStatus)
}

func TestJobApplicationData_StructFields(t *testing.T) {
	data := JobApplicationData{
		ID:             uuid.New(),
		JobURL:         "https://example.com",
		JobTitle:       "SWE",
		CompanyName:    "Acme",
		Location:       "NYC",
		JobDescription: "Build stuff",
		FetchStatus:    "fetched",
		FetchError:     "",
		Status:         "pending",
		GenerationStep: "none",
		HasCoverLetter: false,
	}
	assert.Equal(t, "SWE", data.JobTitle)
	assert.Equal(t, "Acme", data.CompanyName)
	assert.False(t, data.HasCoverLetter)
}
