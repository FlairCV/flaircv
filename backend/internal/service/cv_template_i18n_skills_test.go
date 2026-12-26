// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCanonicalSkillCategory(t *testing.T) {
	tests := []struct {
		in   string
		want string
		ok   bool
	}{
		// Keys the Skills page saves.
		{"technical", "technical", true},
		{"soft", "soft", true},
		{"tool", "tool", true},
		{"certification", "certification", true},
		{"language", "language", true},
		// English names from CV imports and AI output.
		{"Technical", "technical", true},
		{"Technical Skills", "technical", true},
		{"Soft Skill", "soft", true},
		{"Soft Skills", "soft", true},
		{"soft_skills", "soft", true},
		{"soft-skill", "soft", true},
		{"Tools", "tool", true},
		{"Certifications", "certification", true},
		{"Language", "language", true},
		{"  LANGUAGES ", "language", true},
		// The user's own categories are left alone.
		{"Programming Languages", "", false},
		{"Infrastructure", "", false},
		{"Business", "", false},
		{"general", "", false},
		{"", "", false},
	}
	for _, tt := range tests {
		got, ok := canonicalSkillCategory(tt.in)
		assert.Equal(t, tt.ok, ok, tt.in)
		assert.Equal(t, tt.want, got, tt.in)
	}
}

func TestLocalizeSkillCategory(t *testing.T) {
	ro := copyTemplateLabels()
	ro["skill_category_language"] = "Limbi străine"
	ro["skill_category_soft"] = "Competențe personale"
	ro["skill_category_technical"] = "Tehnice"
	i18n := CVI18n{Lang: "ro", Labels: ro}

	assert.Equal(t, "Limbi străine", localizeSkillCategory("Language", i18n))
	assert.Equal(t, "Competențe personale", localizeSkillCategory("Soft Skill", i18n))
	assert.Equal(t, "Tehnice", localizeSkillCategory("technical", i18n))
	assert.Equal(t, "Contabilitate", localizeSkillCategory("Contabilitate", i18n), "own categories unchanged")

	// A missing translation falls back to the English name.
	delete(ro, "skill_category_tool")
	assert.Equal(t, "Tools", localizeSkillCategory("tool", i18n))
	assert.Equal(t, "Tools", localizeSkillCategory("tool", CVI18n{}))
}

func TestLocalizeSkillCategory_UserNamesWin(t *testing.T) {
	labels := copyTemplateLabels()
	labels["skill_category_technical"] = "Tehnice"
	i18n := CVI18n{Lang: "ro", Labels: labels, SkillGroupNames: map[string]string{
		"technical":     "Competențe tehnice",
		"contabilitate": "Contabilitate și fiscalitate",
		"soft":          "   ",
	}}

	// Any spelling of a built-in category takes the user's name for it.
	assert.Equal(t, "Competențe tehnice", localizeSkillCategory("Technical", i18n))
	assert.Equal(t, "Competențe tehnice", localizeSkillCategory("Technical Skills", i18n))
	// Groups the user created are matched by name, ignoring case.
	assert.Equal(t, "Contabilitate și fiscalitate", localizeSkillCategory("Contabilitate", i18n))
	assert.Equal(t, "Contabilitate și fiscalitate", localizeSkillCategory("contabilitate ", i18n))
	// A blank name doesn't count.
	assert.Equal(t, "Soft Skills", localizeSkillCategory("soft", i18n))
	assert.Equal(t, "Marketing", localizeSkillCategory("Marketing", i18n))
}

func TestSkillGroupKey(t *testing.T) {
	assert.Equal(t, "technical", skillGroupKey("Technical Skills"))
	assert.Equal(t, "language", skillGroupKey("Languages"))
	assert.Equal(t, "contabilitate", skillGroupKey(" Contabilitate "))
}

func TestApplyLocalizationToCVData_SkillCategories(t *testing.T) {
	labels := copyTemplateLabels()
	labels["skills"] = "Competențe"
	labels["skill_category_language"] = "Limbi străine"
	labels["skill_category_soft"] = "Competențe personale"
	labels["skill_category_technical"] = "Tehnice"

	data := CVData{
		I18n: CVI18n{Lang: "ro", Labels: labels},
		Skills: []SkillGroup{
			{Category: "Language", Items: "Engleză, Română"},
			{Category: "Soft Skill", Items: "Punctualitate"},
			{Category: "Technical", Items: "SAGA"},
			{Category: "Contabilitate", Items: "Balanțe"},
			{Category: "Skills", Items: "Excel"},
		},
	}
	applyLocalizationToCVData(&data)

	got := make([]string, 0, len(data.Skills))
	for _, g := range data.Skills {
		got = append(got, g.Category)
	}
	assert.Equal(t, []string{"Limbi străine", "Competențe personale", "Tehnice", "Contabilitate", "Competențe"}, got)
}
