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

// accomplishmentPolishFallbackPrice is the fixed cost for polishing a single accomplishment.
const accomplishmentPolishFallbackPrice = "0.0100"

// PolishedAccomplishment holds the original and polished versions of an accomplishment.
type PolishedAccomplishment struct {
	Original string `json:"original"`
	Polished string `json:"polished"`
}

// AccomplishmentPolishService handles AI-powered accomplishment polishing.
type AccomplishmentPolishService struct {
	queries     *repository.Queries
	encryptor   *crypto.Encryptor
	auditLogger audit.Logger
	creditGate  CreditGate
}

// NewAccomplishmentPolishService creates a new service.
func NewAccomplishmentPolishService(queries *repository.Queries, encryptor *crypto.Encryptor, auditLogger audit.Logger, creditGate CreditGate) *AccomplishmentPolishService {
	return &AccomplishmentPolishService{
		queries:     queries,
		encryptor:   encryptor,
		auditLogger: auditLogger,
		creditGate:  creditGate,
	}
}

// PolishAccomplishmentInput provides inline text for polishing without a saved accomplishment.
// When Description is non-empty, the service uses these fields directly instead of a DB lookup.
type PolishAccomplishmentInput struct {
	Description string
	Impact      string
	Category    string
}

// PolishAccomplishment uses AI to rewrite an accomplishment description into a polished version.
// If inline is non-nil and has a Description, that text is used directly (for create-mode polish).
// Otherwise the accomplishment is looked up by accomplishmentID.
func (s *AccomplishmentPolishService) PolishAccomplishment(ctx context.Context, userID uuid.UUID, accomplishmentID uuid.UUID, targetJobTitle string, inline *PolishAccomplishmentInput) (*PolishedAccomplishment, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}

	var description, impact, category string

	if inline != nil && inline.Description != "" {
		// Create-mode: use provided text directly, no DB lookup.
		description = inline.Description
		impact = inline.Impact
		category = inline.Category
	} else {
		// Edit-mode: look up the saved accomplishment.
		pgAccID := pgtype.UUID{Bytes: accomplishmentID, Valid: true}
		acc, err := s.queries.GetAccomplishmentByID(ctx, repository.GetAccomplishmentByIDParams{
			ID:     pgAccID,
			UserID: pgUserID,
		})
		if err != nil {
			if err == pgx.ErrNoRows {
				return nil, fmt.Errorf("%w: accomplishment not found", domain.ErrNotFound)
			}
			return nil, fmt.Errorf("getting accomplishment: %w", err)
		}
		description = acc.Description
		if acc.Impact.Valid {
			impact = acc.Impact.String
		}
		if acc.Category.Valid {
			category = acc.Category.String
		}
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

	operationPrice, err := s.creditGate.Check(ctx, s.queries, pgUserID, "accomplishment_polish", isBYOK, accomplishmentPolishFallbackPrice)
	if err != nil {
		return nil, err
	}

	// Resolve the polish_accomplishment prompt template (3-tier fallback).
	template, err := ai.ResolveTemplate(ctx, s.queries, userID, ai.StepPolishAccomplishment)
	if err != nil {
		return nil, fmt.Errorf("%w: no active prompt template for polish_accomplishment — run database migrations", domain.ErrValidation)
	}

	targetJob := targetJobTitle
	if targetJob == "" {
		targetJob = "a similar role"
	}

	bannedWords := loadGlobalBannedWords(ctx, s.queries)
	outputLanguage := resolveProfileOutputLanguage(ctx, s.queries, userID)

	prompt := fillTemplate(template.PromptBody, map[string]string{
		"description":     description,
		"impact":          impact,
		"category":        category,
		"job_title":       targetJob,
		"output_language": outputLanguage.Label,
		"banned_words":    bannedWords,
	})
	prompt += "\n\nLanguage rule: return the final output in " + outputLanguage.Label + "."

	modelHint := template.ModelHint
	if modelHint == "" {
		modelHint = platformModel // empty for BYOK → ai client picks its own provider default.
	}

	// Call AI.
	resp, err := client.Complete(ctx, ai.CompletionRequest{
		Model:     modelHint,
		MaxTokens: applyMaxTokens(500, maxTokens),
		Messages: []ai.Message{
			{
				Role:    "system",
				Content: `You are an expert CV writer specializing in plain, factual language. You rewrite accomplishments into polished, ATS-friendly CV bullet points. You MUST follow all <compliance_rules> and <banned_vocabulary> constraints in the user message strictly. Before responding, execute the <self_correction_protocol>.`,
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
	// Strip leading bullet prefixes if the model added them.
	polished = strings.TrimLeft(polished, "•-–— ")
	polished = strings.TrimSpace(polished)

	// Record credit consumption (no-op in OSS).
	s.creditGate.RecordConsumption(ctx, s.queries, userID, "accomplishment_polish", "Accomplishment polish", resp.InputTokens, resp.OutputTokens, operationPrice)

	_ = s.auditLogger.Log(ctx, audit.Event{
		ActorType:    "user",
		ActorID:      userID,
		ActorEmail:   userRow.Email,
		EventType:    "ai",
		Action:       "accomplishment.polished",
		ResourceType: "accomplishment",
		ResourceID:   accomplishmentID,
		Metadata: map[string]interface{}{
			"input_tokens":    resp.InputTokens,
			"output_tokens":   resp.OutputTokens,
			"model":           modelHint,
			"template_id":     template.ID.String(),
			"template_source": template.OwnerType,
		},
	})

	slog.Info("accomplishment polished",
		slog.String("user_id", userID.String()),
	)

	return &PolishedAccomplishment{
		Original: description,
		Polished: polished,
	}, nil
}

// resolveAIClient resolves the AI client for the user (same pattern as other AI services).
// Returns the client, the platform default model (empty for BYOK users), max tokens override (0 = use defaults), and an error.
func (s *AccomplishmentPolishService) resolveAIClient(ctx context.Context, userID uuid.UUID) (ai.Client, string, int, error) {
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
