// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/flaircv/flaircv/backend/internal/ai"
	"github.com/flaircv/flaircv/backend/internal/audit"
	"github.com/flaircv/flaircv/backend/internal/domain"
	"github.com/flaircv/flaircv/backend/internal/repository"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// PlatformTemplateData holds a platform template returned to the caller.
// Never includes prompt_body — that is proprietary IP.
type PlatformTemplateData struct {
	ID           uuid.UUID
	PipelineStep string
	Name         string
	Description  string
	ModelHint    string
	Version      int
	IsActive     bool
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// CustomTemplateData holds a user's custom template returned to the caller.
// Includes prompt_body since the user owns it.
type CustomTemplateData struct {
	ID           uuid.UUID
	PipelineStep string
	Name         string
	Description  string
	PromptBody   string
	ModelHint    string
	Version      int
	IsActive     bool
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// ActiveTemplateData holds the active template summary per pipeline step.
type ActiveTemplateData struct {
	PipelineStep string
	TemplateID   uuid.UUID
	Name         string
	Description  string
	OwnerType    string // "platform" or "user"
	ModelHint    string
	Version      int
}

// ActiveTemplateDetailData holds the full active template for a pipeline step,
// including the prompt body and the required placeholders for that step.
// Used when the user wants to create a custom template starting from the current active prompt.
type ActiveTemplateDetailData struct {
	PipelineStep         string
	TemplateID           uuid.UUID
	Name                 string
	Description          string
	OwnerType            string // "platform" or "user"
	PromptBody           string
	ModelHint            string
	Version              int
	RequiredPlaceholders []string
}

// CreateCustomTemplateInput holds input for creating a custom template.
type CreateCustomTemplateInput struct {
	PipelineStep string
	Name         string
	Description  *string
	PromptBody   string
	ModelHint    *string
}

// UpdateCustomTemplateInput holds input for updating a custom template.
type UpdateCustomTemplateInput struct {
	Name        string
	Description *string
	PromptBody  string
	ModelHint   *string
}

// SetActiveTemplateInput holds input for switching the active template.
type SetActiveTemplateInput struct {
	PipelineStep string
	TemplateID   *uuid.UUID // nil means revert to platform default
}

// PromptTemplateService handles prompt template business logic.
type PromptTemplateService struct {
	queries     *repository.Queries
	auditLogger audit.Logger
}

// NewPromptTemplateService creates a new prompt template service.
func NewPromptTemplateService(queries *repository.Queries, auditLogger audit.Logger) *PromptTemplateService {
	return &PromptTemplateService{queries: queries, auditLogger: auditLogger}
}

// ListPlatformTemplates returns all platform templates (without prompt_body).
func (s *PromptTemplateService) ListPlatformTemplates(ctx context.Context) ([]PlatformTemplateData, error) {
	rows, err := s.queries.ListPlatformTemplates(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing platform templates: %w", err)
	}

	templates := make([]PlatformTemplateData, 0, len(rows))
	for _, row := range rows {
		templates = append(templates, platformRowToData(row))
	}

	return templates, nil
}

// ListCustomTemplates returns all custom templates for the given user (with prompt_body).
func (s *PromptTemplateService) ListCustomTemplates(ctx context.Context, userID uuid.UUID) ([]CustomTemplateData, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}

	rows, err := s.queries.ListUserTemplates(ctx, pgUserID)
	if err != nil {
		return nil, fmt.Errorf("listing custom templates: %w", err)
	}

	templates := make([]CustomTemplateData, 0, len(rows))
	for _, row := range rows {
		templates = append(templates, customRowToData(row))
	}

	return templates, nil
}

// CreateCustomTemplate creates a new custom template for the user.
func (s *PromptTemplateService) CreateCustomTemplate(ctx context.Context, userID uuid.UUID, input CreateCustomTemplateInput) (*CustomTemplateData, error) {
	if !ai.ValidPipelineStep(input.PipelineStep) {
		return nil, fmt.Errorf("%w: invalid pipeline step: %s", domain.ErrValidation, input.PipelineStep)
	}

	if err := ai.ValidatePromptBody(input.PipelineStep, input.PromptBody); err != nil {
		return nil, fmt.Errorf("%w: %s", domain.ErrValidation, err.Error())
	}

	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}

	params := repository.CreateUserTemplateParams{
		OwnerID:      pgUserID,
		PipelineStep: input.PipelineStep,
		Name:         input.Name,
		PromptBody:   input.PromptBody,
	}

	if input.Description != nil {
		params.Description = pgtype.Text{String: *input.Description, Valid: *input.Description != ""}
	}
	if input.ModelHint != nil {
		params.ModelHint = pgtype.Text{String: *input.ModelHint, Valid: *input.ModelHint != ""}
	}

	row, err := s.queries.CreateUserTemplate(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("creating custom template: %w", err)
	}

	templateID := uuidFromPgtype(row.ID)

	// Best-effort email lookup for audit.
	var actorEmail string
	if u, err := s.queries.GetUserByID(ctx, pgUserID); err == nil {
		actorEmail = u.Email
	}

	slog.Info("custom template created",
		slog.String("user_id", userID.String()),
		slog.String("template_id", templateID.String()),
		slog.String("pipeline_step", input.PipelineStep),
	)

	_ = s.auditLogger.Log(ctx, audit.Event{
		ActorType:    "user",
		ActorID:      userID,
		ActorEmail:   actorEmail,
		EventType:    "prompt",
		Action:       "prompt.template_created",
		ResourceType: "ai_prompt_template",
		ResourceID:   templateID,
		Metadata: map[string]interface{}{
			"pipeline_step": input.PipelineStep,
		},
	})

	data := fullRowToCustomData(row)
	return &data, nil
}

// UpdateCustomTemplate updates an existing custom template.
func (s *PromptTemplateService) UpdateCustomTemplate(ctx context.Context, userID uuid.UUID, templateID uuid.UUID, input UpdateCustomTemplateInput) (*CustomTemplateData, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}
	pgID := pgtype.UUID{Bytes: templateID, Valid: true}

	// Look up the existing template to get the pipeline step for validation.
	existing, err := s.queries.GetUserTemplateByID(ctx, repository.GetUserTemplateByIDParams{
		ID:      pgID,
		OwnerID: pgUserID,
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("%w: custom template not found", domain.ErrNotFound)
		}
		return nil, fmt.Errorf("looking up custom template: %w", err)
	}

	if err := ai.ValidatePromptBody(existing.PipelineStep, input.PromptBody); err != nil {
		return nil, fmt.Errorf("%w: %s", domain.ErrValidation, err.Error())
	}

	params := repository.UpdateUserTemplateParams{
		ID:         pgID,
		OwnerID:    pgUserID,
		Name:       input.Name,
		PromptBody: input.PromptBody,
	}

	if input.Description != nil {
		params.Description = pgtype.Text{String: *input.Description, Valid: *input.Description != ""}
	}
	if input.ModelHint != nil {
		params.ModelHint = pgtype.Text{String: *input.ModelHint, Valid: *input.ModelHint != ""}
	}

	row, err := s.queries.UpdateUserTemplate(ctx, params)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("%w: custom template not found", domain.ErrNotFound)
		}
		return nil, fmt.Errorf("updating custom template: %w", err)
	}

	// Best-effort email lookup for audit.
	var actorEmail string
	if u, err := s.queries.GetUserByID(ctx, pgUserID); err == nil {
		actorEmail = u.Email
	}

	slog.Info("custom template updated",
		slog.String("user_id", userID.String()),
		slog.String("template_id", templateID.String()),
	)

	_ = s.auditLogger.Log(ctx, audit.Event{
		ActorType:    "user",
		ActorID:      userID,
		ActorEmail:   actorEmail,
		EventType:    "prompt",
		Action:       "prompt.template_updated",
		ResourceType: "ai_prompt_template",
		ResourceID:   templateID,
	})

	data := fullRowToCustomData(row)
	return &data, nil
}

// DeleteCustomTemplate deletes a custom template by ID.
func (s *PromptTemplateService) DeleteCustomTemplate(ctx context.Context, userID uuid.UUID, templateID uuid.UUID) error {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}
	pgID := pgtype.UUID{Bytes: templateID, Valid: true}

	rowsAffected, err := s.queries.DeleteUserTemplate(ctx, repository.DeleteUserTemplateParams{
		ID:      pgID,
		OwnerID: pgUserID,
	})
	if err != nil {
		return fmt.Errorf("deleting custom template: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("%w: custom template not found", domain.ErrNotFound)
	}

	// Best-effort email lookup for audit.
	var actorEmail string
	if u, err := s.queries.GetUserByID(ctx, pgUserID); err == nil {
		actorEmail = u.Email
	}

	slog.Info("custom template deleted",
		slog.String("user_id", userID.String()),
		slog.String("template_id", templateID.String()),
	)

	_ = s.auditLogger.Log(ctx, audit.Event{
		ActorType:    "user",
		ActorID:      userID,
		ActorEmail:   actorEmail,
		EventType:    "prompt",
		Action:       "prompt.template_deleted",
		ResourceType: "ai_prompt_template",
		ResourceID:   templateID,
	})

	return nil
}

// GetActiveTemplates returns the active template per pipeline step for the user.
func (s *PromptTemplateService) GetActiveTemplates(ctx context.Context, userID uuid.UUID) ([]ActiveTemplateData, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}

	rows, err := s.queries.GetActiveTemplatesForUser(ctx, pgUserID)
	if err != nil {
		return nil, fmt.Errorf("getting active templates: %w", err)
	}

	templates := make([]ActiveTemplateData, 0, len(rows))
	for _, row := range rows {
		templates = append(templates, activeRowToData(row))
	}

	return templates, nil
}

// GetActiveTemplateByStep returns the full active template for a single pipeline step,
// including the prompt body and required placeholders. This is the same resolution logic
// used by ai.ResolveTemplate during generation (user custom first, then platform fallback),
// so the returned prompt body is exactly what the AI pipeline would use.
func (s *PromptTemplateService) GetActiveTemplateByStep(ctx context.Context, userID uuid.UUID, step string) (*ActiveTemplateDetailData, error) {
	if !ai.ValidPipelineStep(step) {
		return nil, fmt.Errorf("%w: invalid pipeline step: %s", domain.ErrValidation, step)
	}

	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}

	row, err := s.queries.GetActiveTemplateForStep(ctx, repository.GetActiveTemplateForStepParams{
		PipelineStep: step,
		OwnerID:      pgUserID,
	})
	if err != nil {
		return nil, fmt.Errorf("no active template for step %q: %w", step, err)
	}

	data := &ActiveTemplateDetailData{
		PipelineStep:         row.PipelineStep,
		TemplateID:           uuidFromPgtype(row.ID),
		Name:                 row.Name,
		OwnerType:            row.OwnerType,
		PromptBody:           row.PromptBody,
		Version:              int(row.Version),
		RequiredPlaceholders: ai.RequiredPlaceholders(ai.PipelineStep(step)),
	}

	if row.Description.Valid {
		data.Description = row.Description.String
	}
	if row.ModelHint.Valid {
		data.ModelHint = row.ModelHint.String
	}

	return data, nil
}

// SetActiveTemplate switches the active template for a pipeline step.
// If templateID is nil, reverts to the platform default by deactivating all user templates for the step.
// If templateID is provided, activates that user template (deactivating others for the step first).
func (s *PromptTemplateService) SetActiveTemplate(ctx context.Context, userID uuid.UUID, input SetActiveTemplateInput) ([]ActiveTemplateData, error) {
	if !ai.ValidPipelineStep(input.PipelineStep) {
		return nil, fmt.Errorf("%w: invalid pipeline step: %s", domain.ErrValidation, input.PipelineStep)
	}

	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}

	// Best-effort email lookup for audit.
	var actorEmail string
	if u, err := s.queries.GetUserByID(ctx, pgUserID); err == nil {
		actorEmail = u.Email
	}

	// First, deactivate all user templates for this step.
	err := s.queries.DeactivateUserTemplatesForStep(ctx, repository.DeactivateUserTemplatesForStepParams{
		OwnerID:      pgUserID,
		PipelineStep: input.PipelineStep,
	})
	if err != nil {
		return nil, fmt.Errorf("deactivating user templates: %w", err)
	}

	// If a specific template was provided, activate it.
	if input.TemplateID != nil {
		// Verify the template belongs to this user.
		pgTemplateID := pgtype.UUID{Bytes: *input.TemplateID, Valid: true}

		_, err := s.queries.GetUserTemplateByID(ctx, repository.GetUserTemplateByIDParams{
			ID:      pgTemplateID,
			OwnerID: pgUserID,
		})
		if err != nil {
			if err == pgx.ErrNoRows {
				return nil, fmt.Errorf("%w: custom template not found", domain.ErrNotFound)
			}
			return nil, fmt.Errorf("verifying template ownership: %w", err)
		}

		err = s.queries.ActivateTemplate(ctx, pgTemplateID)
		if err != nil {
			return nil, fmt.Errorf("activating template: %w", err)
		}

		slog.Info("active template changed",
			slog.String("user_id", userID.String()),
			slog.String("pipeline_step", input.PipelineStep),
			slog.String("template_id", input.TemplateID.String()),
			slog.String("source", "custom"),
		)

		_ = s.auditLogger.Log(ctx, audit.Event{
			ActorType:    "user",
			ActorID:      userID,
			ActorEmail:   actorEmail,
			EventType:    "prompt",
			Action:       "prompt.active_template_changed",
			ResourceType: "ai_prompt_template",
			ResourceID:   *input.TemplateID,
			Metadata: map[string]interface{}{
				"pipeline_step": input.PipelineStep,
				"source":        "custom",
			},
		})
	} else {
		slog.Info("active template reverted to platform default",
			slog.String("user_id", userID.String()),
			slog.String("pipeline_step", input.PipelineStep),
		)

		_ = s.auditLogger.Log(ctx, audit.Event{
			ActorType:    "user",
			ActorID:      userID,
			ActorEmail:   actorEmail,
			EventType:    "prompt",
			Action:       "prompt.active_template_changed",
			ResourceType: "ai_prompt_template",
			Metadata: map[string]interface{}{
				"pipeline_step": input.PipelineStep,
				"source":        "platform_default",
			},
		})
	}

	// Return the updated active templates.
	return s.GetActiveTemplates(ctx, userID)
}

// platformRowToData converts a repository row to PlatformTemplateData.
func platformRowToData(row repository.ListPlatformTemplatesRow) PlatformTemplateData {
	data := PlatformTemplateData{
		ID:           uuidFromPgtype(row.ID),
		PipelineStep: row.PipelineStep,
		Name:         row.Name,
		Version:      int(row.Version),
		IsActive:     row.IsActive,
		CreatedAt:    row.CreatedAt.Time,
		UpdatedAt:    row.UpdatedAt.Time,
	}

	if row.Description.Valid {
		data.Description = row.Description.String
	}
	if row.ModelHint.Valid {
		data.ModelHint = row.ModelHint.String
	}

	return data
}

// customRowToData converts a ListUserTemplatesRow to CustomTemplateData.
func customRowToData(row repository.ListUserTemplatesRow) CustomTemplateData {
	data := CustomTemplateData{
		ID:           uuidFromPgtype(row.ID),
		PipelineStep: row.PipelineStep,
		Name:         row.Name,
		PromptBody:   row.PromptBody,
		Version:      int(row.Version),
		IsActive:     row.IsActive,
		CreatedAt:    row.CreatedAt.Time,
		UpdatedAt:    row.UpdatedAt.Time,
	}

	if row.Description.Valid {
		data.Description = row.Description.String
	}
	if row.ModelHint.Valid {
		data.ModelHint = row.ModelHint.String
	}

	return data
}

// fullRowToCustomData converts a full AiPromptTemplate row to CustomTemplateData.
func fullRowToCustomData(row repository.AiPromptTemplate) CustomTemplateData {
	data := CustomTemplateData{
		ID:           uuidFromPgtype(row.ID),
		PipelineStep: row.PipelineStep,
		Name:         row.Name,
		PromptBody:   row.PromptBody,
		Version:      int(row.Version),
		IsActive:     row.IsActive,
		CreatedAt:    row.CreatedAt.Time,
		UpdatedAt:    row.UpdatedAt.Time,
	}

	if row.Description.Valid {
		data.Description = row.Description.String
	}
	if row.ModelHint.Valid {
		data.ModelHint = row.ModelHint.String
	}

	return data
}

// activeRowToData converts a GetActiveTemplatesForUserRow to ActiveTemplateData.
func activeRowToData(row repository.GetActiveTemplatesForUserRow) ActiveTemplateData {
	data := ActiveTemplateData{
		PipelineStep: row.PipelineStep,
		TemplateID:   uuidFromPgtype(row.ID),
		Name:         row.Name,
		OwnerType:    row.OwnerType,
		Version:      int(row.Version),
	}

	if row.Description.Valid {
		data.Description = row.Description.String
	}
	if row.ModelHint.Valid {
		data.ModelHint = row.ModelHint.String
	}

	return data
}
