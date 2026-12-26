// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"sort"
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

// suggestionsFallbackPrice is the fallback cost for accomplishment suggestions when DB lookup fails.
const suggestionsFallbackPrice = "0.0500"

// skillSuggestionsFallbackPrice is the fallback cost for AI skill suggestions when DB lookup fails.
const skillSuggestionsFallbackPrice = "0.0500"

// suggestTagsFallbackPrice is the fallback cost for AI tag suggestions when DB lookup fails.
const suggestTagsFallbackPrice = "0.0100"

// SuggestedSkill holds one AI-generated skill suggestion.
type SuggestedSkill struct {
	Name        string `json:"name"`
	Category    string `json:"category"`
	Proficiency string `json:"proficiency,omitempty"`
}

// SuggestedAccomplishment holds one AI-generated accomplishment suggestion.
type SuggestedAccomplishment struct {
	Description   string   `json:"description"`
	Impact        string   `json:"impact,omitempty"`
	Category      string   `json:"category,omitempty"`
	SuggestedTags []string `json:"suggested_tags,omitempty"`
}

// SuggestionsService handles AI-powered accomplishment suggestions and bulk creation.
type SuggestionsService struct {
	queries     *repository.Queries
	encryptor   *crypto.Encryptor
	auditLogger audit.Logger
	creditGate  CreditGate
}

// NewSuggestionsService creates a new suggestions service.
func NewSuggestionsService(queries *repository.Queries, encryptor *crypto.Encryptor, auditLogger audit.Logger, creditGate CreditGate) *SuggestionsService {
	return &SuggestionsService{
		queries:     queries,
		encryptor:   encryptor,
		auditLogger: auditLogger,
		creditGate:  creditGate,
	}
}

// SuggestAccomplishments uses AI to suggest accomplishments based on optional
// job-title context plus user-selected experience context.
func (s *SuggestionsService) SuggestAccomplishments(ctx context.Context, userID uuid.UUID, jobTitle string, includeJobDescriptions, includeRoleHighlights bool) ([]SuggestedAccomplishment, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}

	// 1. Resolve AI client (BYOK or platform).
	client, platformModel, maxTokens, err := s.resolveAIClient(ctx, userID)
	if err != nil {
		return nil, err
	}

	// 2. Check if using BYOK.
	isBYOK := true
	userRow, err := s.queries.GetUserByID(ctx, pgUserID)
	if err == nil {
		isBYOK = userRow.AiProvider != "platform"
	}

	operationPrice, err := s.creditGate.Check(ctx, s.queries, pgUserID, "suggestions", isBYOK, suggestionsFallbackPrice)
	if err != nil {
		return nil, err
	}

	// 4. Resolve the suggest_accomplishments prompt template (3-tier fallback).
	template, err := ai.ResolveTemplate(ctx, s.queries, userID, ai.StepSuggestAccomplishments)
	if err != nil {
		return nil, fmt.Errorf("resolving suggestions template: %w", err)
	}

	jobTitleForPrompt := jobTitle
	if jobTitleForPrompt == "" {
		jobTitleForPrompt = "(not specified — suggest based on the provided context)"
	}

	jobDescriptionsJSON := "(not included)"
	roleHighlightsJSON := "(not included)"

	if includeJobDescriptions || includeRoleHighlights {
		experiences, _ := s.queries.ListWorkExperiencesByUserID(ctx, pgUserID)

		type expDescriptionSimple struct {
			JobTitle    string `json:"job_title"`
			CompanyName string `json:"company_name"`
			Description string `json:"description,omitempty"`
		}

		type roleHighlightSimple struct {
			JobTitle    string `json:"job_title"`
			CompanyName string `json:"company_name"`
			Content     string `json:"content"`
		}

		experienceByID := make(map[[16]byte]repository.WorkExperience, len(experiences))

		if includeJobDescriptions {
			simpleDescriptions := make([]expDescriptionSimple, 0, len(experiences))
			for _, exp := range experiences {
				experienceByID[exp.ID.Bytes] = exp
				item := expDescriptionSimple{JobTitle: exp.JobTitle, CompanyName: exp.CompanyName}
				if exp.Description.Valid {
					item.Description = exp.Description.String
				}
				simpleDescriptions = append(simpleDescriptions, item)
			}
			jobDescriptionsJSON, _ = marshalJSON(simpleDescriptions)
		} else if includeRoleHighlights {
			for _, exp := range experiences {
				experienceByID[exp.ID.Bytes] = exp
			}
		}

		if includeRoleHighlights {
			details, _ := s.queries.ListAllExperienceDetailsByUserID(ctx, pgUserID)
			simpleHighlights := make([]roleHighlightSimple, 0, len(details))
			for _, detail := range details {
				exp, ok := experienceByID[detail.ExperienceID.Bytes]
				if !ok {
					continue
				}
				simpleHighlights = append(simpleHighlights, roleHighlightSimple{
					JobTitle:    exp.JobTitle,
					CompanyName: exp.CompanyName,
					Content:     detail.Content,
				})
			}
			roleHighlightsJSON, _ = marshalJSON(simpleHighlights)
		}
	}

	// 6. Fill the template.
	bannedWords := loadGlobalBannedWords(ctx, s.queries)
	outputLanguage := resolveProfileOutputLanguage(ctx, s.queries, userID)

	prompt := fillTemplate(template.PromptBody, map[string]string{
		"job_title":                     jobTitleForPrompt,
		"job_descriptions_json":         jobDescriptionsJSON,
		"role_highlights_json":          roleHighlightsJSON,
		"existing_accomplishments_json": "(not included)",
		"output_language":               outputLanguage.Label,
		"banned_words":                  bannedWords,
	})
	prompt += "\n\nLanguage rule: return all descriptions in " + outputLanguage.Label + "."

	modelHint := template.ModelHint
	if modelHint == "" {
		modelHint = platformModel
	}

	// 7. Call AI.
	resp, err := client.Complete(ctx, ai.CompletionRequest{
		Model:     modelHint,
		MaxTokens: applyMaxTokens(2000, maxTokens),
		Messages: []ai.Message{
			{
				Role:    "system",
				Content: "You are an expert career coach. Suggest accomplishments from the provided context. You MUST follow all <compliance_rules> and <banned_vocabulary> constraints in the user message strictly. Return ONLY a JSON array of objects with fields: description, impact, category, suggested_tags. Generate high-quality description text. Do NOT generate impact text (set impact to an empty string). Do NOT generate tags (set suggested_tags to an empty array). category may be one of leadership, technical, process, revenue. No markdown, no explanation — just the JSON array.",
			},
			{
				Role:    "user",
				Content: prompt,
			},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("AI suggestion generation failed: %w", err)
	}

	// 8. Parse the AI response as a JSON array.
	suggestions, err := parseSuggestionsResponse(resp.Content)
	if err != nil {
		return nil, fmt.Errorf("parsing AI suggestions: %w", err)
	}

	// 9. Record credit consumption (no-op in OSS).
	s.creditGate.RecordConsumption(ctx, s.queries, userID, "suggestions", "Accomplishment suggestions", resp.InputTokens, resp.OutputTokens, operationPrice)

	_ = s.auditLogger.Log(ctx, audit.Event{
		ActorType:    "user",
		ActorID:      userID,
		ActorEmail:   userRow.Email,
		EventType:    "suggestions",
		Action:       "suggestions.generated",
		ResourceType: "accomplishment",
		Metadata: map[string]interface{}{
			"job_title":                jobTitle,
			"include_job_descriptions": includeJobDescriptions,
			"include_role_highlights":  includeRoleHighlights,
			"count":                    len(suggestions),
			"input_tokens":             resp.InputTokens,
			"output_tokens":            resp.OutputTokens,
			"model":                    modelHint,
			"template_id":              template.ID.String(),
			"template_source":          template.OwnerType,
		},
	})

	slog.Info("accomplishment suggestions generated",
		slog.String("user_id", userID.String()),
		slog.String("job_title", jobTitle),
		slog.Bool("include_job_descriptions", includeJobDescriptions),
		slog.Bool("include_role_highlights", includeRoleHighlights),
		slog.Int("count", len(suggestions)),
		slog.Int("input_tokens", resp.InputTokens),
		slog.Int("output_tokens", resp.OutputTokens),
		slog.String("template_source", template.OwnerType),
	)

	return suggestions, nil
}

// SuggestSkills uses AI to suggest skills based on the user's work experiences,
// accomplishments, and a target job title. Existing skills are excluded from suggestions.
func (s *SuggestionsService) SuggestSkills(ctx context.Context, userID uuid.UUID, jobTitle string, includeExperiences, includeAccomplishments bool) ([]SuggestedSkill, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}

	// 1. Resolve AI client (BYOK or platform).
	client, platformModel, maxTokens, err := s.resolveAIClient(ctx, userID)
	if err != nil {
		return nil, err
	}

	// 2. Check if using BYOK.
	isBYOK := true
	userRow, err := s.queries.GetUserByID(ctx, pgUserID)
	if err == nil {
		isBYOK = userRow.AiProvider != "platform"
	}

	operationPrice, err := s.creditGate.Check(ctx, s.queries, pgUserID, "skill_suggestions", isBYOK, skillSuggestionsFallbackPrice)
	if err != nil {
		return nil, err
	}

	// 4. Resolve the suggest_skills prompt template (3-tier fallback).
	template, err := ai.ResolveTemplate(ctx, s.queries, userID, ai.StepSuggestSkills)
	if err != nil {
		return nil, fmt.Errorf("resolving skill suggestions template: %w", err)
	}

	// 5. Load context data: existing skills, and optionally experiences + accomplishments.
	existingSkills, _ := s.queries.ListSkillsByUserID(ctx, pgUserID)
	type skillSimple struct {
		Name        string `json:"name"`
		Category    string `json:"category"`
		Proficiency string `json:"proficiency,omitempty"`
	}
	simpleSkills := make([]skillSimple, 0, len(existingSkills))
	for _, sk := range existingSkills {
		item := skillSimple{Name: sk.Name, Category: sk.Category}
		if sk.Proficiency.Valid {
			item.Proficiency = sk.Proficiency.String
		}
		simpleSkills = append(simpleSkills, item)
	}
	existingSkillsJSON, _ := marshalJSON(simpleSkills)

	experiencesJSON := "(not included)"
	if includeExperiences {
		experiences, _ := s.queries.ListWorkExperiencesByUserID(ctx, pgUserID)
		type expSimple struct {
			JobTitle    string `json:"job_title"`
			CompanyName string `json:"company_name"`
			Description string `json:"description,omitempty"`
		}
		simpleExps := make([]expSimple, 0, len(experiences))
		for _, exp := range experiences {
			item := expSimple{JobTitle: exp.JobTitle, CompanyName: exp.CompanyName}
			if exp.Description.Valid {
				item.Description = exp.Description.String
			}
			simpleExps = append(simpleExps, item)
		}
		experiencesJSON, _ = marshalJSON(simpleExps)
	}

	accomplishmentsJSON := "(not included)"
	if includeAccomplishments {
		accomplishments, _ := s.queries.ListAccomplishmentsByUserID(ctx, pgUserID)
		existingAccSimple := accomplishmentsToSimple(accomplishments)
		accomplishmentsJSON, _ = marshalJSON(existingAccSimple)
	}

	jobTitleForPrompt := jobTitle
	if jobTitleForPrompt == "" {
		jobTitleForPrompt = "(not specified — suggest based on the provided context)"
	}

	outputLanguage := resolveProfileOutputLanguage(ctx, s.queries, userID)

	// 6. Fill the template.
	prompt := fillTemplate(template.PromptBody, map[string]string{
		"job_title":            jobTitleForPrompt,
		"experiences_json":     experiencesJSON,
		"accomplishments_json": accomplishmentsJSON,
		"existing_skills_json": existingSkillsJSON,
		"output_language":      outputLanguage.Label,
	})
	prompt += "\n\nLanguage rule: return all skill names in " + outputLanguage.Label + " when language-specific terms are required."

	modelHint := template.ModelHint
	if modelHint == "" {
		modelHint = platformModel
	}

	// 7. Call AI.
	resp, err := client.Complete(ctx, ai.CompletionRequest{
		Model:     modelHint,
		MaxTokens: applyMaxTokens(2000, maxTokens),
		Messages: []ai.Message{
			{
				Role:    "system",
				Content: "You are an expert career coach. Suggest skills that the user should add to their profile based on their work experiences, accomplishments, and the target job title. Return ONLY a JSON array of objects with fields: name, category, proficiency. Category must be one of: technical, soft, tool, certification, language. Proficiency must be one of: beginner, intermediate, advanced, expert. No markdown, no explanation — just the JSON array.",
			},
			{
				Role:    "user",
				Content: prompt,
			},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("AI skill suggestion generation failed: %w", err)
	}

	// 8. Parse the AI response as a JSON array.
	skillSuggestions, err := parseSkillSuggestionsResponse(resp.Content)
	if err != nil {
		return nil, fmt.Errorf("parsing AI skill suggestions: %w", err)
	}

	// 9. Filter out any skills that already exist (case-insensitive).
	existingSet := make(map[string]struct{}, len(existingSkills))
	for _, sk := range existingSkills {
		existingSet[strings.ToLower(sk.Name)] = struct{}{}
	}
	filtered := make([]SuggestedSkill, 0, len(skillSuggestions))
	for _, s := range skillSuggestions {
		if _, exists := existingSet[strings.ToLower(s.Name)]; !exists {
			filtered = append(filtered, s)
		}
	}

	// 10. Record credit consumption (no-op in OSS).
	s.creditGate.RecordConsumption(ctx, s.queries, userID, "skill_suggestions", "Skill suggestions", resp.InputTokens, resp.OutputTokens, operationPrice)

	_ = s.auditLogger.Log(ctx, audit.Event{
		ActorType:    "user",
		ActorID:      userID,
		ActorEmail:   userRow.Email,
		EventType:    "ai",
		Action:       "skills.suggested",
		ResourceType: "skill",
		Metadata: map[string]interface{}{
			"job_title":       jobTitle,
			"count":           len(filtered),
			"input_tokens":    resp.InputTokens,
			"output_tokens":   resp.OutputTokens,
			"model":           modelHint,
			"template_id":     template.ID.String(),
			"template_source": template.OwnerType,
		},
	})

	slog.Info("skill suggestions generated",
		slog.String("user_id", userID.String()),
		slog.String("job_title", jobTitle),
		slog.Int("count", len(filtered)),
		slog.Int("input_tokens", resp.InputTokens),
		slog.Int("output_tokens", resp.OutputTokens),
	)

	return filtered, nil
}

// parseSkillSuggestionsResponse extracts a JSON array of skill suggestions from the AI response.
func parseSkillSuggestionsResponse(content string) ([]SuggestedSkill, error) {
	var suggestions []SuggestedSkill
	if err := json.Unmarshal([]byte(content), &suggestions); err == nil {
		return suggestions, nil
	}

	cleaned := extractJSONFromMarkdown(content)
	if err := json.Unmarshal([]byte(cleaned), &suggestions); err != nil {
		return nil, fmt.Errorf("could not parse AI response as JSON array: %w", err)
	}

	return suggestions, nil
}

// SuggestAccomplishmentTags uses AI to suggest tags for a single accomplishment
// based on its description, impact, and category. It queries the user's existing
// tags from the database and merges them with any extra tags provided by the
// frontend (e.g. unsaved form tags), so the AI can prefer reusing them.
func (s *SuggestionsService) SuggestAccomplishmentTags(ctx context.Context, userID uuid.UUID, description string, impact string, category string, extraExistingTags []string) ([]string, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}

	// 1. Resolve AI client (BYOK or platform).
	client, platformModel, maxTokens, err := s.resolveAIClient(ctx, userID)
	if err != nil {
		return nil, err
	}

	// 2. Check if using BYOK.
	isBYOK := true
	userRow, err := s.queries.GetUserByID(ctx, pgUserID)
	if err == nil {
		isBYOK = userRow.AiProvider != "platform"
	}

	operationPrice, err := s.creditGate.Check(ctx, s.queries, pgUserID, "tag_suggestions", isBYOK, suggestTagsFallbackPrice)
	if err != nil {
		return nil, err
	}

	// 4. Query all existing tags from the user's accomplishments.
	dbTags, err := s.queries.ListDistinctTagsByUserID(ctx, pgUserID)
	if err != nil {
		// Non-fatal: log and continue without existing tags.
		slog.Warn("failed to fetch existing tags for suggestion",
			slog.String("user_id", userID.String()),
			slog.String("error", err.Error()),
		)
		dbTags = nil
	}

	// Merge DB tags with any extra tags from the frontend (dedup).
	existingTagSet := make(map[string]struct{}, len(dbTags)+len(extraExistingTags))
	for _, t := range dbTags {
		existingTagSet[t] = struct{}{}
	}
	for _, t := range extraExistingTags {
		if t != "" {
			existingTagSet[t] = struct{}{}
		}
	}
	existingTagsList := make([]string, 0, len(existingTagSet))
	for t := range existingTagSet {
		existingTagsList = append(existingTagsList, t)
	}
	// Sort for deterministic prompt content.
	sort.Strings(existingTagsList)

	existingTagsStr := "(none yet)"
	if len(existingTagsList) > 0 {
		existingTagsStr = strings.Join(existingTagsList, ", ")
	}

	// 5. Resolve the suggest_accomplishment_tags prompt template (3-tier fallback).
	template, err := ai.ResolveTemplate(ctx, s.queries, userID, ai.StepSuggestAccomplishmentTags)
	if err != nil {
		return nil, fmt.Errorf("%w: no active prompt template for suggest_accomplishment_tags — run database migrations", domain.ErrValidation)
	}

	// 6. Fill the template.
	outputLanguage := resolveProfileOutputLanguage(ctx, s.queries, userID)
	prompt := fillTemplate(template.PromptBody, map[string]string{
		"description":     description,
		"impact":          impact,
		"category":        category,
		"existing_tags":   existingTagsStr,
		"output_language": outputLanguage.Label,
	})
	prompt += "\n\nLanguage rule: return tags in " + outputLanguage.Label + " where applicable."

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
				Content: "You are an expert career coach. Given an accomplishment description, suggest 3-8 concise, relevant tags (lowercase, hyphenated for multi-word). Tags should describe skills, technologies, domains, or themes evident in the accomplishment. IMPORTANT: You are given the user's existing tags — strongly prefer reusing tags from that list when they are relevant. Only invent new tags when none of the existing ones fit. Return ONLY a JSON array of strings. No markdown, no explanation — just the JSON array.",
			},
			{
				Role:    "user",
				Content: prompt,
			},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("AI tag suggestion failed: %w", err)
	}

	// 8. Parse the AI response as a JSON array of strings.
	tags, err := parseTagSuggestionsResponse(resp.Content)
	if err != nil {
		return nil, fmt.Errorf("parsing AI tag suggestions: %w", err)
	}

	// 9. Record credit consumption (no-op in OSS).
	s.creditGate.RecordConsumption(ctx, s.queries, userID, "tag_suggestions", "Accomplishment tag suggestions", resp.InputTokens, resp.OutputTokens, operationPrice)

	_ = s.auditLogger.Log(ctx, audit.Event{
		ActorType:    "user",
		ActorID:      userID,
		ActorEmail:   userRow.Email,
		EventType:    "ai",
		Action:       "accomplishment_tags.suggested",
		ResourceType: "accomplishment",
		Metadata: map[string]interface{}{
			"tag_count":       len(tags),
			"input_tokens":    resp.InputTokens,
			"output_tokens":   resp.OutputTokens,
			"model":           modelHint,
			"template_id":     template.ID.String(),
			"template_source": template.OwnerType,
		},
	})

	slog.Info("accomplishment tags suggested",
		slog.String("user_id", userID.String()),
		slog.Int("tag_count", len(tags)),
	)

	return tags, nil
}

// parseTagSuggestionsResponse extracts a JSON array of tag strings from the AI response.
func parseTagSuggestionsResponse(content string) ([]string, error) {
	var tags []string
	if err := json.Unmarshal([]byte(content), &tags); err == nil {
		return tags, nil
	}

	cleaned := extractJSONFromMarkdown(content)
	if err := json.Unmarshal([]byte(cleaned), &tags); err != nil {
		return nil, fmt.Errorf("could not parse AI response as JSON string array: %w", err)
	}

	return tags, nil
}

// BulkCreateAccomplishments creates multiple accomplishments at once.
// Typically used after the user accepts AI suggestions.
func (s *SuggestionsService) BulkCreateAccomplishments(ctx context.Context, userID uuid.UUID, inputs []CreateAccomplishmentInput) ([]AccomplishmentData, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}

	if len(inputs) == 0 {
		return nil, fmt.Errorf("%w: at least one accomplishment is required", domain.ErrValidation)
	}
	if len(inputs) > 50 {
		return nil, fmt.Errorf("%w: maximum 50 accomplishments per bulk create", domain.ErrValidation)
	}

	// Get the current max sort order.
	maxSortOrder, err := s.queries.GetMaxAccomplishmentSortOrder(ctx, pgUserID)
	if err != nil {
		return nil, fmt.Errorf("getting max sort order: %w", err)
	}

	results := make([]AccomplishmentData, 0, len(inputs))

	for i, input := range inputs {
		params := repository.CreateAccomplishmentParams{
			UserID:      pgUserID,
			Description: input.Description,
			SortOrder:   maxSortOrder + int32(i) + 1,
			Tags:        input.Tags,
		}

		if input.ExperienceID != nil {
			params.ExperienceID = pgtype.UUID{Bytes: *input.ExperienceID, Valid: true}
		}
		if input.Impact != nil {
			params.Impact = pgtype.Text{String: *input.Impact, Valid: *input.Impact != ""}
		}
		if input.Category != nil {
			params.Category = pgtype.Text{String: *input.Category, Valid: *input.Category != ""}
		}

		row, err := s.queries.CreateAccomplishment(ctx, params)
		if err != nil {
			return nil, fmt.Errorf("creating accomplishment %d: %w", i+1, err)
		}

		results = append(results, toAccomplishmentData(row.ID, row.UserID, row.ExperienceID, row.Description, row.Impact, row.Category, row.Tags, row.SortOrder, row.CreatedAt, row.UpdatedAt, row.IsVisible))
	}

	// Best-effort email lookup for audit.
	var actorEmail string
	if u, err := s.queries.GetUserByID(ctx, pgUserID); err == nil {
		actorEmail = u.Email
	}

	_ = s.auditLogger.Log(ctx, audit.Event{
		ActorType:    "user",
		ActorID:      userID,
		ActorEmail:   actorEmail,
		EventType:    "accomplishment",
		Action:       "accomplishment.bulk_created",
		ResourceType: "accomplishment",
		Metadata: map[string]interface{}{
			"count": len(results),
		},
	})

	slog.Info("accomplishments bulk created",
		slog.String("user_id", userID.String()),
		slog.Int("count", len(results)),
	)

	return results, nil
}

// resolveAIClient resolves the AI client for the user (same pattern as cover letter / CV).
func (s *SuggestionsService) resolveAIClient(ctx context.Context, userID uuid.UUID) (ai.Client, string, int, error) {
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

// parseSuggestionsResponse extracts a JSON array of suggestions from the AI response.
func parseSuggestionsResponse(content string) ([]SuggestedAccomplishment, error) {
	// Try to parse as-is first.
	var suggestions []SuggestedAccomplishment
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

// extractJSONFromMarkdown strips markdown code fences from AI output.
func extractJSONFromMarkdown(content string) string {
	// Find the first [ and last ] to extract the JSON array.
	start := -1
	end := -1
	for i, char := range content {
		if char == '[' && start == -1 {
			start = i
		}
		if char == ']' {
			end = i
		}
	}
	if start >= 0 && end > start {
		return content[start : end+1]
	}
	return content
}
