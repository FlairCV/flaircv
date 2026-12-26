// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"

	"github.com/flaircv/flaircv/backend/internal/ai"
	"github.com/flaircv/flaircv/backend/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

var defaultTemplateLabels = map[string]string{
	"about":                   "About",
	"accomplishments":         "Accomplishments",
	"certifications":          "Certifications",
	"certifications_licenses": "Certifications & Licenses",
	"contact":                 "Contact",
	"core_competencies":       "Core Competencies",
	"education":               "Education",
	"employment_history":      "Employment History",
	"executive_summary":       "Executive Summary",
	"experience":              "Experience",
	"highlights":              "Highlights",
	"key_accomplishments":     "Key Accomplishments",
	"present":                 "Present",
	"professional_experience": "Professional Experience",
	"professional_profile":    "Professional Profile",
	"professional_summary":    "Professional Summary",
	"profile":                 "Profile",
	"skills":                  "Skills",
	// The built-in skill categories (see skillCategoryAliases).
	"skill_category_certification": "Certifications",
	"skill_category_language":      "Languages",
	"skill_category_soft":          "Soft Skills",
	"skill_category_technical":     "Technical",
	"skill_category_tool":          "Tools",
	"summary":                      "Summary",
	"technical_skills":             "Technical Skills",
	"work_experience":              "Work Experience",
}

var templateLabelCache sync.Map

func copyTemplateLabels() map[string]string {
	out := make(map[string]string, len(defaultTemplateLabels))
	for k, v := range defaultTemplateLabels {
		out[k] = v
	}
	return out
}

func normalizeTemplateLang(lang normalizedLanguage) (string, string) {
	code := strings.TrimSpace(strings.ToLower(lang.Code))
	if code == "" {
		code = strings.TrimSpace(strings.ToLower(slugLanguageCode(lang.Label)))
	}
	if code == "" {
		code = "en"
	}
	label := strings.TrimSpace(lang.Label)
	if label == "" {
		label = strings.ToUpper(code)
	}
	return code, label
}

// resolveTemplateI18n returns the labels for a CV language, with the user's
// own skill group names for that language.
func (s *CVTemplateService) resolveTemplateI18n(ctx context.Context, userID uuid.UUID, lang normalizedLanguage) CVI18n {
	i18n := s.resolveTemplateLabels(ctx, userID, lang)
	i18n.SkillGroupNames = s.loadSkillGroupNames(ctx, userID, i18n.Lang)
	return i18n
}

func (s *CVTemplateService) resolveTemplateLabels(ctx context.Context, userID uuid.UUID, lang normalizedLanguage) CVI18n {
	code, label := normalizeTemplateLang(lang)
	labels := copyTemplateLabels()

	if code == "en" {
		return CVI18n{Lang: code, Labels: labels}
	}

	cacheKey := code + "|" + strings.ToLower(strings.TrimSpace(label))
	if cached, ok := templateLabelCache.Load(cacheKey); ok {
		if m, ok := cached.(map[string]string); ok {
			return CVI18n{Lang: code, Labels: m}
		}
	}

	translated, err := s.translateTemplateLabelsWithAI(ctx, userID, code, label)
	if err != nil {
		return CVI18n{Lang: code, Labels: labels}
	}

	for k := range labels {
		if v := strings.TrimSpace(translated[k]); v != "" {
			labels[k] = v
		}
	}

	templateLabelCache.Store(cacheKey, labels)
	return CVI18n{Lang: code, Labels: labels}
}

func (s *CVTemplateService) translateTemplateLabelsWithAI(ctx context.Context, userID uuid.UUID, langCode, languageLabel string) (map[string]string, error) {
	client, model, maxTokens, err := s.resolveAIClientForTemplateI18n(ctx, userID)
	if err != nil {
		return nil, err
	}

	sourceJSON, _ := json.Marshal(defaultTemplateLabels)
	userPrompt := "Target language code: " + langCode + "\n" +
		"Target language name: " + languageLabel + "\n" +
		"Translate this JSON object values and keep keys exactly unchanged:\n" + string(sourceJSON)

	resp, err := client.Complete(ctx, ai.CompletionRequest{
		Model:       model,
		MaxTokens:   applyMaxTokens(1400, maxTokens),
		Temperature: 0,
		Messages: []ai.Message{
			{Role: "system", Content: "You are a strict localization engine. Translate only JSON values into the target language. Keep the exact same keys. Return only valid JSON. No markdown."},
			{Role: "user", Content: userPrompt},
		},
	})
	if err != nil {
		return nil, err
	}

	out := map[string]string{}
	content := strings.TrimSpace(resp.Content)
	if parseErr := json.Unmarshal([]byte(content), &out); parseErr != nil {
		cleaned := extractJSON(content)
		if cleaned == "" {
			return nil, fmt.Errorf("invalid localization JSON")
		}
		if parseErr = json.Unmarshal([]byte(cleaned), &out); parseErr != nil {
			return nil, fmt.Errorf("invalid localization JSON")
		}
	}

	return out, nil
}

func (s *CVTemplateService) resolveAIClientForTemplateI18n(ctx context.Context, userID uuid.UUID) (ai.Client, string, int, error) {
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
		return nil, "", 0, fmt.Errorf("%w: no API key configured", domain.ErrValidation)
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
	if err != nil {
		return nil, "", 0, err
	}

	return client, row.AiModel, int(row.AiMaxTokens), nil
}

func localizeDateRange(rangeText, present string) string {
	rangeText = strings.TrimSpace(rangeText)
	if rangeText == "" {
		return ""
	}
	if strings.EqualFold(rangeText, "present") {
		return present
	}
	if strings.HasSuffix(rangeText, " – Present") {
		return strings.TrimSuffix(rangeText, "Present") + present
	}
	if strings.HasSuffix(rangeText, " - Present") {
		return strings.TrimSuffix(rangeText, "Present") + present
	}
	return rangeText
}

func applyLocalizationToCVData(data *CVData) {
	if data == nil || data.I18n.Labels == nil {
		return
	}
	present := strings.TrimSpace(data.I18n.Labels["present"])
	if present == "" {
		present = "Present"
	}
	for i := range data.Experience {
		data.Experience[i].DateRange = localizeDateRange(data.Experience[i].DateRange, present)
	}
	for i := range data.Education {
		data.Education[i].DateRange = localizeDateRange(data.Education[i].DateRange, present)
	}
	for i := range data.Certifications {
		data.Certifications[i].DateRange = localizeDateRange(data.Certifications[i].DateRange, present)
	}
	for i := range data.CustomSections {
		for j := range data.CustomSections[i].Entries {
			data.CustomSections[i].Entries[j].DateRange = localizeDateRange(data.CustomSections[i].Entries[j].DateRange, present)
		}
	}
	localizedSkills := strings.TrimSpace(data.I18n.Labels["skills"])
	for i := range data.Skills {
		if data.Skills[i].Category == "Skills" {
			if localizedSkills != "" {
				data.Skills[i].Category = localizedSkills
			}
			continue
		}
		data.Skills[i].Category = localizeSkillCategory(data.Skills[i].Category, data.I18n)
	}
}

// skillCategoryAliases maps the spellings a stored skill category can have to
// the built-in category it stands for: the keys the Skills page saves, and the
// English names CV imports and AI output use. Keys are normalised by
// skillCategoryKey.
var skillCategoryAliases = map[string]string{
	"certification":  "certification",
	"language":       "language",
	"soft":           "soft",
	"softskill":      "soft",
	"technical":      "technical",
	"technicalskill": "technical",
	"tool":           "tool",
}

// skillCategoryKey normalises a category for matching: lower case, without
// spaces, dashes, underscores or a trailing "s", so "Soft Skills",
// "soft_skill" and "soft-skill" match alike.
func skillCategoryKey(category string) string {
	k := strings.ToLower(strings.TrimSpace(category))
	k = strings.NewReplacer(" ", "", "_", "", "-", "").Replace(k)
	return strings.TrimSuffix(k, "s")
}

// canonicalSkillCategory returns the built-in category a stored category
// stands for, if any.
func canonicalSkillCategory(category string) (string, bool) {
	key, ok := skillCategoryAliases[skillCategoryKey(category)]
	return key, ok
}

// skillGroupKey identifies a skill group for the user's own names: the
// built-in category it stands for, or else its name in lower case.
func skillGroupKey(category string) string {
	if key, ok := canonicalSkillCategory(category); ok {
		return key
	}
	return strings.ToLower(strings.TrimSpace(category))
}

// localizeSkillCategory returns the name a skill group gets on a CV: the
// user's own name for it in the CV's language when they set one; otherwise a
// built-in category's automatic name in that language; otherwise the group's
// name as the user wrote it.
func localizeSkillCategory(category string, i18n CVI18n) string {
	if v := strings.TrimSpace(i18n.SkillGroupNames[skillGroupKey(category)]); v != "" {
		return v
	}
	return automaticSkillGroupName(category, i18n.Labels)
}

// automaticSkillGroupName is localizeSkillCategory without the user's own
// names.
func automaticSkillGroupName(category string, labels map[string]string) string {
	key, ok := canonicalSkillCategory(category)
	if !ok {
		return category
	}
	if v := strings.TrimSpace(labels["skill_category_"+key]); v != "" {
		return v
	}
	return defaultTemplateLabels["skill_category_"+key]
}
