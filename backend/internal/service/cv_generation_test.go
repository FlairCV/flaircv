// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flaircv/flaircv/backend/internal/repository"
)

func TestFillTemplate(t *testing.T) {
	tests := []struct {
		name     string
		body     string
		vars     map[string]string
		expected string
	}{
		{
			name:     "single variable",
			body:     "Hello {{name}}!",
			vars:     map[string]string{"name": "World"},
			expected: "Hello World!",
		},
		{
			name:     "multiple variables",
			body:     "{{greeting}} {{name}}, your job is {{job_title}}",
			vars:     map[string]string{"greeting": "Hi", "name": "Alice", "job_title": "Engineer"},
			expected: "Hi Alice, your job is Engineer",
		},
		{
			name:     "no variables",
			body:     "Static text",
			vars:     map[string]string{},
			expected: "Static text",
		},
		{
			name:     "variable not in template",
			body:     "Hello World",
			vars:     map[string]string{"unused": "value"},
			expected: "Hello World",
		},
		{
			name:     "repeated variable",
			body:     "{{x}} and {{x}}",
			vars:     map[string]string{"x": "val"},
			expected: "val and val",
		},
		{
			name:     "empty body",
			body:     "",
			vars:     map[string]string{"x": "val"},
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := fillTemplate(tt.body, tt.vars)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestExtractJSON(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "plain JSON object",
			input:    `{"key":"value"}`,
			expected: `{"key":"value"}`,
		},
		{
			name:     "JSON in markdown code block",
			input:    "```json\n{\"key\":\"value\"}\n```",
			expected: `{"key":"value"}`,
		},
		{
			name:     "JSON in generic code block",
			input:    "```\n{\"key\":\"value\"}\n```",
			expected: `{"key":"value"}`,
		},
		{
			name:     "JSON with surrounding text",
			input:    "Here is the result: {\"key\":\"value\"} as requested",
			expected: `{"key":"value"}`,
		},
		{
			name:     "JSON array",
			input:    `Some text [1,2,3] more text`,
			expected: `[1,2,3]`,
		},
		{
			name:     "plain text no JSON",
			input:    "no json here",
			expected: "no json here",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := extractJSON(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestExtractBalancedJSON(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		open     byte
		close    byte
		expected string
	}{
		{
			name:     "simple object",
			input:    `{"a":1}`,
			open:     '{',
			close:    '}',
			expected: `{"a":1}`,
		},
		{
			name:     "nested objects",
			input:    `{"a":{"b":2}}`,
			open:     '{',
			close:    '}',
			expected: `{"a":{"b":2}}`,
		},
		{
			name:     "braces in string",
			input:    `{"text":"has { and }"}`,
			open:     '{',
			close:    '}',
			expected: `{"text":"has { and }"}`,
		},
		{
			name:     "escaped quotes",
			input:    `{"text":"escaped \"quote\""}`,
			open:     '{',
			close:    '}',
			expected: `{"text":"escaped \"quote\""}`,
		},
		{
			name:     "no match",
			input:    "no braces",
			open:     '{',
			close:    '}',
			expected: "",
		},
		{
			name:     "array",
			input:    `[1,[2,3]]`,
			open:     '[',
			close:    ']',
			expected: `[1,[2,3]]`,
		},
		{
			name:     "surrounding text",
			input:    `Here is {"data":true} the end`,
			open:     '{',
			close:    '}',
			expected: `{"data":true}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := extractBalancedJSON(tt.input, tt.open, tt.close)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestEstimateCost(t *testing.T) {
	tests := []struct {
		name         string
		inputTokens  int
		outputTokens int
	}{
		{name: "zero tokens", inputTokens: 0, outputTokens: 0},
		{name: "small usage", inputTokens: 1000, outputTokens: 500},
		{name: "large usage", inputTokens: 100000, outputTokens: 50000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cost := estimateCost(tt.inputTokens, tt.outputTokens)
			assert.NotEmpty(t, cost)
			// Cost should parse as a float
			var f float64
			_, err := fmt.Sscanf(cost, "%f", &f)
			assert.NoError(t, err)
			if tt.inputTokens == 0 && tt.outputTokens == 0 {
				assert.Equal(t, 0.0, f)
			} else {
				assert.Greater(t, f, 0.0)
			}
		})
	}
}

func TestStringToNumeric(t *testing.T) {
	n := stringToNumeric("10.5000")
	assert.True(t, n.Valid)

	n2 := stringToNumeric("0")
	assert.True(t, n2.Valid)
}

func TestParseSelectedAccomplishmentIDs(t *testing.T) {
	id1 := uuid.New().String()
	id2 := uuid.New().String()

	tests := []struct {
		name     string
		input    string
		expected int // number of IDs expected
	}{
		{
			name:     "standard format",
			input:    `{"selected_accomplishment_ids":["` + id1 + `","` + id2 + `"]}`,
			expected: 2,
		},
		{
			name:     "alternative key",
			input:    `{"accomplishment_ids":["` + id1 + `"]}`,
			expected: 1,
		},
		{
			name:     "plain array",
			input:    `["` + id1 + `","` + id2 + `"]`,
			expected: 2,
		},
		{
			name:     "ids key",
			input:    `{"ids":["` + id1 + `"]}`,
			expected: 1,
		},
		{
			name:     "object array format",
			input:    `{"selected_accomplishments":[{"id":"` + id1 + `"}]}`,
			expected: 1,
		},
		{
			name:     "empty response",
			input:    "",
			expected: 0,
		},
		{
			name:     "invalid JSON",
			input:    "not json at all",
			expected: 0,
		},
		{
			name:     "markdown wrapped",
			input:    "```json\n{\"selected_accomplishment_ids\":[\"" + id1 + "\"]}\n```",
			expected: 1,
		},
		{
			name:     "invalid UUIDs filtered",
			input:    `{"selected_accomplishment_ids":["not-a-uuid","` + id1 + `"]}`,
			expected: 1,
		},
		{
			name:     "duplicate UUIDs deduplicated",
			input:    `{"selected_accomplishment_ids":["` + id1 + `","` + id1 + `"]}`,
			expected: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := parseSelectedAccomplishmentIDs(tt.input)
			assert.Len(t, result, tt.expected)
		})
	}
}

func TestNormalizeUUIDStrings(t *testing.T) {
	id := uuid.New()

	t.Run("valid UUIDs", func(t *testing.T) {
		result := normalizeUUIDStrings([]string{id.String()})
		assert.Len(t, result, 1)
		assert.Equal(t, id.String(), result[0])
	})

	t.Run("deduplicates", func(t *testing.T) {
		result := normalizeUUIDStrings([]string{id.String(), id.String()})
		assert.Len(t, result, 1)
	})

	t.Run("filters invalid", func(t *testing.T) {
		result := normalizeUUIDStrings([]string{"not-uuid", id.String()})
		assert.Len(t, result, 1)
	})

	t.Run("trims whitespace", func(t *testing.T) {
		result := normalizeUUIDStrings([]string{"  " + id.String() + "  "})
		assert.Len(t, result, 1)
	})

	t.Run("empty input", func(t *testing.T) {
		result := normalizeUUIDStrings([]string{})
		assert.Nil(t, result)
	})

	t.Run("nil input", func(t *testing.T) {
		result := normalizeUUIDStrings(nil)
		assert.Nil(t, result)
	})

	t.Run("empty strings", func(t *testing.T) {
		result := normalizeUUIDStrings([]string{"", "  "})
		assert.Empty(t, result)
	})
}

func TestGroupDetailsByExperienceID(t *testing.T) {
	expID1 := uuid.New()
	expID2 := uuid.New()
	detailID1 := uuid.New()
	detailID2 := uuid.New()
	detailID3 := uuid.New()

	details := []repository.ExperienceDetail{
		{
			ID:           pgtype.UUID{Bytes: detailID1, Valid: true},
			ExperienceID: pgtype.UUID{Bytes: expID1, Valid: true},
			Content:      "Detail 1",
		},
		{
			ID:           pgtype.UUID{Bytes: detailID2, Valid: true},
			ExperienceID: pgtype.UUID{Bytes: expID1, Valid: true},
			Content:      "Detail 2",
		},
		{
			ID:           pgtype.UUID{Bytes: detailID3, Valid: true},
			ExperienceID: pgtype.UUID{Bytes: expID2, Valid: true},
			Content:      "Detail 3",
		},
	}

	grouped := groupDetailsByExperienceID(details)
	assert.Len(t, grouped, 2)
	assert.Len(t, grouped[expID1.String()], 2)
	assert.Len(t, grouped[expID2.String()], 1)
	assert.Equal(t, "Detail 1", grouped[expID1.String()][0].Content)
	assert.Equal(t, "Detail 3", grouped[expID2.String()][0].Content)
}

func TestAccomplishmentsToSimple(t *testing.T) {
	t.Run("with all fields", func(t *testing.T) {
		id := uuid.New()
		rows := []repository.Accomplishment{
			{
				ID:          pgtype.UUID{Bytes: id, Valid: true},
				Description: "Built a thing",
				Impact:      pgtype.Text{String: "Saved $1M", Valid: true},
				Category:    pgtype.Text{String: "engineering", Valid: true},
				Tags:        []string{"go", "backend"},
			},
		}
		result := accomplishmentsToSimple(rows)
		assert.Len(t, result, 1)
		assert.Equal(t, id.String(), result[0].ID)
		assert.Equal(t, "Built a thing", result[0].Description)
		assert.Equal(t, "Saved $1M", result[0].Impact)
		assert.Equal(t, "engineering", result[0].Category)
		assert.Equal(t, []string{"go", "backend"}, result[0].Tags)
	})

	t.Run("with null optional fields", func(t *testing.T) {
		rows := []repository.Accomplishment{
			{
				ID:          pgtype.UUID{Bytes: uuid.New(), Valid: true},
				Description: "Basic accomplishment",
				Impact:      pgtype.Text{Valid: false},
				Category:    pgtype.Text{Valid: false},
			},
		}
		result := accomplishmentsToSimple(rows)
		assert.Len(t, result, 1)
		assert.Empty(t, result[0].Impact)
		assert.Empty(t, result[0].Category)
	})

	t.Run("empty input", func(t *testing.T) {
		result := accomplishmentsToSimple(nil)
		assert.Empty(t, result)
	})
}

func TestBuildExperienceBullets(t *testing.T) {
	expID := "exp-1"
	details := map[string][]experienceDetailSimple{
		expID: {
			{ID: "d1", Content: "Did thing 1"},
			{ID: "d2", Content: "Did thing 2"},
			{ID: "d3", Content: "Did thing 3"},
		},
	}

	t.Run("no selection uses all", func(t *testing.T) {
		selected := map[string][]string{}
		bullets := buildExperienceBullets(expID, details, selected)
		assert.Len(t, bullets, 3)
	})

	t.Run("empty selection uses all", func(t *testing.T) {
		selected := map[string][]string{expID: {}}
		bullets := buildExperienceBullets(expID, details, selected)
		assert.Len(t, bullets, 3)
	})

	t.Run("selected subset", func(t *testing.T) {
		selected := map[string][]string{expID: {"d1", "d3"}}
		bullets := buildExperienceBullets(expID, details, selected)
		assert.Len(t, bullets, 2)
		assert.Equal(t, "Did thing 1", bullets[0])
		assert.Equal(t, "Did thing 3", bullets[1])
	})

	t.Run("no details", func(t *testing.T) {
		bullets := buildExperienceBullets("nonexistent", details, nil)
		assert.Empty(t, bullets)
	})
}

func TestBuildSkillGroups(t *testing.T) {
	t.Run("groups by category", func(t *testing.T) {
		skills := []repository.Skill{
			{Name: "Go", Category: "programming_languages"},
			{Name: "Python", Category: "programming_languages"},
			{Name: "Docker", Category: "tools"},
		}

		groups := buildSkillGroups(skills)
		assert.Len(t, groups, 2)

		first := groups[0].(map[string]interface{})
		assert.Equal(t, "programming_languages", first["category"])
		items := first["items"].([]string)
		assert.Equal(t, []string{"Go", "Python"}, items)

		second := groups[1].(map[string]interface{})
		assert.Equal(t, "tools", second["category"])
	})

	t.Run("empty skills", func(t *testing.T) {
		groups := buildSkillGroups(nil)
		assert.Empty(t, groups)
	})

	t.Run("preserves insertion order", func(t *testing.T) {
		skills := []repository.Skill{
			{Name: "React", Category: "frontend"},
			{Name: "Go", Category: "backend"},
			{Name: "Vue", Category: "frontend"},
		}

		groups := buildSkillGroups(skills)
		assert.Len(t, groups, 2)
		first := groups[0].(map[string]interface{})
		assert.Equal(t, "frontend", first["category"])
		second := groups[1].(map[string]interface{})
		assert.Equal(t, "backend", second["category"])
	})
}

func TestParseSelectedDetailIDs(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected int
	}{
		{
			name:     "standard format",
			input:    `{"selected_detail_ids":["id1","id2"]}`,
			expected: 2,
		},
		{
			name:     "markdown wrapped",
			input:    "```json\n{\"selected_detail_ids\":[\"id1\"]}\n```",
			expected: 1,
		},
		{
			name:     "invalid JSON",
			input:    "not json",
			expected: 0,
		},
		{
			name:     "empty array",
			input:    `{"selected_detail_ids":[]}`,
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := parseSelectedDetailIDs(tt.input)
			assert.Len(t, result, tt.expected)
		})
	}
}

func TestConstants(t *testing.T) {
	assert.Equal(t, "0.2500", cvGenerationFallbackPrice)
	assert.Equal(t, 5*time.Minute, staleGeneratingTimeout)
	assert.Equal(t, 5, defaultMaxAccomplishments)
	assert.Equal(t, 14, defaultMaxExperienceDetails)
}

func TestGeneratedCVData_StructFields(t *testing.T) {
	id := uuid.New()
	jobID := uuid.New()
	now := time.Now()
	content := json.RawMessage(`{"summary":"test"}`)

	data := GeneratedCVData{
		ID:               id,
		JobApplicationID: jobID,
		TemplateID:       "clean",
		CVContent:        content,
		CVHtml:           "<html>cv</html>",
		AIModelUsed:      "gpt-4o",
		InputTokens:      1000,
		OutputTokens:     500,
		TotalCost:        "0.012000",
		GenerationTimeMs: 3500,
		CreatedAt:        now,
	}

	assert.Equal(t, id, data.ID)
	assert.Equal(t, jobID, data.JobApplicationID)
	assert.Equal(t, "clean", data.TemplateID)
	assert.Equal(t, content, data.CVContent)
	assert.Equal(t, "gpt-4o", data.AIModelUsed)
	assert.Equal(t, 1000, data.InputTokens)
	assert.Equal(t, 500, data.OutputTokens)
	assert.Equal(t, 3500, data.GenerationTimeMs)
}

func TestPipelineResult_StructFields(t *testing.T) {
	result := pipelineResult{
		CVContent:         map[string]interface{}{"summary": "test"},
		ModelUsed:         "claude-3-haiku",
		TotalInputTokens:  5000,
		TotalOutputTokens: 3000,
		TotalCost:         "0.050000",
	}

	assert.Equal(t, "claude-3-haiku", result.ModelUsed)
	assert.Equal(t, 5000, result.TotalInputTokens)
	assert.Equal(t, 3000, result.TotalOutputTokens)
}

func TestEducationToSimple(t *testing.T) {
	rows := []repository.Education{
		{
			Institution:  "MIT",
			Degree:       pgtype.Text{String: "BS", Valid: true},
			FieldOfStudy: pgtype.Text{String: "CS", Valid: true},
			StartDate:    pgtype.Text{String: "2018", Valid: true},
			EndDate:      pgtype.Text{String: "2022", Valid: true},
		},
		{
			Institution: "Udemy",
			Degree:      pgtype.Text{Valid: false},
			StartDate:   pgtype.Text{Valid: false},
			EndDate:     pgtype.Text{Valid: false},
		},
	}

	result := educationToSimple(rows)
	require.Len(t, result, 2)

	assert.Equal(t, "MIT", result[0].Institution)
	assert.Equal(t, "BS", result[0].Degree)
	assert.Equal(t, "CS", result[0].FieldOfStudy)
	assert.Equal(t, "2018", result[0].StartDate)
	assert.Equal(t, "2022", result[0].EndDate)

	assert.Equal(t, "Udemy", result[1].Institution)
	assert.Empty(t, result[1].Degree)
	assert.Empty(t, result[1].StartDate)
}

func TestSplitEducationAndCertifications_GPA(t *testing.T) {
	rows := []repository.Education{
		{
			Institution: "MIT",
			Degree:      pgtype.Text{String: "BSc", Valid: true},
			Gpa:         pgtype.Text{String: "3.8", Valid: true},
		},
		{
			Institution:     "British Council România",
			Degree:          pgtype.Text{String: "Certificat B2", Valid: true},
			Gpa:             pgtype.Text{String: "164", Valid: true},
			IsCertification: true,
			StartDate:       pgtype.Text{String: "2024-10-27", Valid: true},
		},
	}

	edu, certs := splitEducationAndCertifications(rows)
	require.Len(t, edu, 1)
	assert.Equal(t, "3.8", edu[0].GPA)
	require.Len(t, certs, 1)
	assert.Equal(t, "164", certs[0].GPA)

	content := assembleCVContent(
		repository.GetProfileByUserIDRow{}, false, nil, uuid.New(),
		nil, nil, nil, nil, nil, nil, rows, nil, 5,
	)
	rawCerts, ok := content["certifications"].([]certificationSimple)
	require.True(t, ok)
	require.Len(t, rawCerts, 1)
	assert.Equal(t, "164", rawCerts[0].GPA)
}
