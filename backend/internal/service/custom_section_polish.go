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

// customSectionPolishFallbackPrice is the fixed cost for polishing (or drafting) an entry description.
const customSectionPolishFallbackPrice = "0.0100"

// PolishedCustomSectionEntry holds the original and AI-polished versions of an entry description.
type PolishedCustomSectionEntry struct {
	Original string `json:"original"`
	Polished string `json:"polished"`
}

// PolishCustomSectionEntryInput provides inline entry fields for polishing without a saved entry.
type PolishCustomSectionEntryInput struct {
	Title       string
	Subtitle    string
	Description string
}

// CustomSectionPolishService rewrites a custom section entry description into
// polished CV text, or drafts one from the entry title/subtitle when the
// description is empty. Unlike the grammar check, this is generative.
type CustomSectionPolishService struct {
	queries     *repository.Queries
	encryptor   *crypto.Encryptor
	auditLogger audit.Logger
	creditGate  CreditGate
}

// NewCustomSectionPolishService creates a new custom section polish service.
func NewCustomSectionPolishService(queries *repository.Queries, encryptor *crypto.Encryptor, auditLogger audit.Logger, creditGate CreditGate) *CustomSectionPolishService {
	return &CustomSectionPolishService{
		queries:     queries,
		encryptor:   encryptor,
		auditLogger: auditLogger,
		creditGate:  creditGate,
	}
}

// Polish uses AI to rewrite (or draft) the description of a custom section entry.
// If inline is non-nil, the provided fields are used directly (for create-mode).
// Otherwise the entry is looked up by entryID. The section title is always
// loaded so the model knows what kind of entry it is writing about.
func (s *CustomSectionPolishService) Polish(ctx context.Context, userID uuid.UUID, sectionID uuid.UUID, entryID uuid.UUID, inline *PolishCustomSectionEntryInput) (*PolishedCustomSectionEntry, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}

	section, err := s.queries.GetCustomSectionByID(ctx, repository.GetCustomSectionByIDParams{
		ID:     pgtype.UUID{Bytes: sectionID, Valid: true},
		UserID: pgUserID,
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("%w: custom section not found", domain.ErrNotFound)
		}
		return nil, fmt.Errorf("getting custom section: %w", err)
	}

	var title, subtitle, description string

	if inline != nil {
		title = inline.Title
		subtitle = inline.Subtitle
		description = inline.Description
	} else {
		entry, err := s.queries.GetCustomSectionEntryByID(ctx, repository.GetCustomSectionEntryByIDParams{
			ID:     pgtype.UUID{Bytes: entryID, Valid: true},
			UserID: pgUserID,
		})
		if err != nil {
			if err == pgx.ErrNoRows {
				return nil, fmt.Errorf("%w: custom section entry not found", domain.ErrNotFound)
			}
			return nil, fmt.Errorf("getting custom section entry: %w", err)
		}
		title = entry.Title.String
		subtitle = entry.Subtitle.String
		description = entry.Description.String
	}

	if strings.TrimSpace(title) == "" && strings.TrimSpace(subtitle) == "" && strings.TrimSpace(description) == "" {
		return nil, fmt.Errorf("%w: add a title, subtitle, or description first so AI has something to work with", domain.ErrValidation)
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

	operationPrice, err := s.creditGate.Check(ctx, s.queries, pgUserID, "polish_custom_section_entry", isBYOK, customSectionPolishFallbackPrice)
	if err != nil {
		return nil, err
	}

	// Resolve the prompt template.
	template, err := ai.ResolveTemplate(ctx, s.queries, userID, ai.StepPolishCustomSectionEntry)
	if err != nil {
		return nil, fmt.Errorf("%w: no active prompt template for polish_custom_section_entry — sync the templates repository", domain.ErrValidation)
	}

	bannedWords := loadGlobalBannedWords(ctx, s.queries)
	outputLanguage := resolveProfileOutputLanguage(ctx, s.queries, userID)

	prompt := fillTemplate(template.PromptBody, map[string]string{
		"section_title":   section.Title,
		"title":           title,
		"subtitle":        subtitle,
		"description":     description,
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
				Content: `You are an expert CV writer specializing in plain, factual language. You write short, polished, ATS-friendly descriptions for CV entries such as projects, publications, volunteering, awards, and certifications. You MUST follow all <compliance_rules> and <banned_vocabulary> constraints in the user message strictly. Before responding, execute the <self_correction_protocol>.`,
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
	s.creditGate.RecordConsumption(ctx, s.queries, userID, "polish_custom_section_entry", "Custom section entry polish", resp.InputTokens, resp.OutputTokens, operationPrice)

	_ = s.auditLogger.Log(ctx, audit.Event{
		ActorType:    "user",
		ActorID:      userID,
		ActorEmail:   userRow.Email,
		EventType:    "ai",
		Action:       "custom_section_entry.polished",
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

	slog.Info("custom section entry polished",
		slog.String("user_id", userID.String()),
	)

	return &PolishedCustomSectionEntry{
		Original: description,
		Polished: polished,
	}, nil
}

// resolveAIClient resolves the AI client for the user (same pattern as other AI services).
func (s *CustomSectionPolishService) resolveAIClient(ctx context.Context, userID uuid.UUID) (ai.Client, string, int, error) {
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
