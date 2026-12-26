// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"github.com/flaircv/flaircv/backend/internal/ai"
	"github.com/flaircv/flaircv/backend/internal/audit"
	"github.com/flaircv/flaircv/backend/internal/crypto"
	"github.com/flaircv/flaircv/backend/internal/domain"
	"github.com/flaircv/flaircv/backend/internal/repository"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// experiencePolishFallbackPrice is the fallback cost for polishing an experience description
// when no price is configured in the database.
const experiencePolishFallbackPrice = "0.0100"

// PolishedExperience holds the original and polished versions of an experience description.
type PolishedExperience struct {
	Original string `json:"original"`
	Polished string `json:"polished"`
}

// ExperiencePolishService handles AI-powered experience description polishing.
type ExperiencePolishService struct {
	queries     *repository.Queries
	encryptor   *crypto.Encryptor
	auditLogger audit.Logger
	creditGate  CreditGate
}

// NewExperiencePolishService creates a new service.
func NewExperiencePolishService(queries *repository.Queries, encryptor *crypto.Encryptor, auditLogger audit.Logger, creditGate CreditGate) *ExperiencePolishService {
	return &ExperiencePolishService{
		queries:     queries,
		encryptor:   encryptor,
		auditLogger: auditLogger,
		creditGate:  creditGate,
	}
}

// PolishExperienceInput provides inline text for polishing without a saved experience.
// When Description is non-empty, the service uses these fields directly instead of a DB lookup.
type PolishExperienceInput struct {
	Description string
}

// PolishExperience uses AI to rewrite an experience description into a polished version.
// If inline is non-nil and has a Description, that text is used directly (for create-mode polish).
// Otherwise the experience is looked up by experienceID.
// When includeDetailLines is true, the experience's detail lines (bullet points) are loaded
// and included as additional context for the AI to generate a richer description.
func (s *ExperiencePolishService) PolishExperience(ctx context.Context, userID uuid.UUID, experienceID uuid.UUID, targetJobTitle string, inline *PolishExperienceInput, includeDetailLines bool) (*PolishedExperience, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}

	var description, jobTitle, companyName string

	if inline != nil && inline.Description != "" {
		// Create-mode: use provided text directly, no DB lookup.
		description = inline.Description
	} else {
		// Edit-mode: look up the saved experience.
		pgExpID := pgtype.UUID{Bytes: experienceID, Valid: true}
		exp, err := s.queries.GetWorkExperienceByID(ctx, repository.GetWorkExperienceByIDParams{
			ID:     pgExpID,
			UserID: pgUserID,
		})
		if err != nil {
			if err == pgx.ErrNoRows {
				return nil, fmt.Errorf("%w: work experience not found", domain.ErrNotFound)
			}
			return nil, fmt.Errorf("getting work experience: %w", err)
		}
		if (!exp.Description.Valid || exp.Description.String == "") && !includeDetailLines {
			return nil, fmt.Errorf("%w: experience has no description to polish", domain.ErrValidation)
		}
		if exp.Description.Valid {
			description = exp.Description.String
		}
		jobTitle = exp.JobTitle
		companyName = exp.CompanyName
	}

	// Build detail lines context if requested.
	detailLinesText := ""
	if includeDetailLines {
		text, dlErr := s.buildDetailLinesContext(ctx, pgUserID, experienceID)
		if dlErr != nil {
			slog.Warn("failed to load detail lines for experience polish, continuing without",
				slog.String("user_id", userID.String()),
				slog.String("experience_id", experienceID.String()),
				slog.String("error", dlErr.Error()),
			)
		} else {
			detailLinesText = text
		}
	}

	// If after loading detail lines we still have nothing to polish, return an error.
	if description == "" && detailLinesText == "" {
		return nil, fmt.Errorf("%w: experience has no description or detail lines to polish", domain.ErrValidation)
	}

	// Resolve AI client (BYOK or platform).
	client, platformModel, maxTokens, err := s.resolveAIClient(ctx, userID)
	if err != nil {
		return nil, err
	}

	// Check credits (only for platform AI).
	isBYOK := true
	userRow, err := s.queries.GetUserByID(ctx, pgUserID)
	if err == nil {
		isBYOK = userRow.AiProvider != "platform"
	}

	operationPrice, err := s.creditGate.Check(ctx, s.queries, pgUserID, "experience_polish", isBYOK, experiencePolishFallbackPrice)
	if err != nil {
		return nil, err
	}

	// Resolve the polish_experience prompt template (3-tier fallback).
	template, err := ai.ResolveTemplate(ctx, s.queries, userID, ai.StepPolishExperience)
	if err != nil {
		return nil, fmt.Errorf("%w: no active prompt template for polish_experience — run database migrations", domain.ErrValidation)
	}

	targetJob := targetJobTitle
	if targetJob == "" {
		targetJob = "a similar role"
	}

	bannedWords := loadGlobalBannedWords(ctx, s.queries)
	outputLanguage := resolveProfileOutputLanguage(ctx, s.queries, userID)

	prompt := fillTemplate(template.PromptBody, map[string]string{
		"description":     description,
		"job_title":       jobTitle,
		"company_name":    companyName,
		"target_job":      targetJob,
		"detail_lines":    detailLinesText,
		"output_language": outputLanguage.Label,
		"banned_words":    bannedWords,
	})
	prompt += "\n\nLanguage rule: return the final output in " + outputLanguage.Label + "."

	modelHint := template.ModelHint
	if modelHint == "" {
		modelHint = platformModel
	}

	// Call AI.
	resp, err := client.Complete(ctx, ai.CompletionRequest{
		Model:     modelHint,
		MaxTokens: applyMaxTokens(500, maxTokens),
		Messages: []ai.Message{
			{
				Role:    "system",
				Content: `You are an expert CV writer specializing in plain, factual language. You rewrite work-experience descriptions into clean, accurate employment records. You MUST follow all <compliance_rules> and <banned_vocabulary> constraints in the user message strictly. Before responding, execute the <self_correction_protocol>.`,
			},
			{
				Role:    "user",
				Content: prompt,
			},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("AI polish failed: %w", err)
	}

	polished := strings.TrimSpace(resp.Content)

	// Record credit consumption (no-op in OSS).
	s.creditGate.RecordConsumption(ctx, s.queries, userID, "experience_polish", "Experience description polish", resp.InputTokens, resp.OutputTokens, operationPrice)

	_ = s.auditLogger.Log(ctx, audit.Event{
		ActorType:    "user",
		ActorID:      userID,
		ActorEmail:   userRow.Email,
		EventType:    "ai",
		Action:       "experience.polished",
		ResourceType: "work_experience",
		ResourceID:   experienceID,
		Metadata: map[string]interface{}{
			"input_tokens":    resp.InputTokens,
			"output_tokens":   resp.OutputTokens,
			"model":           modelHint,
			"template_id":     template.ID.String(),
			"template_source": template.OwnerType,
		},
	})

	slog.Info("experience description polished",
		slog.String("user_id", userID.String()),
	)

	return &PolishedExperience{
		Original: description,
		Polished: polished,
	}, nil
}

// buildDetailLinesContext loads the experience detail lines (bullet points) for a given
// experience and formats them as context text for the AI prompt.
func (s *ExperiencePolishService) buildDetailLinesContext(ctx context.Context, pgUserID pgtype.UUID, experienceID uuid.UUID) (string, error) {
	pgExpID := pgtype.UUID{Bytes: experienceID, Valid: true}

	details, err := s.queries.ListExperienceDetailsByExperienceID(ctx, repository.ListExperienceDetailsByExperienceIDParams{
		ExperienceID: pgExpID,
		UserID:       pgUserID,
	})
	if err != nil {
		return "", fmt.Errorf("loading experience details: %w", err)
	}

	if len(details) == 0 {
		return "", nil
	}

	var b strings.Builder
	b.WriteString("\nExperience detail lines (use these to enrich the description):\n")
	for _, d := range details {
		b.WriteString("- ")
		b.WriteString(d.Content)
		b.WriteString("\n")
	}

	return b.String(), nil
}

// resolveAIClient resolves the AI client for the user (same pattern as other AI services).
func (s *ExperiencePolishService) resolveAIClient(ctx context.Context, userID uuid.UUID) (ai.Client, string, int, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}

	row, err := s.queries.GetAIProviderSettings(ctx, pgUserID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, "", 0, fmt.Errorf("%w: user not found", domain.ErrNotFound)
		}
		return nil, "", 0, fmt.Errorf("getting AI provider settings: %w", err)
	}

	provider := ai.Provider(row.AiProvider)

	if provider == ai.ProviderPlatform {
		res, err := resolvePlatformAIClient(ctx, s.queries, s.encryptor)
		if err != nil {
			return nil, "", 0, err
		}
		return res.Client, res.DefaultModel, res.MaxTokens, nil
	}

	if len(row.AiApiKey) == 0 {
		return nil, "", 0, fmt.Errorf("%w: no API key configured — set one in Settings > AI Provider before generating", domain.ErrValidation)
	}

	apiKey, err := s.encryptor.Decrypt(row.AiApiKey, userID)
	if err != nil {
		return nil, "", 0, fmt.Errorf("%w: failed to decrypt API key", domain.ErrInternal)
	}

	endpointURL := ""
	if row.AiEndpointUrl.Valid {
		endpointURL = row.AiEndpointUrl.String
	}

	client, err := ai.NewClientWithEndpoint(provider, apiKey, endpointURL)
	return client, row.AiModel, int(row.AiMaxTokens), err
}
