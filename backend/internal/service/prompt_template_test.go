// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flaircv/flaircv/backend/internal/domain"
	"github.com/flaircv/flaircv/backend/internal/repository"
	"github.com/flaircv/flaircv/backend/internal/service/testutil"
)

func TestNewPromptTemplateService(t *testing.T) {
	mock := &testutil.MockAuditLogger{}
	svc := NewPromptTemplateService(nil, mock)
	assert.NotNil(t, svc)
}

func TestCreateCustomTemplate_Validation(t *testing.T) {
	mock := &testutil.MockAuditLogger{}
	svc := NewPromptTemplateService(nil, mock)

	tests := []struct {
		name  string
		input CreateCustomTemplateInput
	}{
		{
			name: "invalid pipeline step",
			input: CreateCustomTemplateInput{
				PipelineStep: "invalid_step",
				Name:         "My Template",
				PromptBody:   "Some body",
			},
		},
		{
			name: "empty pipeline step",
			input: CreateCustomTemplateInput{
				PipelineStep: "",
				Name:         "My Template",
				PromptBody:   "Some body",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := svc.CreateCustomTemplate(context.Background(), uuid.New(), tt.input)
			assert.Nil(t, result)
			assert.ErrorIs(t, err, domain.ErrValidation)
		})
	}
}

func TestSetActiveTemplate_Validation(t *testing.T) {
	mock := &testutil.MockAuditLogger{}
	svc := NewPromptTemplateService(nil, mock)

	tests := []struct {
		name  string
		input SetActiveTemplateInput
	}{
		{
			name:  "invalid pipeline step",
			input: SetActiveTemplateInput{PipelineStep: "bogus_step"},
		},
		{
			name:  "empty pipeline step",
			input: SetActiveTemplateInput{PipelineStep: ""},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := svc.SetActiveTemplate(context.Background(), uuid.New(), tt.input)
			assert.Nil(t, result)
			assert.ErrorIs(t, err, domain.ErrValidation)
		})
	}
}

func TestPlatformRowToData(t *testing.T) {
	now := time.Now().Truncate(time.Microsecond)
	id := uuid.New()

	t.Run("all fields set", func(t *testing.T) {
		row := repository.ListPlatformTemplatesRow{
			ID:           pgtype.UUID{Bytes: id, Valid: true},
			PipelineStep: "parse_job",
			Name:         "Default Parser",
			Description:  pgtype.Text{String: "Parses job descriptions", Valid: true},
			ModelHint:    pgtype.Text{String: "gpt-4o", Valid: true},
			Version:      3,
			IsActive:     true,
			CreatedAt:    pgtype.Timestamptz{Time: now, Valid: true},
			UpdatedAt:    pgtype.Timestamptz{Time: now, Valid: true},
		}

		data := platformRowToData(row)
		assert.Equal(t, id, data.ID)
		assert.Equal(t, "parse_job", data.PipelineStep)
		assert.Equal(t, "Default Parser", data.Name)
		assert.Equal(t, "Parses job descriptions", data.Description)
		assert.Equal(t, "gpt-4o", data.ModelHint)
		assert.Equal(t, 3, data.Version)
		assert.True(t, data.IsActive)
		assert.Equal(t, now, data.CreatedAt)
		assert.Equal(t, now, data.UpdatedAt)
	})

	t.Run("optional fields null", func(t *testing.T) {
		row := repository.ListPlatformTemplatesRow{
			ID:           pgtype.UUID{Bytes: id, Valid: true},
			PipelineStep: "cover_letter",
			Name:         "Generator",
			Description:  pgtype.Text{Valid: false},
			ModelHint:    pgtype.Text{Valid: false},
			Version:      1,
			IsActive:     false,
		}

		data := platformRowToData(row)
		assert.Equal(t, "", data.Description)
		assert.Equal(t, "", data.ModelHint)
		assert.False(t, data.IsActive)
	})
}

func TestCustomRowToData(t *testing.T) {
	now := time.Now().Truncate(time.Microsecond)
	id := uuid.New()

	row := repository.ListUserTemplatesRow{
		ID:           pgtype.UUID{Bytes: id, Valid: true},
		PipelineStep: "cover_letter",
		Name:         "My Cover Letter Template",
		Description:  pgtype.Text{String: "Custom cover letter", Valid: true},
		PromptBody:   "Write a cover letter for {job}",
		ModelHint:    pgtype.Text{String: "claude-3", Valid: true},
		Version:      2,
		IsActive:     true,
		CreatedAt:    pgtype.Timestamptz{Time: now, Valid: true},
		UpdatedAt:    pgtype.Timestamptz{Time: now, Valid: true},
	}

	data := customRowToData(row)
	assert.Equal(t, id, data.ID)
	assert.Equal(t, "cover_letter", data.PipelineStep)
	assert.Equal(t, "My Cover Letter Template", data.Name)
	assert.Equal(t, "Custom cover letter", data.Description)
	assert.Equal(t, "Write a cover letter for {job}", data.PromptBody)
	assert.Equal(t, "claude-3", data.ModelHint)
	assert.Equal(t, 2, data.Version)
	assert.True(t, data.IsActive)
}

func TestFullRowToCustomData(t *testing.T) {
	now := time.Now().Truncate(time.Microsecond)
	id := uuid.New()

	t.Run("all fields", func(t *testing.T) {
		row := repository.AiPromptTemplate{
			ID:           pgtype.UUID{Bytes: id, Valid: true},
			PipelineStep: "parse_job",
			Name:         "Full Template",
			Description:  pgtype.Text{String: "Description here", Valid: true},
			PromptBody:   "Parse this job: {content}",
			ModelHint:    pgtype.Text{String: "gpt-4o-mini", Valid: true},
			Version:      5,
			IsActive:     true,
			CreatedAt:    pgtype.Timestamptz{Time: now, Valid: true},
			UpdatedAt:    pgtype.Timestamptz{Time: now, Valid: true},
		}

		data := fullRowToCustomData(row)
		assert.Equal(t, id, data.ID)
		assert.Equal(t, "parse_job", data.PipelineStep)
		assert.Equal(t, "Full Template", data.Name)
		assert.Equal(t, "Description here", data.Description)
		assert.Equal(t, "Parse this job: {content}", data.PromptBody)
		assert.Equal(t, "gpt-4o-mini", data.ModelHint)
		assert.Equal(t, 5, data.Version)
		assert.True(t, data.IsActive)
	})

	t.Run("null optional fields", func(t *testing.T) {
		row := repository.AiPromptTemplate{
			ID:           pgtype.UUID{Bytes: id, Valid: true},
			PipelineStep: "cover_letter",
			Name:         "Minimal",
			Description:  pgtype.Text{Valid: false},
			PromptBody:   "body",
			ModelHint:    pgtype.Text{Valid: false},
			Version:      1,
			IsActive:     false,
		}

		data := fullRowToCustomData(row)
		assert.Equal(t, "", data.Description)
		assert.Equal(t, "", data.ModelHint)
		assert.False(t, data.IsActive)
	})
}

func TestActiveRowToData(t *testing.T) {
	id := uuid.New()

	t.Run("platform template", func(t *testing.T) {
		row := repository.GetActiveTemplatesForUserRow{
			ID:           pgtype.UUID{Bytes: id, Valid: true},
			PipelineStep: "parse_job",
			Name:         "Default Parser",
			OwnerType:    "platform",
			Description:  pgtype.Text{String: "Platform default", Valid: true},
			ModelHint:    pgtype.Text{String: "gpt-4o", Valid: true},
			Version:      2,
		}

		data := activeRowToData(row)
		assert.Equal(t, id, data.TemplateID)
		assert.Equal(t, "parse_job", data.PipelineStep)
		assert.Equal(t, "Default Parser", data.Name)
		assert.Equal(t, "platform", data.OwnerType)
		assert.Equal(t, "Platform default", data.Description)
		assert.Equal(t, "gpt-4o", data.ModelHint)
		assert.Equal(t, 2, data.Version)
	})

	t.Run("user template", func(t *testing.T) {
		row := repository.GetActiveTemplatesForUserRow{
			ID:           pgtype.UUID{Bytes: id, Valid: true},
			PipelineStep: "cover_letter",
			Name:         "My Custom",
			OwnerType:    "user",
			Description:  pgtype.Text{Valid: false},
			ModelHint:    pgtype.Text{Valid: false},
			Version:      1,
		}

		data := activeRowToData(row)
		assert.Equal(t, "user", data.OwnerType)
		assert.Equal(t, "", data.Description)
		assert.Equal(t, "", data.ModelHint)
	})
}

func TestPromptTemplateStructs(t *testing.T) {
	t.Run("PlatformTemplateData", func(t *testing.T) {
		id := uuid.New()
		now := time.Now()
		data := PlatformTemplateData{
			ID:           id,
			PipelineStep: "parse_job",
			Name:         "Test",
			Description:  "Desc",
			ModelHint:    "gpt-4o",
			Version:      1,
			IsActive:     true,
			CreatedAt:    now,
			UpdatedAt:    now,
		}
		assert.Equal(t, id, data.ID)
		assert.Equal(t, "parse_job", data.PipelineStep)
	})

	t.Run("CustomTemplateData", func(t *testing.T) {
		data := CustomTemplateData{
			PromptBody: "body content",
		}
		assert.Equal(t, "body content", data.PromptBody)
	})

	t.Run("CreateCustomTemplateInput", func(t *testing.T) {
		desc := "my desc"
		hint := "gpt-4o"
		input := CreateCustomTemplateInput{
			PipelineStep: "parse_job",
			Name:         "My Template",
			Description:  &desc,
			PromptBody:   "Parse: {input}",
			ModelHint:    &hint,
		}
		assert.Equal(t, "parse_job", input.PipelineStep)
		require.NotNil(t, input.Description)
		assert.Equal(t, "my desc", *input.Description)
	})

	t.Run("UpdateCustomTemplateInput", func(t *testing.T) {
		input := UpdateCustomTemplateInput{
			Name:       "Updated",
			PromptBody: "new body",
		}
		assert.Equal(t, "Updated", input.Name)
		assert.Nil(t, input.Description)
		assert.Nil(t, input.ModelHint)
	})

	t.Run("SetActiveTemplateInput", func(t *testing.T) {
		id := uuid.New()
		input := SetActiveTemplateInput{
			PipelineStep: "cover_letter",
			TemplateID:   &id,
		}
		require.NotNil(t, input.TemplateID)
		assert.Equal(t, id, *input.TemplateID)
	})

	t.Run("SetActiveTemplateInput nil reverts to default", func(t *testing.T) {
		input := SetActiveTemplateInput{
			PipelineStep: "parse_job",
			TemplateID:   nil,
		}
		assert.Nil(t, input.TemplateID)
	})

	t.Run("ActiveTemplateData", func(t *testing.T) {
		data := ActiveTemplateData{
			PipelineStep: "cover_letter",
			OwnerType:    "platform",
		}
		assert.Equal(t, "platform", data.OwnerType)
	})
}
