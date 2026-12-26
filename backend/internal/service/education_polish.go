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

// educationPolishFallbackPrice is the fixed cost for polishing (or drafting) an education description.
const educationPolishFallbackPrice = "0.0100"

// PolishedEducation holds the original and AI-polished versions of an education description.
type PolishedEducation struct {
	Original string `json:"original"`
	Polished string `json:"polished"`
}

// PolishEducationInput provides inline education fields for polishing without a saved entry.
type PolishEducationInput struct {
	Institution     string
	Degree          string
	FieldOfStudy    string
	Description     string
	IsCertification bool
}

// EducationPolishService rewrites an education or certification description
// into polished CV text, or drafts one from the degree, field of study and
// institution when the description is empty.
type EducationPolishService struct {
	queries     *repository.Queries
	encryptor   *crypto.Encryptor
	auditLogger audit.Logger
	creditGate  CreditGate
}

// NewEducationPolishService creates a new education polish service.
func NewEducationPolishService(queries *repository.Queries, encryptor *crypto.Encryptor, auditLogger audit.Logger, creditGate CreditGate) *EducationPolishService {
	return &EducationPolishService{
		queries:     queries,
		encryptor:   encryptor,
		auditLogger: auditLogger,
		creditGate:  creditGate,
	}
}

// Polish uses AI to rewrite (or draft) the description of an education entry.
// If inline is non-nil, the provided fields are used directly (for create-mode).
// Otherwise the entry is looked up by educationID.
func (s *EducationPolishService) Polish(ctx context.Context, userID uuid.UUID, educationID uuid.UUID, inline *PolishEducationInput) (*PolishedEducation, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}

	var in PolishEducationInput
	if inline != nil {
		in = *inline
	} else {
		row, err := s.queries.GetEducationByID(ctx, repository.GetEducationByIDParams{
			ID:     pgtype.UUID{Bytes: educationID, Valid: true},
			UserID: pgUserID,
		})
		if err != nil {
			if err == pgx.ErrNoRows {
				return nil, fmt.Errorf("%w: education entry not found", domain.ErrNotFound)
			}
			return nil, fmt.Errorf("getting education entry: %w", err)
		}
		in = PolishEducationInput{
			Institution:     row.Institution,
			Degree:          row.Degree.String,
			FieldOfStudy:    row.FieldOfStudy.String,
			Description:     row.Description.String,
			IsCertification: row.IsCertification,
		}
	}

	if strings.TrimSpace(in.Institution) == "" && strings.TrimSpace(in.Degree) == "" && strings.TrimSpace(in.Description) == "" {
		return nil, fmt.Errorf("%w: add an institution, degree, or description first so AI has something to work with", domain.ErrValidation)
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

	operationPrice, err := s.creditGate.Check(ctx, s.queries, pgUserID, "polish_education", isBYOK, educationPolishFallbackPrice)
	if err != nil {
		return nil, err
	}

	// Resolve the prompt template.
	template, err := ai.ResolveTemplate(ctx, s.queries, userID, ai.StepPolishEducation)
	if err != nil {
		return nil, fmt.Errorf("%w: no active prompt template for polish_education — sync the templates repository", domain.ErrValidation)
	}

	entryType := "degree or education program"
	if in.IsCertification {
		entryType = "professional certification"
	}

	bannedWords := loadGlobalBannedWords(ctx, s.queries)
	outputLanguage := resolveProfileOutputLanguage(ctx, s.queries, userID)

	prompt := fillTemplate(template.PromptBody, map[string]string{
		"entry_type":      entryType,
		"institution":     in.Institution,
		"degree":          in.Degree,
		"field_of_study":  in.FieldOfStudy,
		"description":     in.Description,
		"output_language": outputLanguage.Label,
		"banned_words":    bannedWords,
	})
	prompt += "\n\nLanguage rule: return the final output in " + outputLanguage.Label + "."

	modelHint := template.ModelHint
	if modelHint == "" {
		modelHint = platformModel // empty for BYOK → ai client picks its own provider default.
	}

	resp, err := client.Complete(ctx, ai.CompletionRequest{
		Model:     modelHint,
		MaxTokens: applyMaxTokens(500, maxTokens),
		Messages: []ai.Message{
			{
				Role:    "system",
				Content: `You are an expert CV writer specializing in plain, factual language. You write short, polished descriptions for the education and certification entries of a CV. You MUST follow all <compliance_rules> and <banned_vocabulary> constraints in the user message strictly. Before responding, execute the <self_correction_protocol>.`,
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
	polished = strings.TrimLeft(polished, "•-–— ")
	polished = strings.TrimSpace(polished)

	// Record credit consumption (no-op in OSS).
	s.creditGate.RecordConsumption(ctx, s.queries, userID, "polish_education", "Education polish", resp.InputTokens, resp.OutputTokens, operationPrice)

	_ = s.auditLogger.Log(ctx, audit.Event{
		ActorType:    "user",
		ActorID:      userID,
		ActorEmail:   userRow.Email,
		EventType:    "ai",
		Action:       "education.polished",
		ResourceType: "education",
		ResourceID:   educationID,
		Metadata: map[string]interface{}{
			"input_tokens":    resp.InputTokens,
			"output_tokens":   resp.OutputTokens,
			"model":           modelHint,
			"template_id":     template.ID.String(),
			"template_source": template.OwnerType,
		},
	})

	slog.Info("education entry polished",
		slog.String("user_id", userID.String()),
	)

	return &PolishedEducation{
		Original: in.Description,
		Polished: polished,
	}, nil
}

// resolveAIClient resolves the AI client for the user (same pattern as other AI services).
func (s *EducationPolishService) resolveAIClient(ctx context.Context, userID uuid.UUID) (ai.Client, string, int, error) {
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
		return nil, "", 0, fmt.Errorf("%w: no API key configured — set one in Settings > AI Provider before using AI features", domain.ErrValidation)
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
