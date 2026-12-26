// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"fmt"
	"log/slog"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/flaircv/flaircv/backend/internal/ai"
	"github.com/flaircv/flaircv/backend/internal/audit"
	"github.com/flaircv/flaircv/backend/internal/crypto"
	"github.com/flaircv/flaircv/backend/internal/domain"
	"github.com/flaircv/flaircv/backend/internal/repository"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// profileSummaryPolishFallbackPrice is the fallback cost if the DB lookup fails.
const profileSummaryPolishFallbackPrice = "0.0100"

// PolishedProfileSummary holds the original and polished versions of a professional summary.
type PolishedProfileSummary struct {
	Original string `json:"original"`
	Polished string `json:"polished"`
}

// ProfileSummaryPolishService handles AI-powered professional summary polishing.
type ProfileSummaryPolishService struct {
	queries     *repository.Queries
	encryptor   *crypto.Encryptor
	auditLogger audit.Logger
	creditGate  CreditGate
}

// NewProfileSummaryPolishService creates a new service.
func NewProfileSummaryPolishService(queries *repository.Queries, encryptor *crypto.Encryptor, auditLogger audit.Logger, creditGate CreditGate) *ProfileSummaryPolishService {
	return &ProfileSummaryPolishService{
		queries:     queries,
		encryptor:   encryptor,
		auditLogger: auditLogger,
		creditGate:  creditGate,
	}
}

// PolishProfileSummary uses AI to rewrite a professional summary into a polished version.
// If inlineSummary is non-empty, that text is polished directly. Otherwise the summary
// is loaded from the user's profile. When includeExperiences is true, the user's work
// experiences are fetched and included as context for the AI.
func (s *ProfileSummaryPolishService) PolishProfileSummary(ctx context.Context, userID uuid.UUID, inlineSummary string, includeExperiences bool) (*PolishedProfileSummary, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}

	var summary string

	if inlineSummary != "" {
		summary = inlineSummary
	} else {
		profileRow, err := s.queries.GetProfileByUserID(ctx, pgUserID)
		if err != nil {
			if err == pgx.ErrNoRows && !includeExperiences {
				return nil, fmt.Errorf("%w: profile not found", domain.ErrNotFound)
			} else if err != nil && err != pgx.ErrNoRows {
				return nil, fmt.Errorf("loading profile: %w", err)
			}
		}
		if profileRow.ProfessionalSummary.Valid && profileRow.ProfessionalSummary.String != "" {
			summary = profileRow.ProfessionalSummary.String
		} else if !includeExperiences {
			return nil, fmt.Errorf("%w: profile has no professional summary to polish", domain.ErrValidation)
		}
		// When includeExperiences is true and summary is empty, the AI will
		// generate a summary purely from the work experience context.
	}

	// Build experience context if requested.
	experiencesText := ""
	if includeExperiences {
		text, expErr := s.buildExperiencesContext(ctx, pgUserID)
		if expErr != nil {
			slog.Warn("failed to load experiences for summary polish, continuing without",
				slog.String("user_id", userID.String()),
				slog.String("error", expErr.Error()),
			)
		} else {
			experiencesText = text
		}
	}

	// Resolve AI client (BYOK or platform).
	client, platformModel, maxTokens, err := s.resolveAIClient(ctx, userID)
	if err != nil {
		return nil, err
	}

	// Determine AI provider mode and resolve price.
	isBYOK := true
	userRow, err := s.queries.GetUserByID(ctx, pgUserID)
	if err == nil {
		isBYOK = userRow.AiProvider != "platform"
	}

	operationPrice, err := s.creditGate.Check(ctx, s.queries, pgUserID, "profile_summary_polish", isBYOK, profileSummaryPolishFallbackPrice)
	if err != nil {
		return nil, err
	}

	// Resolve the polish_profile_summary prompt template (3-tier fallback).
	template, err := ai.ResolveTemplate(ctx, s.queries, userID, ai.StepPolishProfileSummary)
	if err != nil {
		return nil, fmt.Errorf("%w: no active prompt template for polish_profile_summary — run database migrations", domain.ErrValidation)
	}

	bannedWords := loadGlobalBannedWords(ctx, s.queries)
	outputLanguage := resolveProfileOutputLanguage(ctx, s.queries, userID)

	prompt := fillTemplate(template.PromptBody, map[string]string{
		"summary":         summary,
		"experiences":     experiencesText,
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
		MaxTokens: applyMaxTokens(800, maxTokens),
		Messages: []ai.Message{
			{
				Role:    "system",
				Content: `You are an expert CV writer specializing in plain, factual language and competency-based professional summaries. Your goal is to describe work areas without using fluff, cliches, or corporate buzzwords. You MUST follow all <compliance_rules> and <banned_vocabulary> constraints in the user message strictly. Before responding, execute the <self_correction_protocol>.`,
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
	s.creditGate.RecordConsumption(ctx, s.queries, userID, "profile_summary_polish", "Profile summary polish", resp.InputTokens, resp.OutputTokens, operationPrice)

	_ = s.auditLogger.Log(ctx, audit.Event{
		ActorType:    "user",
		ActorID:      userID,
		ActorEmail:   userRow.Email,
		EventType:    "ai",
		Action:       "profile_summary.polished",
		ResourceType: "profile",
		ResourceID:   userID,
		Metadata: map[string]interface{}{
			"input_tokens":    resp.InputTokens,
			"output_tokens":   resp.OutputTokens,
			"model":           modelHint,
			"template_id":     template.ID.String(),
			"template_source": template.OwnerType,
		},
	})

	slog.Info("profile summary polished",
		slog.String("user_id", userID.String()),
	)

	return &PolishedProfileSummary{
		Original: summary,
		Polished: polished,
	}, nil
}

// buildExperiencesContext loads the user's work experiences and formats them as
// context text for the AI prompt. Only descriptions are included — company names,
// job titles, and dates are deliberately omitted because the profile summary prompt
// is skills-based and must not reference specific employers or roles.
// Total years of professional experience is calculated from the dates and included
// so the AI can reference it using the exact numeric value.
// Returns an empty string if the user has no experiences with descriptions.
func (s *ProfileSummaryPolishService) buildExperiencesContext(ctx context.Context, pgUserID pgtype.UUID) (string, error) {
	experiences, err := s.queries.ListWorkExperiencesByUserID(ctx, pgUserID)
	if err != nil {
		return "", fmt.Errorf("loading work experiences: %w", err)
	}

	if len(experiences) == 0 {
		return "", nil
	}

	var b strings.Builder
	hasContent := false
	for _, exp := range experiences {
		if exp.Description.Valid && exp.Description.String != "" {
			if !hasContent {
				b.WriteString("\nExperience descriptions (extract skills and competencies, do NOT copy verbatim or reference specific employers):\n")
				hasContent = true
			}
			b.WriteString("- ")
			b.WriteString(exp.Description.String)
			b.WriteString("\n")
		}
	}

	if !hasContent {
		return "", nil
	}

	// Calculate total years of professional experience from dates.
	if totalYears := calculateTotalExperienceYears(experiences); totalYears > 0 {
		b.WriteString(fmt.Sprintf("\n[METADATA] total_years=%d\n", totalYears))
	}

	return b.String(), nil
}

// parseExperienceDate attempts to extract a year (and optionally month) from
// free-text date strings like "2020", "Jun 2020", "2020-06-15", "06/2020".
// Returns a time.Time set to the 1st of the resolved month/year, and true if
// parsing succeeded.
func parseExperienceDate(raw string) (time.Time, bool) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return time.Time{}, false
	}

	// Try ISO format: "2020-06-15" or "2020-06"
	for _, layout := range []string{"2006-01-02", "2006-01"} {
		if t, err := time.Parse(layout, s); err == nil {
			return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC), true
		}
	}

	// Try "MM/YYYY"
	if t, err := time.Parse("01/2006", s); err == nil {
		return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC), true
	}

	// Try "Mon YYYY" / "January YYYY"
	for _, layout := range []string{"Jan 2006", "January 2006"} {
		if t, err := time.Parse(layout, s); err == nil {
			return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC), true
		}
	}

	// Bare year: "2020"
	re := regexp.MustCompile(`^\d{4}$`)
	if re.MatchString(s) {
		if y, err := strconv.Atoi(s); err == nil && y >= 1950 && y <= 2100 {
			return time.Date(y, time.January, 1, 0, 0, 0, 0, time.UTC), true
		}
	}

	return time.Time{}, false
}

// calculateTotalExperienceYears computes the total non-overlapping years of
// professional experience from a list of work experiences. Overlapping periods
// are merged so they are not double-counted. Returns 0 if no dates can be parsed.
func calculateTotalExperienceYears(experiences []repository.WorkExperience) int {
	type span struct{ start, end time.Time }
	var spans []span

	now := time.Now().UTC()

	for _, exp := range experiences {
		start, okStart := parseExperienceDate(exp.StartDate)
		if !okStart {
			continue
		}

		var end time.Time
		if exp.EndDate.Valid && exp.EndDate.String != "" {
			parsed, okEnd := parseExperienceDate(exp.EndDate.String)
			if !okEnd {
				end = now
			} else {
				end = parsed
			}
		} else {
			// No end date means currently employed.
			end = now
		}

		if end.Before(start) {
			continue
		}

		spans = append(spans, span{start: start, end: end})
	}

	if len(spans) == 0 {
		return 0
	}

	// Sort spans by start date.
	for i := 1; i < len(spans); i++ {
		for j := i; j > 0 && spans[j].start.Before(spans[j-1].start); j-- {
			spans[j], spans[j-1] = spans[j-1], spans[j]
		}
	}

	// Merge overlapping spans.
	merged := []span{spans[0]}
	for _, s := range spans[1:] {
		last := &merged[len(merged)-1]
		if s.start.Before(last.end) || s.start.Equal(last.end) {
			if s.end.After(last.end) {
				last.end = s.end
			}
		} else {
			merged = append(merged, s)
		}
	}

	// Sum total duration.
	var totalMonths int
	for _, s := range merged {
		months := (s.end.Year()-s.start.Year())*12 + int(s.end.Month()-s.start.Month())
		if months > 0 {
			totalMonths += months
		}
	}

	return totalMonths / 12
}

// resolveAIClient resolves the AI client for the user (same pattern as other AI services).
func (s *ProfileSummaryPolishService) resolveAIClient(ctx context.Context, userID uuid.UUID) (ai.Client, string, int, error) {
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
