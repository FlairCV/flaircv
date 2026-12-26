// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/flaircv/flaircv/backend/internal/ai"
	"github.com/flaircv/flaircv/backend/internal/crypto"
	"github.com/flaircv/flaircv/backend/internal/doctools"
	"github.com/flaircv/flaircv/backend/internal/domain"
	"github.com/flaircv/flaircv/backend/internal/repository"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// MaxCVUploadSize is the maximum allowed file size for CV uploads (10 MB).
const MaxCVUploadSize = 10 * 1024 * 1024

// Allowed MIME types for CV uploads.
var allowedCVContentTypes = map[string]bool{
	"application/pdf":    true,
	"application/msword": true,
	"application/vnd.openxmlformats-officedocument.wordprocessingml.document": true,
}

// CVImportData holds the result of a CV import operation.
type CVImportData struct {
	ID                    uuid.UUID
	Filename              string
	FileSize              int
	ContentType           string
	Status                string
	ErrorMessage          string
	ParsedData            json.RawMessage
	DetectedLanguageCode  string
	DetectedLanguageLabel string
	AIModelUsed           string
	InputTokens           int
	OutputTokens          int
	CreatedAt             time.Time
}

// CVImportParsedData represents the AI-extracted structured data from a CV.
type CVImportParsedData struct {
	Name                string                   `json:"name,omitempty"`
	Email               string                   `json:"email,omitempty"`
	Phone               string                   `json:"phone,omitempty"`
	ProfessionalSummary string                   `json:"professional_summary,omitempty"`
	LinkedinURL         string                   `json:"linkedin_url,omitempty"`
	GithubURL           string                   `json:"github_url,omitempty"`
	PortfolioURL        string                   `json:"portfolio_url,omitempty"`
	DetectedLanguage    string                   `json:"detected_language,omitempty"`
	WorkExperiences     []CVImportWorkExperience `json:"work_experiences,omitempty"`
	Education           []CVImportEducation      `json:"education,omitempty"`
	Certifications      []CVImportCertification  `json:"certifications,omitempty"`
	Skills              []CVImportSkill          `json:"skills,omitempty"`
	Accomplishments     []CVImportAccomplishment `json:"accomplishments,omitempty"`
	CustomSections      []CVImportCustomSection  `json:"custom_sections,omitempty"`
}

// CVImportWorkExperience is a parsed work experience from the CV.
// Nullable fields use *string because the AI may return null (e.g. end_date for current positions).
type CVImportWorkExperience struct {
	Company         string   `json:"company"`
	Title           string   `json:"title"`
	StartDate       *string  `json:"start_date,omitempty"`
	EndDate         *string  `json:"end_date,omitempty"`
	Location        *string  `json:"location,omitempty"`
	Description     *string  `json:"description,omitempty"`
	Accomplishments []string `json:"accomplishments,omitempty"`
}

// CVImportEducation is a parsed education entry from the CV.
// Nullable fields use *string because the AI may return null.
type CVImportEducation struct {
	Institution     string  `json:"institution"`
	Degree          *string `json:"degree,omitempty"`
	Field           *string `json:"field,omitempty"`
	StartDate       *string `json:"start_date,omitempty"`
	EndDate         *string `json:"end_date,omitempty"`
	IsCertification bool    `json:"is_certification,omitempty"`
}

// CVImportCertification is a parsed certification, license, or professional credential from the CV.
// These are mapped to the education table with is_certification=true during confirmation.
type CVImportCertification struct {
	Name        string  `json:"name"`
	IssuingBody *string `json:"issuing_body,omitempty"`
	Date        *string `json:"date,omitempty"`
}

// CVImportSkill is a parsed skill from the CV.
type CVImportSkill struct {
	Name     string  `json:"name"`
	Category *string `json:"category,omitempty"`
}

// CVImportAccomplishment is a standalone accomplishment extracted from the CV
// (e.g. from a "Key Achievements" or "Accomplishments" section not tied to a specific role).
type CVImportAccomplishment struct {
	Description string   `json:"description"`
	Impact      *string  `json:"impact,omitempty"`
	Category    *string  `json:"category,omitempty"`
	Tags        []string `json:"tags,omitempty"`
}

// CVImportCustomSection is a non-standard CV section detected during parsing
// (e.g. "Projects", "Publications", "Awards", "Languages", "Volunteer Work").
type CVImportCustomSection struct {
	Title   string                       `json:"title"`
	Entries []CVImportCustomSectionEntry `json:"entries,omitempty"`
}

// CVImportCustomSectionEntry is a single entry within a custom CV section.
type CVImportCustomSectionEntry struct {
	Title       *string `json:"title,omitempty"`
	Subtitle    *string `json:"subtitle,omitempty"`
	Description *string `json:"description,omitempty"`
	StartDate   *string `json:"start_date,omitempty"`
	EndDate     *string `json:"end_date,omitempty"`
	URL         *string `json:"url,omitempty"`
}

// ConfirmCVImportResult holds the counts of records created during confirmation.
type ConfirmCVImportResult struct {
	Experiences          int `json:"experiences"`
	DetailLines          int `json:"detail_lines"`
	Skills               int `json:"skills"`
	Education            int `json:"education"`
	Certifications       int `json:"certifications"`
	Accomplishments      int `json:"accomplishments"`
	CustomSections       int `json:"custom_sections"`
	CustomSectionEntries int `json:"custom_section_entries"`
}

// CVImportService handles CV file upload, parsing, and import.
type CVImportService struct {
	queries   *repository.Queries
	encryptor *crypto.Encryptor
	doctools  *doctools.Client
}

// NewCVImportService creates a new CV import service.
func NewCVImportService(queries *repository.Queries, encryptor *crypto.Encryptor, dt *doctools.Client) *CVImportService {
	return &CVImportService{
		queries:   queries,
		encryptor: encryptor,
		doctools:  dt,
	}
}

// ImportCV uploads a CV file, extracts text, and kicks off async AI parsing.
// Returns immediately with status "parsing" — the frontend polls GET /import-cv/{id}
// until the status changes to "parsed" or "failed".
func (s *CVImportService) ImportCV(ctx context.Context, userID uuid.UUID, filename string, fileSize int, contentType string, fileData io.Reader) (*CVImportData, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}

	// Validate content type.
	if !allowedCVContentTypes[contentType] {
		return nil, fmt.Errorf("%w: unsupported file type — upload a PDF, DOC, or DOCX file", domain.ErrValidation)
	}

	// Validate file size.
	if fileSize > MaxCVUploadSize {
		return nil, fmt.Errorf("%w: file size exceeds 10 MB limit", domain.ErrValidation)
	}

	// Read file into memory.
	fileBytes, err := io.ReadAll(io.LimitReader(fileData, MaxCVUploadSize+1))
	if err != nil {
		return nil, fmt.Errorf("reading uploaded file: %w", err)
	}
	if len(fileBytes) > MaxCVUploadSize {
		return nil, fmt.Errorf("%w: file size exceeds 10 MB limit", domain.ErrValidation)
	}

	// Create the import record.
	importRow, err := s.queries.CreateCVImport(ctx, repository.CreateCVImportParams{
		UserID:      pgUserID,
		Filename:    filename,
		FileSize:    int32(len(fileBytes)),
		ContentType: contentType,
	})
	if err != nil {
		return nil, fmt.Errorf("creating CV import record: %w", err)
	}

	importID := importRow.ID

	// Update status to parsing.
	_ = s.queries.UpdateCVImportParsing(ctx, repository.UpdateCVImportParsingParams{
		ID:     importID,
		UserID: pgUserID,
	})

	// Extract text from file (fast, synchronous).
	extractedText, err := s.extractText(ctx, fileBytes, contentType)
	if err != nil {
		_ = s.queries.UpdateCVImportFailed(ctx, repository.UpdateCVImportFailedParams{
			ID:           importID,
			UserID:       pgUserID,
			ErrorMessage: pgtype.Text{String: fmt.Sprintf("text extraction failed: %s", err.Error()), Valid: true},
		})
		return nil, fmt.Errorf("extracting text from %s: %w", contentType, err)
	}

	if strings.TrimSpace(extractedText) == "" {
		_ = s.queries.UpdateCVImportFailed(ctx, repository.UpdateCVImportFailedParams{
			ID:           importID,
			UserID:       pgUserID,
			ErrorMessage: pgtype.Text{String: "no text could be extracted from the file", Valid: true},
		})
		return nil, fmt.Errorf("%w: no text could be extracted from the uploaded file — the PDF may be image-based", domain.ErrValidation)
	}

	// Clean the extracted text to reduce token count for the AI.
	extractedText = cleanExtractedText(extractedText)

	// Strip known PII (name, email, phone, address) from the text before
	// sending to the AI provider. Profile fields that the user has not
	// filled in are silently skipped.
	extractedText = s.stripProfilePII(ctx, userID, extractedText)

	// Resolve AI client and prompt template synchronously (validates config before returning).
	aiClient, platformModel, maxTokens, err := s.resolveAIClient(ctx, userID)
	if err != nil {
		_ = s.queries.UpdateCVImportFailed(ctx, repository.UpdateCVImportFailedParams{
			ID:           importID,
			UserID:       pgUserID,
			ErrorMessage: pgtype.Text{String: fmt.Sprintf("AI client error: %s", err.Error()), Valid: true},
		})
		return nil, err
	}

	template, err := ai.ResolveTemplate(ctx, s.queries, userID, ai.StepParseCVUpload)
	if err != nil {
		_ = s.queries.UpdateCVImportFailed(ctx, repository.UpdateCVImportFailedParams{
			ID:           importID,
			UserID:       pgUserID,
			ErrorMessage: pgtype.Text{String: fmt.Sprintf("template error: %s", err.Error()), Valid: true},
		})
		return nil, fmt.Errorf("resolving parse_cv_upload template: %w", err)
	}

	model := template.ModelHint
	if model == "" {
		model = platformModel
	}

	// Launch AI parsing in a background goroutine.
	// Uses a detached context so it is not cancelled when the HTTP request finishes.
	// Pass the raw template body — parseWithAI handles chunking and fills {{cv_text_raw}} per chunk.
	go s.parseWithAI(context.Background(), userID, importID, pgUserID, extractedText, aiClient, model, maxTokens, template.PromptBody)

	// Return immediately with "parsing" status — frontend polls for completion.
	return &CVImportData{
		ID:          uuidFromPgtype(importID),
		Filename:    filename,
		FileSize:    len(fileBytes),
		ContentType: contentType,
		Status:      "parsing",
		CreatedAt:   importRow.CreatedAt.Time,
	}, nil
}

// cvParseSystemPrompt is the base system prompt for single-pass CV parsing.
const cvParseSystemPrompt = "You are a CV parser. Respond with ONLY a JSON object (not an array, not wrapped in markdown). " +
	"Schema: {name, email, phone, professional_summary, linkedin_url, github_url, portfolio_url, detected_language, " +
	"work_experiences: [{company, title, start_date, end_date, location, description, accomplishments: []}], " +
	"education: [{institution, degree, field, start_date, end_date}], " +
	"certifications: [{name, issuing_body, date}], " +
	"skills: [{name, category}], " +
	"accomplishments: [{description, impact, category, tags: []}], " +
	"custom_sections: [{title, entries: [{title, subtitle, description, start_date, end_date, url}]}]}. " +
	"Classification rules are critical. " +
	"For work_experiences: description is a short role summary only when an explicit summary/narrative sentence exists for that role; accomplishments is an array of role bullets/responsibilities/achievements for that role. " +
	"Role-summary detection: a plain sentence/paragraph immediately under a role header (and before bullet markers) is description, not an accomplishment. " +
	"If no explicit role summary exists, leave description empty/null and put all role content into accomplishments. Do NOT invent, infer, or synthesize a summary from bullets. " +
	"Do NOT promote the first bullet (or any bullet fragment) into description. " +
	"Preserve full bullet meaning: do not truncate, split mid-phrase, or rewrite into partial sentences. " +
	"Do NOT convert description text into accomplishments. Keep description and accomplishments separated when both exist. " +
	"Do NOT put skill lists inside work_experiences.description or work_experiences.accomplishments. " +
	"Any line introduced by a skills/tools/technologies heading (for example skills, technical skills, core skills, tools, technologies, tech stack, competencies, expertise, proficient in) must be extracted into top-level skills even when shown inside a job block. " +
	"If a role section has labels like Responsibilities, Duties, Experience, Projects, Achievement, Achievements, Results, treat their bullets/text as that role's accomplishments. " +
	"The top-level accomplishments array is ONLY for standalone achievements not tied to any single role (for example a separate Key Achievements section outside work history). " +
	"Never duplicate text across categories. If content belongs to a role, keep it in that role and not in top-level accomplishments. " +
	"For education: ONLY academic degrees (Bachelor's, Master's, PhD, Associate's, Diploma, etc.) go into the education array. Do NOT put certifications or licenses in education. " +
	"For certifications: ALL certifications, licenses, and professional credentials go into the top-level certifications array — NOT into education. " +
	"Use name for the credential name (for example PMP, ITIL 4 Foundation, AWS Solutions Architect), issuing_body for the granting organization (for example PMI, Axelos, AWS), and date for the year obtained. " +
	"Dates: preserve original precision (year-only, month+year, or full date). Do NOT pad year-only dates with -01-01. Current positions: end_date = null. " +
	"If only one date is shown for an education entry or certification, set start_date to that date and end_date to null. " +
	"Parse compact single-line work headers that combine dates, company, and title using separators such as dash, colon, slash, or pipe. " +
	"Strip bullet symbols/prefixes from extracted text. Omit empty fields. " +
	"For custom_sections: any CV section that does NOT fit into work_experiences, education, certifications, skills, or accomplishments must be extracted into custom_sections. " +
	"Common examples include Projects, Publications, Awards, Honors, Languages, Volunteer Work, Interests, Hobbies, Patents, Presentations, Professional Memberships, Community Involvement, Open Source Contributions, and any other non-standard section. " +
	"Each custom section has a title (the section heading from the CV) and an array of entries. " +
	"For each entry: use title for the main item name, subtitle for a secondary label (organization, role, publisher, etc.), description for details or bullet points joined into a paragraph, start_date and end_date for any dates, and url for any link. " +
	"If a section has simple list items (for example Languages: English, French, German), create one entry per item with title set to the item text. " +
	"Do NOT discard any CV section — if it does not fit the standard categories, it MUST go into custom_sections."

// cvParseChunkSystemPrompt is used when parsing individual chunks of a long CV.
// It adds instructions about partial content and cross-page entries.
const cvParseChunkSystemPrompt = cvParseSystemPrompt + " " +
	"IMPORTANT: You are parsing a SECTION of a longer CV, not the full document. " +
	"Extract ALL information visible in this section, even if entries appear to be cut off at the beginning or end. " +
	"If a job or entry seems to start mid-way (e.g. you see accomplishments/bullets without a preceding job title), " +
	"still include them — use whatever context is available (company name, title) or mark the company/title as \"(continued from previous section)\" if truly unknown. " +
	"Do NOT omit entries just because they seem incomplete."

// parseWithAI runs the AI parsing in a background goroutine and updates the DB on completion.
// For long CVs that exceed maxSinglePassLen, the text is split into overlapping chunks,
// each chunk is parsed separately, and the results are merged with deduplication.
func (s *CVImportService) parseWithAI(ctx context.Context, userID uuid.UUID, importID pgtype.UUID, pgUserID pgtype.UUID, extractedText string, aiClient ai.Client, model string, maxTokens int, promptTemplate string) {
	startTime := time.Now()

	chunks := splitIntoChunks(extractedText)

	var (
		mergedData        CVImportParsedData
		totalInputTokens  int
		totalOutputTokens int
		lastModel         string
	)

	for i, chunk := range chunks {
		chunkPrompt := fillTemplate(promptTemplate, map[string]string{
			"cv_text_raw": chunk,
		})

		// Use the chunk-aware system prompt when there are multiple chunks.
		sysPrompt := cvParseSystemPrompt
		if len(chunks) > 1 {
			sysPrompt = cvParseChunkSystemPrompt
		}

		parsedData, resp, err := s.parseChunkWithAI(ctx, userID, aiClient, model, maxTokens, sysPrompt, chunkPrompt)
		if err != nil {
			_ = s.queries.UpdateCVImportFailed(ctx, repository.UpdateCVImportFailedParams{
				ID:           importID,
				UserID:       pgUserID,
				ErrorMessage: pgtype.Text{String: fmt.Sprintf("AI parsing failed on chunk %d/%d: %s", i+1, len(chunks), err.Error()), Valid: true},
			})
			slog.Error("CV import AI parsing failed",
				slog.String("user_id", userID.String()),
				slog.Int("chunk", i+1),
				slog.Int("total_chunks", len(chunks)),
				slog.Duration("elapsed", time.Since(startTime)),
				slog.String("error", err.Error()),
			)
			return
		}

		totalInputTokens += resp.InputTokens
		totalOutputTokens += resp.OutputTokens
		lastModel = resp.Model

		if i == 0 {
			mergedData = *parsedData
		} else {
			mergeCVImportData(&mergedData, parsedData)
		}

		slog.Info("CV chunk parsed",
			slog.String("user_id", userID.String()),
			slog.Int("chunk", i+1),
			slog.Int("total_chunks", len(chunks)),
			slog.Int("experiences_so_far", len(mergedData.WorkExperiences)),
		)
	}

	// If the main parse returned no standalone accomplishments, send a second
	// focused AI call with the CV text, asking the AI to extract only accomplishments.
	if len(mergedData.Accomplishments) == 0 {
		recovered, recoveryResp, err := s.recoverAccomplishmentsWithAI(ctx, userID, aiClient, model, maxTokens, extractedText, &mergedData)
		if err != nil {
			slog.Warn("CV accomplishment recovery AI call failed",
				slog.String("user_id", userID.String()),
				slog.String("import_id", uuidFromPgtype(importID).String()),
				slog.String("error", err.Error()),
			)
		} else if len(recovered) > 0 {
			mergedData.Accomplishments = recovered
			totalInputTokens += recoveryResp.InputTokens
			totalOutputTokens += recoveryResp.OutputTokens
		}
	}

	parsedJSON, _ := json.Marshal(mergedData)

	detected := normalizeLanguage(mergedData.DetectedLanguage)

	// Update record with parsed data.
	_ = s.queries.UpdateCVImportParsed(ctx, repository.UpdateCVImportParsedParams{
		ID:                    importID,
		UserID:                pgUserID,
		ParsedData:            parsedJSON,
		DetectedLanguageCode:  pgtype.Text{String: detected.Code, Valid: detected.Code != ""},
		DetectedLanguageLabel: pgtype.Text{String: detected.Label, Valid: detected.Label != ""},
		AiModelUsed:           pgtype.Text{String: lastModel, Valid: lastModel != ""},
		InputTokens:           int32(totalInputTokens),
		OutputTokens:          int32(totalOutputTokens),
	})

	if detected.Code != "" {
		_ = s.queries.SetDetectedCVLanguage(ctx, repository.SetDetectedCVLanguageParams{
			ID:                      pgUserID,
			DetectedCvLanguageCode:  detected.Code,
			DetectedCvLanguageLabel: detected.Label,
		})
	}

	// Count per-experience detail lines (accomplishments under each role).
	totalDetailLines := 0
	for _, exp := range mergedData.WorkExperiences {
		totalDetailLines += len(exp.Accomplishments)
	}

	slog.Info("CV parsed successfully",
		slog.String("user_id", userID.String()),
		slog.String("import_id", uuidFromPgtype(importID).String()),
		slog.Duration("ai_elapsed", time.Since(startTime)),
		slog.Int("chunks", len(chunks)),
		slog.Int("experiences", len(mergedData.WorkExperiences)),
		slog.Int("detail_lines", totalDetailLines),
		slog.Int("accomplishments", len(mergedData.Accomplishments)),
		slog.Int("skills", len(mergedData.Skills)),
		slog.Int("education", len(mergedData.Education)),
	)
}

// parseChunkWithAI sends a single chunk to the AI and returns the parsed data.
// Retries up to 2 times on failure.
func (s *CVImportService) parseChunkWithAI(ctx context.Context, userID uuid.UUID, aiClient ai.Client, model string, maxTokens int, systemPrompt, prompt string) (*CVImportParsedData, *ai.CompletionResponse, error) {
	var parsedData CVImportParsedData
	var resp *ai.CompletionResponse
	const maxAttempts = 2

	for attempt := 1; attempt <= maxAttempts; attempt++ {
		var aiErr error
		resp, aiErr = aiClient.Complete(ctx, ai.CompletionRequest{
			Model:       model,
			MaxTokens:   applyMaxTokens(8000, maxTokens),
			Temperature: 0,
			Messages: []ai.Message{
				{Role: "system", Content: systemPrompt},
				{Role: "user", Content: prompt},
			},
		})
		if aiErr != nil {
			if attempt < maxAttempts {
				slog.Warn("CV import AI call failed, retrying",
					slog.String("user_id", userID.String()),
					slog.Int("attempt", attempt),
					slog.String("error", aiErr.Error()),
				)
				continue
			}
			return nil, nil, fmt.Errorf("AI call failed: %w", aiErr)
		}

		// Try to parse AI response as JSON.
		if err := unmarshalCVImportJSON(resp.Content, &parsedData); err != nil {
			snippet := resp.Content
			if len(snippet) > 500 {
				snippet = snippet[:500] + "... (truncated)"
			}
			slog.Warn("CV import AI returned invalid JSON",
				slog.String("user_id", userID.String()),
				slog.Int("attempt", attempt),
				slog.String("raw_response_snippet", snippet),
				slog.String("parse_error", err.Error()),
			)
			if attempt < maxAttempts {
				continue
			}
			return nil, nil, fmt.Errorf("AI returned invalid JSON after %d attempts", maxAttempts)
		}
		// Successfully parsed — break out of retry loop.
		break
	}

	return &parsedData, resp, nil
}

// cvAccomplishmentRecoverySystemPrompt is the system prompt used when the
// initial CV parse returned no accomplishments. The user prompt body comes
// from the "recover_accomplishments" prompt template stored in the database.
const cvAccomplishmentRecoverySystemPrompt = "You are a CV parser. " +
	"Extract all accomplishments from the text provided. " +
	"Return ONLY valid JSON: " +
	`{"accomplishments": [{"description": "..."}]}` +
	" Do not wrap JSON in markdown code blocks."

// accomplishmentRecoveryResponse is the simple structure returned by the
// accomplishment recovery AI call.
type accomplishmentRecoveryResponse struct {
	Accomplishments []CVImportAccomplishment `json:"accomplishments"`
}

// recoverAccomplishmentsWithAI sends a second, focused AI call when the initial
// parse returned no standalone accomplishments. It resolves the "recover_accomplishments"
// prompt template, fills it with the CV text, and asks the AI to extract accomplishments.
// Recovered accomplishments are deduplicated against work experience bullets.
func (s *CVImportService) recoverAccomplishmentsWithAI(ctx context.Context, userID uuid.UUID, aiClient ai.Client, model string, maxTokens int, extractedText string, firstPassData *CVImportParsedData) ([]CVImportAccomplishment, *ai.CompletionResponse, error) {
	tmpl, err := ai.ResolveTemplate(ctx, s.queries, userID, ai.StepRecoverAccomplishments)
	if err != nil {
		return nil, nil, fmt.Errorf("resolving recover_accomplishments template: %w", err)
	}

	if tmpl.ModelHint != "" {
		model = tmpl.ModelHint
	}

	// Strip lines the first pass already captured (experience details, skills,
	// etc.) so the LLM sees a smaller, focused input.
	filteredText := stripFirstPassContent(extractedText, firstPassData)

	prompt := fillTemplate(tmpl.PromptBody, map[string]string{
		"cv_text_raw": filteredText,
	})

	const maxAttempts = 2
	var recovery accomplishmentRecoveryResponse
	var resp *ai.CompletionResponse

	for attempt := 1; attempt <= maxAttempts; attempt++ {
		var aiErr error
		resp, aiErr = aiClient.Complete(ctx, ai.CompletionRequest{
			Model:       model,
			MaxTokens:   applyMaxTokens(2000, maxTokens),
			Temperature: 0,
			Messages: []ai.Message{
				{Role: "system", Content: cvAccomplishmentRecoverySystemPrompt},
				{Role: "user", Content: prompt},
			},
		})
		if aiErr != nil {
			if attempt < maxAttempts {
				slog.Warn("CV accomplishment recovery AI call failed, retrying",
					slog.String("user_id", userID.String()),
					slog.Int("attempt", attempt),
					slog.String("error", aiErr.Error()),
				)
				continue
			}
			return nil, nil, fmt.Errorf("accomplishment recovery AI call failed: %w", aiErr)
		}

		if err := unmarshalAccomplishmentRecoveryJSON(resp.Content, &recovery); err != nil {
			snippet := resp.Content
			if len(snippet) > 500 {
				snippet = snippet[:500] + "... (truncated)"
			}
			if attempt < maxAttempts {
				slog.Warn("CV accomplishment recovery returned invalid JSON, retrying",
					slog.String("user_id", userID.String()),
					slog.Int("attempt", attempt),
					slog.String("parse_error", err.Error()),
					slog.String("raw_response_snippet", snippet),
				)
				continue
			}
			return nil, nil, fmt.Errorf("accomplishment recovery returned invalid JSON after %d attempts", maxAttempts)
		}
		break
	}

	// Deduplicate recovered accomplishments against work experience bullets
	// to avoid duplicating items the first pass correctly placed under roles.
	var deduped []CVImportAccomplishment
	for _, acc := range recovery.Accomplishments {
		desc := strings.TrimSpace(acc.Description)
		if desc == "" {
			continue
		}
		if isAccomplishmentInExperiences(firstPassData.WorkExperiences, desc) {
			continue
		}
		deduped = append(deduped, acc)
	}

	return deduped, resp, nil
}

// isAccomplishmentInExperiences checks whether a description already appears
// as a bullet in any work experience entry (first-60-char normalised prefix match).
func isAccomplishmentInExperiences(experiences []CVImportWorkExperience, description string) bool {
	normDesc := normalizeForMatch(truncateStr(description, 60))
	for _, exp := range experiences {
		for _, bullet := range exp.Accomplishments {
			if normalizeForMatch(truncateStr(bullet, 60)) == normDesc {
				return true
			}
		}
	}
	return false
}

// stripFirstPassContent removes lines from the raw CV text that the first parse
// pass already captured as experience detail bullets, skills, or education entries.
// This reduces the input size and noise for the recovery prompt so the LLM can
// focus on finding genuine standalone accomplishments it hasn't seen yet.
//
// Matching uses word-overlap: a CV line is considered "already captured" if at
// least 60% of its significant words (3+ chars) appear in any first-pass bullet.
// This handles cases where the AI slightly rephrased the text during extraction.
func stripFirstPassContent(rawText string, firstPass *CVImportParsedData) string {
	// Collect all first-pass content as word sets for overlap matching.
	var knownSets []map[string]struct{}

	addKnown := func(text string) {
		ws := extractSignificantWords(text)
		if len(ws) >= 2 {
			knownSets = append(knownSets, ws)
		}
	}

	for _, exp := range firstPass.WorkExperiences {
		for _, bullet := range exp.Accomplishments {
			addKnown(bullet)
		}
		if exp.Description != nil && *exp.Description != "" {
			addKnown(*exp.Description)
		}
	}

	for _, sk := range firstPass.Skills {
		addKnown(sk.Name)
	}

	lines := strings.Split(rawText, "\n")
	var kept []string
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			kept = append(kept, line)
			continue
		}

		// Strip common bullet prefixes before matching.
		cleaned := stripBulletPrefix(trimmed)
		lineWords := extractSignificantWords(cleaned)

		// Short lines (fewer than 2 significant words) — keep them (headers, dates, etc.)
		if len(lineWords) < 2 {
			kept = append(kept, line)
			continue
		}

		if isLineInKnownSets(lineWords, knownSets) {
			continue // skip — already captured by first pass
		}
		kept = append(kept, line)
	}

	return strings.Join(kept, "\n")
}

// stripBulletPrefix removes common bullet markers and numbering from the start of a line.
func stripBulletPrefix(s string) string {
	// Unicode and ASCII bullet markers.
	for _, prefix := range []string{"- ", "– ", "— ", "• ", "* ", "● ", "○ ", "▪ ", "▸ ", "► "} {
		if strings.HasPrefix(s, prefix) {
			return strings.TrimSpace(s[len(prefix):])
		}
	}
	// Numbered prefixes like "1. ", "12) ", "1) ".
	if len(s) > 2 {
		for i, ch := range s {
			if ch >= '0' && ch <= '9' {
				continue
			}
			if (ch == '.' || ch == ')') && i > 0 && i < len(s)-1 && s[i+1] == ' ' {
				return strings.TrimSpace(s[i+2:])
			}
			break
		}
	}
	return s
}

// extractSignificantWords splits text into lowercase words of 3+ characters,
// filtering out short words (a, an, in, of, to, the, for, and, etc.)
// that add noise to overlap matching.
func extractSignificantWords(text string) map[string]struct{} {
	words := strings.Fields(strings.ToLower(text))
	result := make(map[string]struct{}, len(words))
	for _, w := range words {
		// Strip trailing punctuation.
		w = strings.TrimRight(w, ".,;:!?()[]{}\"'")
		if len(w) >= 3 {
			result[w] = struct{}{}
		}
	}
	return result
}

// isLineInKnownSets returns true if at least 60% of the line's significant words
// appear in any single known set (a first-pass bullet, description, or skill).
func isLineInKnownSets(lineWords map[string]struct{}, knownSets []map[string]struct{}) bool {
	if len(lineWords) == 0 {
		return false
	}
	for _, known := range knownSets {
		overlap := 0
		for w := range lineWords {
			if _, found := known[w]; found {
				overlap++
			}
		}
		// 60% overlap threshold: if most of the line's words appear in a known
		// bullet, the line was already captured (even if slightly rephrased).
		if float64(overlap)/float64(len(lineWords)) >= 0.6 {
			return true
		}
	}
	return false
}

// unmarshalAccomplishmentRecoveryJSON attempts multiple strategies to parse the
// accomplishment recovery AI response. It handles:
// 1. Direct parse as accomplishmentRecoveryResponse
// 2. Extraction from markdown code blocks / balanced braces
// 3. Plain JSON array of strings: ["accomplishment 1", "accomplishment 2"]
// 4. Plain JSON array of objects: [{"description": "..."}]
func unmarshalAccomplishmentRecoveryJSON(content string, out *accomplishmentRecoveryResponse) error {
	// Strategy 1: direct parse as {"accomplishments": [...]}.
	if err := json.Unmarshal([]byte(content), out); err == nil && len(out.Accomplishments) > 0 {
		return nil
	}

	// Strategy 2: extract from markdown / balanced braces.
	cleaned := extractJSON(content)
	if err := json.Unmarshal([]byte(cleaned), out); err == nil && len(out.Accomplishments) > 0 {
		return nil
	}

	// Strategy 3: AI returned a plain array of strings: ["desc1", "desc2"].
	var plainStrings []string
	if err := json.Unmarshal([]byte(cleaned), &plainStrings); err == nil && len(plainStrings) > 0 {
		for _, s := range plainStrings {
			if strings.TrimSpace(s) != "" {
				out.Accomplishments = append(out.Accomplishments, CVImportAccomplishment{Description: s})
			}
		}
		return nil
	}
	// Also try original content for plain array.
	if err := json.Unmarshal([]byte(content), &plainStrings); err == nil && len(plainStrings) > 0 {
		for _, s := range plainStrings {
			if strings.TrimSpace(s) != "" {
				out.Accomplishments = append(out.Accomplishments, CVImportAccomplishment{Description: s})
			}
		}
		return nil
	}

	// Strategy 4: AI returned an array of objects: [{"description": "..."}].
	var objArray []CVImportAccomplishment
	if err := json.Unmarshal([]byte(cleaned), &objArray); err == nil && len(objArray) > 0 {
		out.Accomplishments = objArray
		return nil
	}
	if err := json.Unmarshal([]byte(content), &objArray); err == nil && len(objArray) > 0 {
		out.Accomplishments = objArray
		return nil
	}

	return fmt.Errorf("could not parse accomplishment recovery response")
}

// mergeCVImportData merges data from a subsequent chunk into the accumulated result.
// It deduplicates work experiences, education, and skills to avoid entries appearing
// twice when chunks overlap.
func mergeCVImportData(dst, src *CVImportParsedData) {
	// Profile-level fields: keep the first non-empty value.
	if dst.Name == "" {
		dst.Name = src.Name
	}
	if dst.Email == "" {
		dst.Email = src.Email
	}
	if dst.Phone == "" {
		dst.Phone = src.Phone
	}
	if dst.ProfessionalSummary == "" {
		dst.ProfessionalSummary = src.ProfessionalSummary
	}
	if dst.LinkedinURL == "" {
		dst.LinkedinURL = src.LinkedinURL
	}
	if dst.GithubURL == "" {
		dst.GithubURL = src.GithubURL
	}
	if dst.PortfolioURL == "" {
		dst.PortfolioURL = src.PortfolioURL
	}

	// Merge work experiences — deduplicate by company+title+start_date.
	for _, srcExp := range src.WorkExperiences {
		if idx := findMatchingExperience(dst.WorkExperiences, srcExp); idx >= 0 {
			// Merge accomplishments from duplicate into existing entry.
			dst.WorkExperiences[idx].Accomplishments = mergeStringSlices(
				dst.WorkExperiences[idx].Accomplishments,
				srcExp.Accomplishments,
			)
			// Fill in missing fields from the duplicate.
			if dst.WorkExperiences[idx].Description == nil && srcExp.Description != nil {
				dst.WorkExperiences[idx].Description = srcExp.Description
			}
			if dst.WorkExperiences[idx].Location == nil && srcExp.Location != nil {
				dst.WorkExperiences[idx].Location = srcExp.Location
			}
			if dst.WorkExperiences[idx].EndDate == nil && srcExp.EndDate != nil {
				dst.WorkExperiences[idx].EndDate = srcExp.EndDate
			}
		} else {
			// Skip entries that are clearly continuation placeholders.
			if strings.Contains(srcExp.Company, "(continued") {
				// Try to attach accomplishments to the last experience in dst.
				if len(dst.WorkExperiences) > 0 {
					last := &dst.WorkExperiences[len(dst.WorkExperiences)-1]
					last.Accomplishments = mergeStringSlices(last.Accomplishments, srcExp.Accomplishments)
				}
			} else {
				dst.WorkExperiences = append(dst.WorkExperiences, srcExp)
			}
		}
	}

	// Merge education — deduplicate by institution+degree.
	for _, srcEdu := range src.Education {
		if !hasMatchingEducation(dst.Education, srcEdu) {
			dst.Education = append(dst.Education, srcEdu)
		}
	}

	// Merge skills — deduplicate by name (case-insensitive).
	for _, srcSkill := range src.Skills {
		if !hasMatchingSkill(dst.Skills, srcSkill) {
			dst.Skills = append(dst.Skills, srcSkill)
		}
	}

	// Merge certifications — deduplicate by name (case-insensitive).
	for _, srcCert := range src.Certifications {
		if !hasMatchingCertification(dst.Certifications, srcCert) {
			dst.Certifications = append(dst.Certifications, srcCert)
		}
	}

	// Merge standalone accomplishments — deduplicate by description similarity.
	for _, srcAcc := range src.Accomplishments {
		if !hasMatchingAccomplishment(dst.Accomplishments, srcAcc) {
			dst.Accomplishments = append(dst.Accomplishments, srcAcc)
		}
	}

	// Merge custom sections — deduplicate by title (case-insensitive), merge entries within same section.
	for _, srcSec := range src.CustomSections {
		if strings.TrimSpace(srcSec.Title) == "" {
			continue
		}
		if idx := findMatchingCustomSection(dst.CustomSections, srcSec); idx >= 0 {
			// Merge entries into the existing section, deduplicating by title+description prefix.
			for _, srcEntry := range srcSec.Entries {
				if !hasMatchingCustomSectionEntry(dst.CustomSections[idx].Entries, srcEntry) {
					dst.CustomSections[idx].Entries = append(dst.CustomSections[idx].Entries, srcEntry)
				}
			}
		} else {
			dst.CustomSections = append(dst.CustomSections, srcSec)
		}
	}
}

// findMatchingExperience returns the index of a matching work experience in the
// slice, or -1 if no match. Matches on normalised company+title, optionally
// reinforced by overlapping start dates.
func findMatchingExperience(existing []CVImportWorkExperience, candidate CVImportWorkExperience) int {
	candidateKey := normalizeForMatch(candidate.Company) + "|" + normalizeForMatch(candidate.Title)
	for i, exp := range existing {
		existingKey := normalizeForMatch(exp.Company) + "|" + normalizeForMatch(exp.Title)
		if existingKey == candidateKey {
			return i
		}
		// Also match if company matches and start dates match (title might differ slightly).
		if normalizeForMatch(exp.Company) == normalizeForMatch(candidate.Company) &&
			exp.StartDate != nil && candidate.StartDate != nil &&
			*exp.StartDate == *candidate.StartDate {
			return i
		}
	}
	return -1
}

// hasMatchingEducation checks if an education entry already exists (by institution+degree).
func hasMatchingEducation(existing []CVImportEducation, candidate CVImportEducation) bool {
	for _, edu := range existing {
		if normalizeForMatch(edu.Institution) == normalizeForMatch(candidate.Institution) {
			// Same institution — check degree if both present.
			if edu.Degree != nil && candidate.Degree != nil {
				if normalizeForMatch(*edu.Degree) == normalizeForMatch(*candidate.Degree) {
					return true
				}
			} else if edu.Degree == nil && candidate.Degree == nil {
				return true
			}
		}
	}
	return false
}

// hasMatchingCertification checks if a certification already exists (case-insensitive name match).
func hasMatchingCertification(existing []CVImportCertification, candidate CVImportCertification) bool {
	candidateName := normalizeForMatch(candidate.Name)
	for _, cert := range existing {
		if normalizeForMatch(cert.Name) == candidateName {
			return true
		}
	}
	return false
}

// hasMatchingSkill checks if a skill already exists (case-insensitive name match).
func hasMatchingSkill(existing []CVImportSkill, candidate CVImportSkill) bool {
	candidateName := normalizeForMatch(candidate.Name)
	for _, skill := range existing {
		if normalizeForMatch(skill.Name) == candidateName {
			return true
		}
	}
	return false
}

// hasMatchingAccomplishment checks if a standalone accomplishment already exists
// by comparing the first 60 characters of the description (normalised).
func hasMatchingAccomplishment(existing []CVImportAccomplishment, candidate CVImportAccomplishment) bool {
	candidatePrefix := normalizeForMatch(truncateStr(candidate.Description, 60))
	for _, acc := range existing {
		if normalizeForMatch(truncateStr(acc.Description, 60)) == candidatePrefix {
			return true
		}
	}
	return false
}

// findMatchingCustomSection returns the index of a section in existing with the same title
// (case-insensitive), or -1 if not found.
func findMatchingCustomSection(existing []CVImportCustomSection, candidate CVImportCustomSection) int {
	candidateTitle := normalizeForMatch(candidate.Title)
	for i, sec := range existing {
		if normalizeForMatch(sec.Title) == candidateTitle {
			return i
		}
	}
	return -1
}

// hasMatchingCustomSectionEntry checks whether an entry with the same title+description
// prefix already exists in the slice.
func hasMatchingCustomSectionEntry(existing []CVImportCustomSectionEntry, candidate CVImportCustomSectionEntry) bool {
	candidateKey := normalizeForMatch(derefStr(candidate.Title)) + "|" + normalizeForMatch(truncateStr(derefStr(candidate.Description), 60))
	for _, e := range existing {
		key := normalizeForMatch(derefStr(e.Title)) + "|" + normalizeForMatch(truncateStr(derefStr(e.Description), 60))
		if key == candidateKey {
			return true
		}
	}
	return false
}

// mergeStringSlices merges two string slices, skipping duplicates (normalised comparison).
func mergeStringSlices(dst, src []string) []string {
	seen := make(map[string]bool, len(dst))
	for _, s := range dst {
		seen[normalizeForMatch(s)] = true
	}
	for _, s := range src {
		if !seen[normalizeForMatch(s)] {
			dst = append(dst, s)
			seen[normalizeForMatch(s)] = true
		}
	}
	return dst
}

// normalizeForMatch lowercases and trims a string for fuzzy matching.
func normalizeForMatch(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

// truncateStr returns the first n characters of s (or all of s if shorter).
func truncateStr(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}

// unmarshalCVImportJSON attempts multiple strategies to parse the AI response:
// 1. Direct parse as object
// 2. Extract from markdown code blocks / balanced braces
// 3. Unwrap array-wrapped response: [{...}] → {...}
func unmarshalCVImportJSON(content string, out *CVImportParsedData) error {
	// Strategy 1: direct parse.
	if err := json.Unmarshal([]byte(content), out); err == nil {
		return nil
	}

	// Strategy 2: extract from markdown / balanced braces.
	cleaned := extractJSON(content)
	if err := json.Unmarshal([]byte(cleaned), out); err == nil {
		return nil
	}

	// Strategy 3: AI sometimes wraps in an array [{...}].
	var arr []CVImportParsedData
	if err := json.Unmarshal([]byte(cleaned), &arr); err == nil && len(arr) > 0 {
		*out = arr[0]
		return nil
	}
	// Also try the original content for array.
	if err := json.Unmarshal([]byte(content), &arr); err == nil && len(arr) > 0 {
		*out = arr[0]
		return nil
	}

	return fmt.Errorf("could not parse AI response as CVImportParsedData")
}

// maxSinglePassLen is the maximum text length that can be parsed in a single
// AI call. CVs shorter than this are processed in one shot (no chunking).
const maxSinglePassLen = 32000 // ~8000 tokens

// chunkOverlapLines is the number of lines of overlap between consecutive
// chunks to ensure entries that span a chunk boundary are captured by at
// least one chunk.
const chunkOverlapLines = 40

// stripProfilePII removes known PII values (name, email, phone, address) from
// the extracted CV text so they are not sent to the AI provider. If the user has
// filled in their profile, those fields are used for stripping. Empty profile
// fields are silently skipped.
func (s *CVImportService) stripProfilePII(ctx context.Context, userID uuid.UUID, text string) string {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}

	row, err := s.queries.GetProfileByUserID(ctx, pgUserID)
	if err != nil {
		slog.Warn("could not fetch profile for PII stripping, skipping",
			slog.String("user_id", userID.String()),
			slog.String("error", err.Error()),
		)
		return text
	}

	// Decrypt the encrypted PII fields.
	name, _ := s.encryptor.Decrypt(row.EncryptedName, userID)
	phone, _ := s.encryptor.Decrypt(row.EncryptedPhone, userID)
	address, _ := s.encryptor.Decrypt(row.EncryptedAddress, userID)
	email := row.Email

	return redactPIIValues(text, name, email, phone, address)
}

// redactPIIValues replaces each non-empty PII value in text with an empty
// string. This is a pure function that enables straightforward unit testing.
func redactPIIValues(text string, values ...string) string {
	for _, v := range values {
		v = strings.TrimSpace(v)
		if v == "" {
			continue
		}
		text = strings.ReplaceAll(text, v, "")
	}
	return text
}

// cleanExtractedText normalises raw PDF/DOCX text to reduce token count:
// - collapses runs of 3+ blank lines into 2
// - trims trailing whitespace per line
// No hard truncation — chunking is handled by splitIntoChunks().
func cleanExtractedText(text string) string {
	lines := strings.Split(text, "\n")

	// Pass 1: Trim each line (both leading and trailing whitespace)
	// and collapse runs of blank lines to at most one.
	var trimmed []string
	blankRun := 0
	for _, line := range lines {
		t := strings.TrimSpace(line)
		if t == "" {
			blankRun++
			if blankRun <= 1 {
				trimmed = append(trimmed, "")
			}
			continue
		}
		blankRun = 0
		trimmed = append(trimmed, t)
	}

	// Pass 2: Rejoin wrapped lines. pdftotext often breaks long lines
	// at the PDF's internal column width. If the previous line does NOT
	// look like it ends a block (no trailing colon, not a heading, not a
	// bullet marker, etc.) and the current line starts with a lowercase
	// letter or continues mid-sentence, join them.
	var out []string
	for i, line := range trimmed {
		if line == "" {
			out = append(out, "")
			continue
		}
		if i > 0 && len(out) > 0 && out[len(out)-1] != "" {
			prev := out[len(out)-1]
			if shouldJoinLines(prev, line) {
				out[len(out)-1] = prev + " " + line
				continue
			}
		}
		out = append(out, line)
	}

	return strings.TrimSpace(strings.Join(out, "\n"))
}

// shouldJoinLines returns true when the current line looks like a continuation
// of the previous line (e.g. pdftotext wrapped a long sentence across two lines).
func shouldJoinLines(prev, cur string) bool {
	if prev == "" || cur == "" {
		return false
	}

	// Previous line ends with a character that signals end-of-block — don't join.
	lastChar := prev[len(prev)-1]
	switch lastChar {
	case ':', '.', '!', '?', ')', ']', '}':
		return false
	}

	// Current line starts with a bullet marker or uppercase section header — don't join.
	firstRune, _ := utf8.DecodeRuneInString(cur)
	if firstRune == '-' || firstRune == '*' || firstRune == '•' || firstRune == '–' || firstRune == '►' {
		return false
	}

	// If current line starts with a lowercase letter, it's very likely a continuation.
	if firstRune >= 'a' && firstRune <= 'z' {
		return true
	}

	// If previous line ends mid-word with a hyphen (word wrap), join.
	if lastChar == '-' && len(prev) > 1 && prev[len(prev)-2] >= 'a' && prev[len(prev)-2] <= 'z' {
		return true
	}

	return false
}

// splitIntoChunks divides the CV text into chunks that each fit within
// maxSinglePassLen characters. Chunks overlap by chunkOverlapLines lines
// so that entries spanning a boundary are fully visible to at least one chunk.
//
// Splitting prefers page-marker boundaries ("--- Page N ---") when possible
// so jobs that start on one page and continue on the next stay together.
func splitIntoChunks(text string) []string {
	if len(text) <= maxSinglePassLen {
		return []string{text}
	}

	lines := strings.Split(text, "\n")

	var chunks []string
	start := 0

	for start < len(lines) {
		// Find how many lines we can fit within maxSinglePassLen.
		charCount := 0
		end := start
		for end < len(lines) {
			lineLen := len(lines[end]) + 1 // +1 for newline
			if charCount+lineLen > maxSinglePassLen && end > start {
				break
			}
			charCount += lineLen
			end++
		}

		// Try to break at the last page marker within the range for a cleaner split.
		bestBreak := end
		for j := end - 1; j > start+len(lines)/4; j-- {
			if strings.HasPrefix(lines[j], "--- Page ") {
				bestBreak = j
				break
			}
		}
		if bestBreak < end {
			end = bestBreak
		}

		chunk := strings.Join(lines[start:end], "\n")
		chunks = append(chunks, strings.TrimSpace(chunk))

		// Advance with overlap so cross-boundary entries are captured.
		nextStart := end - chunkOverlapLines
		if nextStart <= start {
			nextStart = end // avoid infinite loop
		}
		start = nextStart
	}

	return chunks
}

// GetCVImport returns a CV import by ID.
func (s *CVImportService) GetCVImport(ctx context.Context, userID uuid.UUID, importID uuid.UUID) (*CVImportData, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}
	pgImportID := pgtype.UUID{Bytes: importID, Valid: true}

	row, err := s.queries.GetCVImportByID(ctx, repository.GetCVImportByIDParams{
		ID:     pgImportID,
		UserID: pgUserID,
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("%w: CV import not found", domain.ErrNotFound)
		}
		return nil, fmt.Errorf("getting CV import: %w", err)
	}

	return cvImportRowToData(row), nil
}

// CancelCVImport deletes a CV import record. This is called when the user
// cancels the import from the review screen, discarding all extracted and
// parsed data so it is not retained in the database.
func (s *CVImportService) CancelCVImport(ctx context.Context, userID uuid.UUID, importID uuid.UUID) error {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}
	pgImportID := pgtype.UUID{Bytes: importID, Valid: true}

	return s.queries.DeleteCVImportByID(ctx, repository.DeleteCVImportByIDParams{
		ID:     pgImportID,
		UserID: pgUserID,
	})
}

// ConfirmCVImport creates accomplishments, skills, education, and work experience
// records from the parsed CV data.
func (s *CVImportService) ConfirmCVImport(ctx context.Context, userID uuid.UUID, importID uuid.UUID, overrideParsedData *CVImportParsedData) (*ConfirmCVImportResult, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}
	pgImportID := pgtype.UUID{Bytes: importID, Valid: true}

	// Load the import record.
	row, err := s.queries.GetCVImportByID(ctx, repository.GetCVImportByIDParams{
		ID:     pgImportID,
		UserID: pgUserID,
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("%w: CV import not found", domain.ErrNotFound)
		}
		return nil, fmt.Errorf("getting CV import: %w", err)
	}

	if row.Status != "parsed" {
		return nil, fmt.Errorf("%w: CV import is not in parsed state (current: %s)", domain.ErrValidation, row.Status)
	}

	// Use the override data if provided, otherwise use the stored parsed data.
	var parsedData CVImportParsedData
	if overrideParsedData != nil {
		parsedData = *overrideParsedData
	} else {
		if err := json.Unmarshal(row.ParsedData, &parsedData); err != nil {
			return nil, fmt.Errorf("%w: stored parsed data is invalid", domain.ErrInternal)
		}
	}

	result := &ConfirmCVImportResult{}

	// Create work experiences and their accomplishments.
	for i, exp := range parsedData.WorkExperiences {
		if exp.Company == "" && exp.Title == "" {
			continue
		}

		company := exp.Company
		if company == "" {
			company = "Unknown Company"
		}
		title := exp.Title
		if title == "" {
			title = "Unknown Position"
		}

		startDate := derefStr(exp.StartDate)
		endDate := derefStr(exp.EndDate)
		location := derefStr(exp.Location)
		description := derefStr(exp.Description)

		expRow, err := s.queries.CreateWorkExperience(ctx, repository.CreateWorkExperienceParams{
			UserID:      pgUserID,
			JobTitle:    title,
			CompanyName: company,
			Location:    pgtype.Text{String: location, Valid: location != ""},
			StartDate:   startDate,
			EndDate:     pgtype.Text{String: endDate, Valid: endDate != ""},
			Description: pgtype.Text{String: description, Valid: description != ""},
			SortOrder:   int32(i),
		})
		if err != nil {
			slog.Warn("failed to create work experience during import",
				slog.String("company", company),
				slog.String("error", err.Error()),
			)
			continue
		}
		result.Experiences++

		// Create experience detail lines ("what you did at this job") under this experience.
		for j, detail := range exp.Accomplishments {
			if strings.TrimSpace(detail) == "" {
				continue
			}
			_, err := s.queries.CreateExperienceDetail(ctx, repository.CreateExperienceDetailParams{
				ExperienceID: expRow.ID,
				UserID:       pgUserID,
				Content:      detail,
				SortOrder:    int32(j),
			})
			if err != nil {
				slog.Warn("failed to create experience detail during import",
					slog.String("content", detail[:min(50, len(detail))]),
					slog.String("error", err.Error()),
				)
				continue
			}
			result.DetailLines++
		}
	}

	// Create skills.
	for _, skill := range parsedData.Skills {
		if strings.TrimSpace(skill.Name) == "" {
			continue
		}
		category := derefStr(skill.Category)
		if key, ok := canonicalSkillCategory(category); ok {
			// Store the built-in category the Skills page uses, so it shows
			// and filters correctly and CVs can name it in their language.
			category = key
		} else if category == "" {
			category = "general"
		}
		_, err := s.queries.CreateSkill(ctx, repository.CreateSkillParams{
			UserID:   pgUserID,
			Name:     skill.Name,
			Category: category,
		})
		if err != nil {
			slog.Warn("failed to create skill during import",
				slog.String("name", skill.Name),
				slog.String("error", err.Error()),
			)
			continue
		}
		result.Skills++
	}

	// Create education entries (degrees only; certifications handled separately below).
	// Backward compat: if a larger model still puts certs in education with is_certification=true, count them.
	for i, edu := range parsedData.Education {
		if strings.TrimSpace(edu.Institution) == "" {
			continue
		}
		startDate := derefStr(edu.StartDate)
		endDate := derefStr(edu.EndDate)
		degree := derefStr(edu.Degree)
		field := derefStr(edu.Field)

		_, err := s.queries.CreateEducation(ctx, repository.CreateEducationParams{
			UserID:          pgUserID,
			Institution:     edu.Institution,
			Degree:          pgtype.Text{String: degree, Valid: degree != ""},
			FieldOfStudy:    pgtype.Text{String: field, Valid: field != ""},
			StartDate:       pgtype.Text{String: startDate, Valid: startDate != ""},
			EndDate:         pgtype.Text{String: endDate, Valid: endDate != ""},
			IsCertification: edu.IsCertification,
			SortOrder:       int32(i),
		})
		if err != nil {
			slog.Warn("failed to create education during import",
				slog.String("institution", edu.Institution),
				slog.String("error", err.Error()),
			)
			continue
		}
		if edu.IsCertification {
			result.Certifications++
		} else {
			result.Education++
		}
	}

	// Create certifications from the dedicated certifications array.
	// These are stored in the education table with is_certification=true.
	certSortOffset := int32(len(parsedData.Education))
	for i, cert := range parsedData.Certifications {
		if strings.TrimSpace(cert.Name) == "" {
			continue
		}
		issuingBody := derefStr(cert.IssuingBody)
		date := derefStr(cert.Date)

		_, err := s.queries.CreateEducation(ctx, repository.CreateEducationParams{
			UserID:          pgUserID,
			Institution:     issuingBody,
			Degree:          pgtype.Text{String: cert.Name, Valid: true},
			FieldOfStudy:    pgtype.Text{},
			StartDate:       pgtype.Text{String: date, Valid: date != ""},
			EndDate:         pgtype.Text{},
			IsCertification: true,
			SortOrder:       certSortOffset + int32(i),
		})
		if err != nil {
			slog.Warn("failed to create certification during import",
				slog.String("name", cert.Name),
				slog.String("error", err.Error()),
			)
			continue
		}
		result.Certifications++
	}

	// Create standalone accomplishments (not tied to a specific work experience).
	for i, acc := range parsedData.Accomplishments {
		if strings.TrimSpace(acc.Description) == "" {
			continue
		}
		impact := derefStr(acc.Impact)
		category := derefStr(acc.Category)
		var tags []string
		if len(acc.Tags) > 0 {
			tags = acc.Tags
		}
		_, err := s.queries.CreateAccomplishment(ctx, repository.CreateAccomplishmentParams{
			UserID: pgUserID,
			// ExperienceID left as zero-value (NULL) — standalone accomplishment.
			Description: acc.Description,
			Impact:      pgtype.Text{String: impact, Valid: impact != ""},
			Category:    pgtype.Text{String: category, Valid: category != ""},
			Tags:        tags,
			SortOrder:   int32(i),
		})
		if err != nil {
			slog.Warn("failed to create accomplishment during import",
				slog.String("description", acc.Description[:min(50, len(acc.Description))]),
				slog.String("error", err.Error()),
			)
			continue
		}
		result.Accomplishments++
	}

	// Create custom sections and their entries.
	// If the user already has a section with the same title (case-insensitive), merge
	// new entries into the existing section instead of creating a duplicate.
	for _, sec := range parsedData.CustomSections {
		if strings.TrimSpace(sec.Title) == "" {
			continue
		}

		var sectionID pgtype.UUID

		// Check if a section with this title already exists for the user.
		existingSec, err := s.queries.GetCustomSectionByTitle(ctx, repository.GetCustomSectionByTitleParams{
			UserID: pgUserID,
			Lower:  sec.Title,
		})
		if err == nil {
			// Existing section found — merge entries into it.
			sectionID = existingSec.ID
		} else if err == pgx.ErrNoRows {
			// No existing section — create a new one.
			maxSort, sortErr := s.queries.GetMaxCustomSectionSortOrder(ctx, pgUserID)
			if sortErr != nil {
				slog.Warn("failed to get max sort order for custom sections during import",
					slog.String("error", sortErr.Error()),
				)
				maxSort = -1
			}
			newSec, createErr := s.queries.CreateCustomSection(ctx, repository.CreateCustomSectionParams{
				UserID:    pgUserID,
				Title:     sec.Title,
				SortOrder: maxSort + 1,
				IsVisible: true,
			})
			if createErr != nil {
				slog.Warn("failed to create custom section during import",
					slog.String("title", sec.Title),
					slog.String("error", createErr.Error()),
				)
				continue
			}
			sectionID = newSec.ID
			result.CustomSections++
		} else {
			slog.Warn("failed to look up custom section by title during import",
				slog.String("title", sec.Title),
				slog.String("error", err.Error()),
			)
			continue
		}

		// Get max entry sort order for this section.
		maxEntrySort, err := s.queries.GetMaxCustomSectionEntrySortOrder(ctx, repository.GetMaxCustomSectionEntrySortOrderParams{
			SectionID: sectionID,
			UserID:    pgUserID,
		})
		if err != nil {
			slog.Warn("failed to get max entry sort order during import",
				slog.String("error", err.Error()),
			)
			maxEntrySort = -1
		}

		for j, entry := range sec.Entries {
			entryTitle := derefStr(entry.Title)
			subtitle := derefStr(entry.Subtitle)
			description := derefStr(entry.Description)
			startDate := derefStr(entry.StartDate)
			endDate := derefStr(entry.EndDate)
			url := derefStr(entry.URL)

			// Skip completely empty entries.
			if entryTitle == "" && subtitle == "" && description == "" {
				continue
			}

			_, err := s.queries.CreateCustomSectionEntry(ctx, repository.CreateCustomSectionEntryParams{
				SectionID:   sectionID,
				UserID:      pgUserID,
				Title:       pgtype.Text{String: entryTitle, Valid: entryTitle != ""},
				Subtitle:    pgtype.Text{String: subtitle, Valid: subtitle != ""},
				Description: pgtype.Text{String: description, Valid: description != ""},
				StartDate:   pgtype.Text{String: startDate, Valid: startDate != ""},
				EndDate:     pgtype.Text{String: endDate, Valid: endDate != ""},
				Url:         pgtype.Text{String: url, Valid: url != ""},
				SortOrder:   maxEntrySort + 1 + int32(j),
			})
			if err != nil {
				slog.Warn("failed to create custom section entry during import",
					slog.String("section", sec.Title),
					slog.String("entry_title", entryTitle),
					slog.String("error", err.Error()),
				)
				continue
			}
			result.CustomSectionEntries++
		}
	}

	// Persist the extracted professional summary to the user profile (only if empty).
	if parsedData.ProfessionalSummary != "" {
		if err := s.queries.SetProfessionalSummaryIfEmpty(ctx, repository.SetProfessionalSummaryIfEmptyParams{
			ID:                  pgUserID,
			ProfessionalSummary: pgtype.Text{String: parsedData.ProfessionalSummary, Valid: true},
		}); err != nil {
			slog.Warn("failed to set professional summary from import",
				slog.String("error", err.Error()),
			)
		}
	}

	// Persist extracted profile links (only fills in empty fields).
	if parsedData.LinkedinURL != "" || parsedData.GithubURL != "" || parsedData.PortfolioURL != "" {
		if err := s.queries.SetProfileLinksIfEmpty(ctx, repository.SetProfileLinksIfEmptyParams{
			ID:           pgUserID,
			LinkedinUrl:  pgtype.Text{String: parsedData.LinkedinURL, Valid: parsedData.LinkedinURL != ""},
			GithubUrl:    pgtype.Text{String: parsedData.GithubURL, Valid: parsedData.GithubURL != ""},
			PortfolioUrl: pgtype.Text{String: parsedData.PortfolioURL, Valid: parsedData.PortfolioURL != ""},
		}); err != nil {
			slog.Warn("failed to set profile links from import",
				slog.String("error", err.Error()),
			)
		}
	}

	// Delete the cv_imports row — all useful data has been written to the
	// individual profile tables and there is no reason to keep the
	// extracted text or parsed JSON in the database.
	_ = s.queries.DeleteCVImportByID(ctx, repository.DeleteCVImportByIDParams{
		ID:     pgImportID,
		UserID: pgUserID,
	})

	slog.Info("CV import confirmed",
		slog.String("user_id", userID.String()),
		slog.String("import_id", importID.String()),
		slog.Int("experiences", result.Experiences),
		slog.Int("detail_lines", result.DetailLines),
		slog.Int("skills", result.Skills),
		slog.Int("education", result.Education),
		slog.Int("certifications", result.Certifications),
		slog.Int("accomplishments", result.Accomplishments),
		slog.Int("custom_sections", result.CustomSections),
		slog.Int("custom_section_entries", result.CustomSectionEntries),
	)

	return result, nil
}

// --- Text extraction ---

// extractText sends the document to the doctools sidecar for text extraction.
func (s *CVImportService) extractText(ctx context.Context, data []byte, contentType string) (string, error) {
	return s.doctools.ExtractText(ctx, data, contentType)
}

// --- AI client resolution (same as CV generation) ---

func (s *CVImportService) resolveAIClient(ctx context.Context, userID uuid.UUID) (ai.Client, string, int, error) {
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
		return nil, "", 0, fmt.Errorf("%w: no API key configured — set one in Settings > AI Provider before importing CVs", domain.ErrValidation)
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

// --- Helpers ---

// derefStr safely dereferences a *string, returning "" if nil.
func derefStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func cvImportRowToData(row repository.CvImport) *CVImportData {
	data := &CVImportData{
		ID:                    uuidFromPgtype(row.ID),
		Filename:              row.Filename,
		FileSize:              int(row.FileSize),
		ContentType:           row.ContentType,
		Status:                row.Status,
		ErrorMessage:          row.ErrorMessage.String,
		ParsedData:            row.ParsedData,
		DetectedLanguageCode:  row.DetectedLanguageCode.String,
		DetectedLanguageLabel: row.DetectedLanguageLabel.String,
		AIModelUsed:           row.AiModelUsed.String,
		InputTokens:           int(row.InputTokens),
		OutputTokens:          int(row.OutputTokens),
		CreatedAt:             row.CreatedAt.Time,
	}
	return data
}
