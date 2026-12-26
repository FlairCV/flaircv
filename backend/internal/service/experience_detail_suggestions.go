// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"encoding/json"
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

// experienceDetailSuggestionsFallbackPrice is the fallback cost for detail suggestions.
const experienceDetailSuggestionsFallbackPrice = "0.0500"

// experienceDetailPolishFallbackPrice is the fallback cost for polishing a single detail line.
const experienceDetailPolishFallbackPrice = "0.0100"

// SuggestedDetail holds one AI-generated detail line suggestion.
type SuggestedDetail struct {
	Content string `json:"content"`
}

// PolishedDetail holds the original and polished versions of a detail line.
type PolishedDetail struct {
	Original string `json:"original"`
	Polished string `json:"polished"`
}

// ExperienceDetailSuggestionsService handles AI-powered detail line suggestions.
type ExperienceDetailSuggestionsService struct {
	queries     *repository.Queries
	encryptor   *crypto.Encryptor
	auditLogger audit.Logger
	creditGate  CreditGate
}

// NewExperienceDetailSuggestionsService creates a new service.
func NewExperienceDetailSuggestionsService(queries *repository.Queries, encryptor *crypto.Encryptor, auditLogger audit.Logger, creditGate CreditGate) *ExperienceDetailSuggestionsService {
	return &ExperienceDetailSuggestionsService{
		queries:     queries,
		encryptor:   encryptor,
		auditLogger: auditLogger,
		creditGate:  creditGate,
	}
}

// SuggestDetails uses AI to suggest detail lines based on job title and company name.
func (s *ExperienceDetailSuggestionsService) SuggestDetails(ctx context.Context, userID uuid.UUID, experienceID uuid.UUID, jobTitleOverride, companyNameOverride string) ([]SuggestedDetail, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}
	pgExpID := pgtype.UUID{Bytes: experienceID, Valid: true}

	// 1. Get the experience to use job title and company name.
	experience, err := s.queries.GetWorkExperienceByID(ctx, repository.GetWorkExperienceByIDParams{
		ID:     pgExpID,
		UserID: pgUserID,
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("%w: work experience not found", domain.ErrNotFound)
		}
		return nil, fmt.Errorf("getting work experience: %w", err)
	}

	jobTitle := experience.JobTitle
	if jobTitleOverride != "" {
		jobTitle = jobTitleOverride
	}
	companyName := experience.CompanyName
	if companyNameOverride != "" {
		companyName = companyNameOverride
	}

	// 2. Resolve AI client (BYOK or platform).
	client, platformModel, maxTokens, err := s.resolveAIClient(ctx, userID)
	if err != nil {
		return nil, err
	}

	// 3. Check credits via CreditGate (no-op in OSS, enforced in enterprise).
	isBYOK := true
	userRow, err := s.queries.GetUserByID(ctx, pgUserID)
	if err == nil {
		isBYOK = userRow.AiProvider != "platform"
	}

	operationPrice, err := s.creditGate.Check(ctx, s.queries, pgUserID, "detail_suggestions", isBYOK, experienceDetailSuggestionsFallbackPrice)
	if err != nil {
		return nil, err
	}

	// 5. Resolve the suggest_experience_details prompt template (3-tier fallback).
	template, err := ai.ResolveTemplate(ctx, s.queries, userID, ai.StepSuggestExperienceDetails)
	if err != nil {
		return nil, fmt.Errorf("%w: no active prompt template for suggest_experience_details — run database migrations", domain.ErrValidation)
	}

	// 6. Load existing detail lines for context (to avoid duplicates).
	existingDetails, _ := s.queries.ListExperienceDetailsByExperienceID(ctx, repository.ListExperienceDetailsByExperienceIDParams{
		ExperienceID: pgExpID,
		UserID:       pgUserID,
	})
	existingContents := make([]string, 0, len(existingDetails))
	for _, d := range existingDetails {
		existingContents = append(existingContents, d.Content)
	}
	existingJSON, _ := marshalJSON(existingContents)

	// 7. Fill the template.
	outputLanguage := resolveProfileOutputLanguage(ctx, s.queries, userID)
	prompt := fillTemplate(template.PromptBody, map[string]string{
		"job_title":             jobTitle,
		"company_name":          companyName,
		"existing_details_json": existingJSON,
		"output_language":       outputLanguage.Label,
	})
	prompt += "\n\nLanguage rule: return all generated detail lines in " + outputLanguage.Label + "."

	modelHint := template.ModelHint
	if modelHint == "" {
		modelHint = platformModel
	}

	// 8. Call AI.
	resp, err := client.Complete(ctx, ai.CompletionRequest{
		Model:     modelHint,
		MaxTokens: applyMaxTokens(2000, maxTokens),
		Messages: []ai.Message{
			{
				Role:    "system",
				Content: "You are an expert career coach. Suggest specific responsibilities, tasks, and activities that someone in this role would typically perform. Write in professional third-person-implicit style — no first-person pronouns (I, me, my, we, our). Use precise action verbs (implemented, designed, developed, configured, migrated, optimized, automated, maintained). Do NOT use exaggerated verbs (spearheaded, championed, revolutionized, pioneered). Assume work was performed as part of a team unless stated otherwise. Return ONLY a JSON array of objects with a single field: content. Each content should be a clear, specific statement about what the person did in this role. No markdown, no explanation — just the JSON array.",
			},
			{
				Role:    "user",
				Content: prompt,
			},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("AI detail suggestion generation failed: %w", err)
	}

	// 9. Parse the AI response.
	suggestions, err := parseDetailSuggestionsResponse(resp.Content)
	if err != nil {
		return nil, fmt.Errorf("parsing AI detail suggestions: %w", err)
	}

	// 10. Record credit consumption (no-op in OSS).
	s.creditGate.RecordConsumption(ctx, s.queries, userID, "detail_suggestions", "Experience detail suggestions", resp.InputTokens, resp.OutputTokens, operationPrice)

	_ = s.auditLogger.Log(ctx, audit.Event{
		ActorType:    "user",
		ActorID:      userID,
		ActorEmail:   userRow.Email,
		EventType:    "suggestions",
		Action:       "experience_detail_suggestions.generated",
		ResourceType: "experience_detail",
		ResourceID:   experienceID,
		Metadata: map[string]interface{}{
			"job_title":       jobTitle,
			"company_name":    companyName,
			"count":           len(suggestions),
			"input_tokens":    resp.InputTokens,
			"output_tokens":   resp.OutputTokens,
			"model":           modelHint,
			"template_id":     template.ID.String(),
			"template_source": template.OwnerType,
		},
	})

	slog.Info("experience detail suggestions generated",
		slog.String("user_id", userID.String()),
		slog.String("experience_id", experienceID.String()),
		slog.String("job_title", jobTitle),
		slog.Int("count", len(suggestions)),
	)

	return suggestions, nil
}

// PolishDetail uses AI to rewrite a single detail line into a polished CV bullet point.
func (s *ExperienceDetailSuggestionsService) PolishDetail(ctx context.Context, userID uuid.UUID, experienceID uuid.UUID, detailID uuid.UUID, targetJobTitle string) (*PolishedDetail, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}
	pgExpID := pgtype.UUID{Bytes: experienceID, Valid: true}
	pgDetailID := pgtype.UUID{Bytes: detailID, Valid: true}

	// 1. Get the experience for context.
	experience, err := s.queries.GetWorkExperienceByID(ctx, repository.GetWorkExperienceByIDParams{
		ID:     pgExpID,
		UserID: pgUserID,
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("%w: work experience not found", domain.ErrNotFound)
		}
		return nil, fmt.Errorf("getting work experience: %w", err)
	}

	// 2. Get the detail line.
	detail, err := s.queries.GetExperienceDetailByID(ctx, repository.GetExperienceDetailByIDParams{
		ID:     pgDetailID,
		UserID: pgUserID,
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("%w: experience detail not found", domain.ErrNotFound)
		}
		return nil, fmt.Errorf("getting experience detail: %w", err)
	}

	// 3. Resolve AI client.
	client, platformModel, maxTokens, err := s.resolveAIClient(ctx, userID)
	if err != nil {
		return nil, err
	}

	// 4. Check credits via CreditGate (no-op in OSS, enforced in enterprise).
	isBYOK := true
	userRow, err := s.queries.GetUserByID(ctx, pgUserID)
	if err == nil {
		isBYOK = userRow.AiProvider != "platform"
	}

	operationPrice, err := s.creditGate.Check(ctx, s.queries, pgUserID, "detail_polish", isBYOK, experienceDetailPolishFallbackPrice)
	if err != nil {
		return nil, err
	}

	// 5. Resolve the polish_experience_detail prompt template.
	template, err := ai.ResolveTemplate(ctx, s.queries, userID, ai.StepPolishExperienceDetail)
	if err != nil {
		return nil, fmt.Errorf("%w: no active prompt template for polish_experience_detail — run database migrations", domain.ErrValidation)
	}

	// 6. Fill the template.
	jobTitle := experience.JobTitle
	targetJob := targetJobTitle
	if targetJob == "" {
		targetJob = "a similar role"
	}

	bannedWords := loadGlobalBannedWords(ctx, s.queries)
	outputLanguage := resolveProfileOutputLanguage(ctx, s.queries, userID)

	prompt := fillTemplate(template.PromptBody, map[string]string{
		"raw_content":     detail.Content,
		"job_title":       jobTitle,
		"company_name":    experience.CompanyName,
		"target_job":      targetJob,
		"output_language": outputLanguage.Label,
		"banned_words":    bannedWords,
	})
	prompt += "\n\nLanguage rule: return the final output in " + outputLanguage.Label + "."

	modelHint := template.ModelHint
	if modelHint == "" {
		modelHint = platformModel
	}

	// 7. Call AI.
	resp, err := client.Complete(ctx, ai.CompletionRequest{
		Model:     modelHint,
		MaxTokens: applyMaxTokens(500, maxTokens),
		Messages: []ai.Message{
			{
				Role:    "system",
				Content: `You are an expert CV writer specializing in plain, factual language. You rewrite raw experience details into polished, ATS-friendly CV bullet points. You MUST follow all <compliance_rules> and <banned_vocabulary> constraints in the user message strictly. Before responding, execute the <self_correction_protocol>.`,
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

	// 8. Record credit consumption (no-op in OSS).
	s.creditGate.RecordConsumption(ctx, s.queries, userID, "detail_polish", "Experience detail polish", resp.InputTokens, resp.OutputTokens, operationPrice)

	_ = s.auditLogger.Log(ctx, audit.Event{
		ActorType:    "user",
		ActorID:      userID,
		ActorEmail:   userRow.Email,
		EventType:    "ai",
		Action:       "experience_detail.polished",
		ResourceType: "experience_detail",
		ResourceID:   detailID,
		Metadata: map[string]interface{}{
			"input_tokens":    resp.InputTokens,
			"output_tokens":   resp.OutputTokens,
			"model":           modelHint,
			"template_id":     template.ID.String(),
			"template_source": template.OwnerType,
		},
	})

	slog.Info("experience detail polished",
		slog.String("user_id", userID.String()),
		slog.String("detail_id", detailID.String()),
	)

	return &PolishedDetail{
		Original: detail.Content,
		Polished: polished,
	}, nil
}

// resolveAIClient resolves the AI client for the user (same pattern as suggestions service).
func (s *ExperienceDetailSuggestionsService) resolveAIClient(ctx context.Context, userID uuid.UUID) (ai.Client, string, int, error) {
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

// parseDetailSuggestionsResponse extracts a JSON array of detail suggestions from the AI response.
func parseDetailSuggestionsResponse(content string) ([]SuggestedDetail, error) {
	// Try to parse as-is first.
	var suggestions []SuggestedDetail
	if err := json.Unmarshal([]byte(content), &suggestions); err == nil {
		return suggestions, nil
	}

	// Try extracting JSON from markdown code block.
	cleaned := extractJSONFromMarkdown(content)
	if err := json.Unmarshal([]byte(cleaned), &suggestions); err != nil {
		return nil, fmt.Errorf("could not parse AI response as JSON array: %w", err)
	}

	return suggestions, nil
}
