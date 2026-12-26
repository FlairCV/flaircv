// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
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

// coverLetterFallbackPrice is the fallback cost for cover letter generation when no DB row exists.
const coverLetterFallbackPrice = "0.1500"

// CoverLetterResult holds the result of cover letter generation.
type CoverLetterResult struct {
	JobApplicationID uuid.UUID
	Content          string
	ModelUsed        string
	InputTokens      int
	OutputTokens     int
}

// CoverLetterService handles AI-powered cover letter generation.
// It reuses the job's company research and selected accomplishments from CV generation.
type CoverLetterService struct {
	queries     *repository.Queries
	encryptor   *crypto.Encryptor
	auditLogger audit.Logger
	creditGate  CreditGate
}

// NewCoverLetterService creates a new cover letter service.
func NewCoverLetterService(queries *repository.Queries, encryptor *crypto.Encryptor, auditLogger audit.Logger, creditGate CreditGate) *CoverLetterService {
	return &CoverLetterService{
		queries:     queries,
		encryptor:   encryptor,
		auditLogger: auditLogger,
		creditGate:  creditGate,
	}
}

// GenerateCoverLetter generates a cover letter for a job application.
// Requires a completed CV generation (so company research + accomplishment selection exist).
func (s *CoverLetterService) GenerateCoverLetter(ctx context.Context, userID uuid.UUID, jobID uuid.UUID) (*CoverLetterResult, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}
	pgJobID := pgtype.UUID{Bytes: jobID, Valid: true}

	// 1. Load the job application.
	job, err := s.queries.GetJobApplicationByID(ctx, repository.GetJobApplicationByIDParams{
		ID:     pgJobID,
		UserID: pgUserID,
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("%w: job application not found", domain.ErrNotFound)
		}
		return nil, fmt.Errorf("loading job application: %w", err)
	}

	// 2. Verify a CV has been generated (status must be completed).
	if job.Status != "completed" {
		return nil, fmt.Errorf("%w: CV generation must be completed before generating a cover letter", domain.ErrValidation)
	}

	// 3. Resolve AI client (BYOK or platform).
	client, platformModel, maxTokens, err := s.resolveAIClient(ctx, userID)
	if err != nil {
		return nil, err
	}

	// 4. Check if using BYOK (always true in OSS, checked for credit deduction).
	isBYOK := true
	userRow, err := s.queries.GetUserByID(ctx, pgUserID)
	if err == nil {
		isBYOK = userRow.AiProvider != "platform"
	}
	operationPrice, err := s.creditGate.Check(ctx, s.queries, pgUserID, "cover_letter", isBYOK, coverLetterFallbackPrice)
	if err != nil {
		return nil, err
	}

	// 6. Resolve the cover letter prompt template (3-tier fallback).
	template, err := ai.ResolveTemplate(ctx, s.queries, userID, ai.StepCoverLetter)
	if err != nil {
		return nil, fmt.Errorf("resolving cover letter template: %w", err)
	}

	// 7. Build context from existing data (no PII sent to the AI).
	companyResearch := "{}"
	if job.CompanyResearch != nil {
		companyResearch = string(job.CompanyResearch)
	}

	accomplishments, _ := s.queries.ListAccomplishmentsByUserID(ctx, pgUserID)
	// Accomplishments hidden from generated CVs are kept out of cover letters too.
	accomplishments = visibleAccomplishments(accomplishments)
	accomplishmentsSimple := accomplishmentsToSimple(accomplishments)
	accomplishmentsJSON, _ := marshalJSON(accomplishmentsSimple)

	jobDescription := ""
	if job.JobDescription.Valid {
		jobDescription = job.JobDescription.String
	}

	// 8. Fill the template — profile data is NOT sent to the AI.
	outputLanguage := resolveProfileOutputLanguage(ctx, s.queries, userID)
	prompt := fillTemplate(template.PromptBody, map[string]string{
		"job_title":                     job.JobTitle.String,
		"company_name":                  job.CompanyName.String,
		"company_research_json":         companyResearch,
		"selected_accomplishments_json": accomplishmentsJSON,
		"todays_date":                   time.Now().Format("2006-01-02"),
		"job_description":               jobDescription,
		"output_language":               outputLanguage.Label,
	})
	prompt += "\n\nLanguage rule: write the full cover letter in " + outputLanguage.Label + "."

	modelHint := template.ModelHint
	if modelHint == "" {
		modelHint = platformModel // empty for BYOK → ai client picks its own provider default.
	}

	// 9. Call AI.
	resp, err := client.Complete(ctx, ai.CompletionRequest{
		Model:     modelHint,
		MaxTokens: applyMaxTokens(2000, maxTokens),
		Messages: []ai.Message{
			{
				Role: "system",
				Content: "You are an expert career coach who writes compelling, tailored cover letters. " +
					"Write in a professional but personable tone using first person. " +
					"Use precise, technically accurate language — avoid exaggerated verbs like spearheaded, championed, revolutionized, or pioneered unless the data explicitly supports them. " +
					"Prefer factual verbs: implemented, designed, developed, configured, migrated, optimized, automated. No buzzwords or marketing tone.\n\n" +
					"SENDER DETAILS — the application will inject real user data after generation. Use these exact markers:\n" +
					"- {{SENDER_NAME}} for the sender's full name\n" +
					"- {{SENDER_EMAIL}} for the sender's email\n" +
					"- {{SENDER_PHONE}} for the sender's phone number\n" +
					"- {{SENDER_ADDRESS}} for the sender's address\n" +
					"- {{SENDER_LINKEDIN}} for the sender's LinkedIn URL\n\n" +
					"CRITICAL RULES:\n" +
					"- NEVER use bracket placeholders like [Your Name], [Date], [Hiring Manager], etc.\n" +
					"- Use the exact {{MARKER}} tokens listed above for all sender personal details.\n" +
					"- The date is provided in the prompt in ISO format (YYYY-MM-DD) — write it in the letter using the conventional long date format of " + outputLanguage.Label + ".\n" +
					"- Write EVERY part of the letter in " + outputLanguage.Label + ", including the greeting and sign-off. Use the standard professional greeting of that language addressed to the hiring team (the equivalent of 'Dear Hiring Team,').\n" +
					"- Start the letter with a sender header block using the markers, then the date, then the greeting.\n" +
					"- Sign off with {{SENDER_NAME}}.",
			},
			{
				Role:    "user",
				Content: prompt,
			},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("AI cover letter generation failed: %w", err)
	}

	// 10. Post-process: inject real user details into the AI output.
	profile, _ := s.queries.GetProfileByUserID(ctx, pgUserID)
	coverLetterText := s.injectSenderDetails(resp.Content, profile, userID)

	// 11. Store the cover letter.
	err = s.queries.UpdateJobApplicationCoverLetter(ctx, repository.UpdateJobApplicationCoverLetterParams{
		ID:                 pgJobID,
		UserID:             pgUserID,
		CoverLetterContent: pgtype.Text{String: coverLetterText, Valid: true},
	})
	if err != nil {
		return nil, fmt.Errorf("storing cover letter: %w", err)
	}

	// 12. Record credit consumption (no-op in OSS).
	s.creditGate.RecordConsumption(ctx, s.queries, userID, "cover_letter", "Cover letter generation", resp.InputTokens, resp.OutputTokens, operationPrice)

	_ = s.auditLogger.Log(ctx, audit.Event{
		ActorType:    "user",
		ActorID:      userID,
		ActorEmail:   userRow.Email,
		EventType:    "cover_letter",
		Action:       "cover_letter.generated",
		ResourceType: "job_application",
		ResourceID:   jobID,
		Metadata: map[string]interface{}{
			"input_tokens":    resp.InputTokens,
			"output_tokens":   resp.OutputTokens,
			"model":           modelHint,
			"template_id":     template.ID.String(),
			"template_source": template.OwnerType,
		},
	})

	slog.Info("cover letter generated",
		slog.String("user_id", userID.String()),
		slog.String("job_id", jobID.String()),
		slog.Int("input_tokens", resp.InputTokens),
		slog.Int("output_tokens", resp.OutputTokens),
	)

	return &CoverLetterResult{
		JobApplicationID: jobID,
		Content:          coverLetterText,
		ModelUsed:        modelHint,
		InputTokens:      resp.InputTokens,
		OutputTokens:     resp.OutputTokens,
	}, nil
}

// GetCoverLetter retrieves the stored cover letter for a job application.
func (s *CoverLetterService) GetCoverLetter(ctx context.Context, userID uuid.UUID, jobID uuid.UUID) (*CoverLetterResult, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}
	pgJobID := pgtype.UUID{Bytes: jobID, Valid: true}

	row, err := s.queries.GetJobApplicationCoverLetter(ctx, repository.GetJobApplicationCoverLetterParams{
		ID:     pgJobID,
		UserID: pgUserID,
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("%w: job application not found", domain.ErrNotFound)
		}
		return nil, fmt.Errorf("loading cover letter: %w", err)
	}

	if !row.CoverLetterContent.Valid || row.CoverLetterContent.String == "" {
		return nil, fmt.Errorf("%w: no cover letter has been generated for this application", domain.ErrNotFound)
	}

	return &CoverLetterResult{
		JobApplicationID: uuidFromPgtype(row.ID),
		Content:          row.CoverLetterContent.String,
	}, nil
}

// injectSenderDetails replaces {{SENDER_*}} markers in the AI-generated cover letter
// with real user data. Lines containing a marker whose value is empty are removed entirely,
// so the letter reads naturally even when optional fields (phone, address, etc.) are missing.
func (s *CoverLetterService) injectSenderDetails(text string, profile repository.GetProfileByUserIDRow, userID uuid.UUID) string {
	name := ""
	if len(profile.EncryptedName) > 0 {
		if v, err := s.encryptor.Decrypt(profile.EncryptedName, userID); err == nil {
			name = v
		}
	}
	phone := ""
	if len(profile.EncryptedPhone) > 0 {
		if v, err := s.encryptor.Decrypt(profile.EncryptedPhone, userID); err == nil {
			phone = v
		}
	}
	address := ""
	if len(profile.EncryptedAddress) > 0 {
		if v, err := s.encryptor.Decrypt(profile.EncryptedAddress, userID); err == nil {
			address = v
		}
	}
	linkedin := ""
	if profile.LinkedinUrl.Valid {
		linkedin = profile.LinkedinUrl.String
	}

	// Markers that always have a value — replace directly.
	result := strings.ReplaceAll(text, "{{SENDER_EMAIL}}", profile.Email)

	// Markers that may be empty — replace if present, remove the line if not.
	optionalMarkers := map[string]string{
		"{{SENDER_NAME}}":     name,
		"{{SENDER_PHONE}}":    phone,
		"{{SENDER_ADDRESS}}":  address,
		"{{SENDER_LINKEDIN}}": linkedin,
	}

	for marker, value := range optionalMarkers {
		if value != "" {
			result = strings.ReplaceAll(result, marker, value)
		} else {
			// Remove entire lines that contain only this marker (with optional whitespace).
			var cleaned []string
			for _, line := range strings.Split(result, "\n") {
				if strings.TrimSpace(line) == marker {
					continue // drop the line
				}
				// Also replace inline occurrences (e.g. "Sincerely,\n{{SENDER_NAME}}").
				cleaned = append(cleaned, strings.ReplaceAll(line, marker, ""))
			}
			result = strings.Join(cleaned, "\n")
		}
	}

	return result
}

// resolveAIClient resolves the AI client for the user (same as CVGenerationService).
func (s *CoverLetterService) resolveAIClient(ctx context.Context, userID uuid.UUID) (ai.Client, string, int, error) {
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

// marshalJSON is a helper to marshal data to JSON string.
func marshalJSON(v interface{}) (string, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return "[]", err
	}
	return string(b), nil
}
