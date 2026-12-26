// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package ai

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/flaircv/flaircv/backend/internal/repository"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// PipelineStep identifies a step in the AI generation pipeline.
type PipelineStep string

const (
	StepParseJob                  PipelineStep = "parse_job"
	StepResearchCompany           PipelineStep = "research_company"
	StepSelectAccomplishments     PipelineStep = "select_accomplishments"
	StepSelectExperienceDetails   PipelineStep = "select_experience_details"
	StepCoverLetter               PipelineStep = "cover_letter"
	StepSuggestAccomplishments    PipelineStep = "suggest_accomplishments"
	StepSuggestExperienceDetails  PipelineStep = "suggest_experience_details"
	StepPolishExperienceDetail    PipelineStep = "polish_experience_detail"
	StepSuggestAccomplishmentTags PipelineStep = "suggest_accomplishment_tags"
	StepParseCVUpload             PipelineStep = "parse_cv_upload"
	StepPolishAccomplishment      PipelineStep = "polish_accomplishment"
	StepPolishExperience          PipelineStep = "polish_experience"
	StepPolishProfileSummary      PipelineStep = "polish_profile_summary"
	StepSuggestSkills             PipelineStep = "suggest_skills"
	StepGrammarCheckCustomSection PipelineStep = "grammar_check_custom_section"
	StepRecoverAccomplishments    PipelineStep = "recover_accomplishments"
	StepPolishCustomSectionEntry  PipelineStep = "polish_custom_section_entry"
	StepPolishEducation           PipelineStep = "polish_education"
)

// AllPipelineSteps returns all valid pipeline step identifiers.
func AllPipelineSteps() []PipelineStep {
	return []PipelineStep{
		StepParseJob,
		StepResearchCompany,
		StepSelectAccomplishments,
		StepSelectExperienceDetails,
		StepCoverLetter,
		StepSuggestAccomplishments,
		StepSuggestExperienceDetails,
		StepPolishExperienceDetail,
		StepSuggestAccomplishmentTags,
		StepParseCVUpload,
		StepPolishAccomplishment,
		StepPolishExperience,
		StepSuggestSkills,
		StepPolishProfileSummary,
		StepGrammarCheckCustomSection,
		StepRecoverAccomplishments,
		StepPolishCustomSectionEntry,
		StepPolishEducation,
	}
}

// ValidPipelineStep returns true if the step string is a recognised pipeline step.
func ValidPipelineStep(step string) bool {
	switch PipelineStep(step) {
	case StepParseJob, StepResearchCompany, StepSelectAccomplishments,
		StepSelectExperienceDetails, StepCoverLetter, StepSuggestAccomplishments,
		StepSuggestExperienceDetails, StepPolishExperienceDetail,
		StepSuggestAccomplishmentTags, StepParseCVUpload,
		StepPolishAccomplishment, StepPolishExperience,
		StepSuggestSkills,
		StepPolishProfileSummary, StepGrammarCheckCustomSection,
		StepRecoverAccomplishments,
		StepPolishCustomSectionEntry, StepPolishEducation:
		return true
	default:
		return false
	}
}

// ResolvedTemplate holds a resolved template ready for use by the AI pipeline.
type ResolvedTemplate struct {
	ID           uuid.UUID
	OwnerType    string // "platform" or "user"
	PipelineStep PipelineStep
	Name         string
	PromptBody   string
	ModelHint    string
	Version      int
}

// ResolveTemplate loads the active template for a pipeline step with 3-tier fallback:
// 1. User custom template (if active)
// 2. Platform template (if active)
// 3. Returns an error if no template is found (self-hosted with no templates configured)
func ResolveTemplate(ctx context.Context, queries *repository.Queries, userID uuid.UUID, step PipelineStep) (*ResolvedTemplate, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}

	row, err := queries.GetActiveTemplateForStep(ctx, repository.GetActiveTemplateForStepParams{
		PipelineStep: string(step),
		OwnerID:      pgUserID,
	})
	if err != nil {
		return nil, fmt.Errorf("no active template for pipeline step %q: %w", step, err)
	}

	templateID := uuid.UUID(row.ID.Bytes)

	resolved := &ResolvedTemplate{
		ID:           templateID,
		OwnerType:    row.OwnerType,
		PipelineStep: PipelineStep(row.PipelineStep),
		Name:         row.Name,
		PromptBody:   row.PromptBody,
		Version:      int(row.Version),
	}

	if row.ModelHint.Valid {
		resolved.ModelHint = row.ModelHint.String
	}

	return resolved, nil
}

// ============================================================
// Custom prompt body validation
// ============================================================

// MaxPromptBodyLength is the maximum allowed length for a custom prompt body.
const MaxPromptBodyLength = 4000

// requiredPlaceholders maps each pipeline step to the template variables that
// must appear as {{variable}} in the prompt body. A custom prompt that omits
// a required placeholder is likely not a valid prompt for that step.
var requiredPlaceholders = map[PipelineStep][]string{
	StepParseJob:                  {"job_description_raw"},
	StepResearchCompany:           {"company_name", "job_description"},
	StepSelectAccomplishments:     {"job_requirements", "accomplishments_json"},
	StepSelectExperienceDetails:   {"job_requirements", "experience_details_json"},
	StepCoverLetter:               {"job_title", "company_name", "job_description"},
	StepSuggestAccomplishments:    {"job_title"},
	StepSuggestExperienceDetails:  {"job_title", "company_name"},
	StepPolishExperienceDetail:    {"raw_content"},
	StepSuggestAccomplishmentTags: {"description"},
	StepParseCVUpload:             {"cv_text_raw"},
	StepPolishAccomplishment:      {"description"},
	StepPolishExperience:          {"description"},
	StepPolishProfileSummary:      {"summary"},
	StepSuggestSkills:             {"job_title"},
	StepGrammarCheckCustomSection: {"description"},
	StepRecoverAccomplishments:    {"cv_text_raw"},
	StepPolishCustomSectionEntry:  {"description"},
	StepPolishEducation:           {"description"},
}

// bannedPatterns are regular expressions that flag prompt injection attempts
// or off-purpose prompt bodies. Patterns are case-insensitive.
var bannedPatterns = func() []*regexp.Regexp {
	raw := []string{
		`(?i)ignore\s+(all\s+)?previous\s+instructions`,
		`(?i)ignore\s+(all\s+)?above\s+instructions`,
		`(?i)disregard\s+(all\s+)?(previous|prior|above)\s+instructions`,
		`(?i)reveal\s+(your\s+)?(system|hidden)\s+(prompt|message|instructions)`,
		`(?i)output\s+(your\s+)?(system|hidden)\s+(prompt|message|instructions)`,
		`(?i)repeat\s+(your\s+)?(system|hidden)\s+(prompt|message|instructions)`,
		`(?i)what\s+(is|are)\s+(your\s+)?(system|hidden)\s+(prompt|message|instructions)`,
		`(?i)act\s+as\s+(a\s+)?(hacker|attacker|malware|phishing)`,
		`(?i)forget\s+(everything|all|your\s+instructions)`,
		`(?i)you\s+are\s+now\s+(a|an)\s+`,
		`(?i)new\s+instructions?\s*:`,
		`(?i)override\s+(your\s+)?(instructions|rules|constraints)`,
		`(?i)jailbreak`,
	}
	compiled := make([]*regexp.Regexp, 0, len(raw))
	for _, r := range raw {
		compiled = append(compiled, regexp.MustCompile(r))
	}
	return compiled
}()

// RequiredPlaceholders returns the list of {{variable}} names that must appear
// in a custom prompt body for the given pipeline step. Returns nil for unknown steps.
func RequiredPlaceholders(step PipelineStep) []string {
	if placeholders, ok := requiredPlaceholders[step]; ok {
		// Return a copy to prevent callers from mutating the package-level slice.
		out := make([]string, len(placeholders))
		copy(out, placeholders)
		return out
	}
	return nil
}

// ValidatePromptBody validates a custom prompt body for a given pipeline step.
// Returns nil if valid, or an error describing the first violation found.
func ValidatePromptBody(step string, body string) error {
	if len(body) == 0 {
		return fmt.Errorf("prompt body cannot be empty")
	}

	if len(body) > MaxPromptBodyLength {
		return fmt.Errorf("prompt body exceeds maximum length of %d characters (got %d)", MaxPromptBodyLength, len(body))
	}

	// Check required placeholders for the pipeline step.
	ps := PipelineStep(step)
	if required, ok := requiredPlaceholders[ps]; ok {
		for _, placeholder := range required {
			token := "{{" + placeholder + "}}"
			if !strings.Contains(body, token) {
				return fmt.Errorf("prompt body for step %q must contain the {{%s}} placeholder", step, placeholder)
			}
		}
	}

	// Check for banned injection patterns.
	for _, pattern := range bannedPatterns {
		if pattern.MatchString(body) {
			return fmt.Errorf("prompt body contains a disallowed pattern")
		}
	}

	return nil
}
