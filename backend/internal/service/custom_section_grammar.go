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

// customSectionGrammarCheckFallbackPrice is the fixed cost for grammar-checking an entry description.
const customSectionGrammarCheckFallbackPrice = "0.0050"

// GrammarCheckResult holds the original and corrected versions of a description.
type GrammarCheckResult struct {
	Original  string `json:"original"`
	Corrected string `json:"corrected"`
}

// GrammarCheckInlineInput provides inline text for grammar-checking without a saved entry.
type GrammarCheckInlineInput struct {
	Description string
}

// CustomSectionGrammarCheckService handles AI grammar checking for custom section entries.
type CustomSectionGrammarCheckService struct {
	queries     *repository.Queries
	encryptor   *crypto.Encryptor
	auditLogger audit.Logger
	creditGate  CreditGate
}

// NewCustomSectionGrammarCheckService creates a new grammar check service.
func NewCustomSectionGrammarCheckService(queries *repository.Queries, encryptor *crypto.Encryptor, auditLogger audit.Logger, creditGate CreditGate) *CustomSectionGrammarCheckService {
	return &CustomSectionGrammarCheckService{
		queries:     queries,
		encryptor:   encryptor,
		auditLogger: auditLogger,
		creditGate:  creditGate,
	}
}

// GrammarCheck uses AI to fix grammar, spelling, and punctuation in an entry description.
// If inline is non-nil, the provided text is used directly (for create-mode).
// Otherwise the entry is looked up by entryID.
func (s *CustomSectionGrammarCheckService) GrammarCheck(ctx context.Context, userID uuid.UUID, entryID uuid.UUID, inline *GrammarCheckInlineInput) (*GrammarCheckResult, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}

	var description string

	if inline != nil && inline.Description != "" {
		description = inline.Description
	} else {
		pgEntryID := pgtype.UUID{Bytes: entryID, Valid: true}
		entry, err := s.queries.GetCustomSectionEntryByID(ctx, repository.GetCustomSectionEntryByIDParams{
			ID:     pgEntryID,
			UserID: pgUserID,
		})
		if err != nil {
			if err == pgx.ErrNoRows {
				return nil, fmt.Errorf("%w: custom section entry not found", domain.ErrNotFound)
			}
			return nil, fmt.Errorf("getting custom section entry: %w", err)
		}
		if !entry.Description.Valid || entry.Description.String == "" {
			return nil, fmt.Errorf("%w: entry has no description to check", domain.ErrValidation)
		}
		description = entry.Description.String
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

	operationPrice, err := s.creditGate.Check(ctx, s.queries, pgUserID, "grammar_check_custom_section", isBYOK, customSectionGrammarCheckFallbackPrice)
	if err != nil {
		return nil, err
	}

	// Resolve the prompt template.
	template, err := ai.ResolveTemplate(ctx, s.queries, userID, ai.StepGrammarCheckCustomSection)
	if err != nil {
		return nil, fmt.Errorf("%w: no active prompt template for grammar_check_custom_section — run database migrations", domain.ErrValidation)
	}

	prompt := fillTemplate(template.PromptBody, map[string]string{
		"description":     description,
		"output_language": resolveProfileOutputLanguage(ctx, s.queries, userID).Label,
	})
	prompt += "\n\nLanguage rule: keep the output in the same requested output language."

	modelHint := template.ModelHint
	if modelHint == "" {
		modelHint = platformModel
	}

	resp, err := client.Complete(ctx, ai.CompletionRequest{
		Model:     modelHint,
		MaxTokens: applyMaxTokens(500, maxTokens),
		Messages: []ai.Message{
			{
				Role: "system",
				Content: `You are a proofreader. You receive a short text and return a corrected version.

RULES:
• Fix grammar, spelling, punctuation, and awkward phrasing.
• Preserve the original meaning exactly. Do NOT add, remove, or embellish content.
• Do NOT add metrics, technologies, or details not present in the original.
• Keep the same length and structure as the input.
• If the text is already correct, return it unchanged.
• Return ONLY the corrected text. No quotes, no labels, no explanation.`,
			},
			{
				Role:    "user",
				Content: prompt,
			},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("AI grammar check failed: %w", err)
	}

	corrected := strings.TrimSpace(resp.Content)

	// Record credit consumption (no-op in OSS).
	s.creditGate.RecordConsumption(ctx, s.queries, userID, "grammar_check_custom_section", "Custom section entry grammar check", resp.InputTokens, resp.OutputTokens, operationPrice)

	_ = s.auditLogger.Log(ctx, audit.Event{
		ActorType:    "user",
		ActorID:      userID,
		ActorEmail:   userRow.Email,
		EventType:    "ai",
		Action:       "custom_section_entry.grammar_checked",
		ResourceType: "custom_section_entry",
		ResourceID:   entryID,
		Metadata: map[string]interface{}{
			"input_tokens":    resp.InputTokens,
			"output_tokens":   resp.OutputTokens,
			"model":           modelHint,
			"template_id":     template.ID.String(),
			"template_source": template.OwnerType,
		},
	})

	slog.Info("custom section entry grammar checked",
		slog.String("user_id", userID.String()),
	)

	return &GrammarCheckResult{
		Original:  description,
		Corrected: corrected,
	}, nil
}

// resolveAIClient resolves the AI client for the user (same pattern as other AI services).
func (s *CustomSectionGrammarCheckService) resolveAIClient(ctx context.Context, userID uuid.UUID) (ai.Client, string, int, error) {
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
