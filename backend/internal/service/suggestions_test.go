// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"

	"github.com/flaircv/flaircv/backend/internal/domain"
)

func TestNewSuggestionsService(t *testing.T) {
	svc := NewSuggestionsService(nil, nil, nil, nil)
	assert.NotNil(t, svc)
}

func TestSuggestionsFallbackPrices(t *testing.T) {
	assert.Equal(t, "0.0500", suggestionsFallbackPrice)
	assert.Equal(t, "0.0500", skillSuggestionsFallbackPrice)
	assert.Equal(t, "0.0100", suggestTagsFallbackPrice)
}

func TestParseSuggestionsResponse(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantLen int
		wantErr bool
	}{
		{
			name:    "valid JSON array",
			input:   `[{"description":"Built X","impact":"saved $1M","category":"engineering"}]`,
			wantLen: 1,
		},
		{
			name:    "markdown wrapped",
			input:   "```json\n[{\"description\":\"Built X\"}]\n```",
			wantLen: 1,
		},
		{
			name:    "empty array",
			input:   `[]`,
			wantLen: 0,
		},
		{
			name:    "invalid JSON",
			input:   "not json",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := parseSuggestionsResponse(tt.input)
			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			assert.NoError(t, err)
			assert.Len(t, result, tt.wantLen)
		})
	}
}

func TestParseSkillSuggestionsResponse(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantLen int
		wantErr bool
	}{
		{
			name:    "valid JSON",
			input:   `[{"name":"Go","category":"technical","proficiency":"advanced"}]`,
			wantLen: 1,
		},
		{
			name:    "markdown wrapped",
			input:   "```json\n[{\"name\":\"Python\",\"category\":\"technical\"}]\n```",
			wantLen: 1,
		},
		{
			name:    "invalid JSON",
			input:   "not valid json",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := parseSkillSuggestionsResponse(tt.input)
			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			assert.NoError(t, err)
			assert.Len(t, result, tt.wantLen)
		})
	}
}

func TestParseTagSuggestionsResponse(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantLen int
		wantErr bool
	}{
		{
			name:    "valid JSON",
			input:   `["go","backend","microservices"]`,
			wantLen: 3,
		},
		{
			name:    "markdown wrapped",
			input:   "```json\n[\"go\",\"backend\"]\n```",
			wantLen: 2,
		},
		{
			name:    "invalid JSON",
			input:   "not json",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := parseTagSuggestionsResponse(tt.input)
			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			assert.NoError(t, err)
			assert.Len(t, result, tt.wantLen)
		})
	}
}

func TestExtractJSONFromMarkdown(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "extracts array",
			input:    "Here is: [1,2,3] done",
			expected: "[1,2,3]",
		},
		{
			name:     "no brackets",
			input:    "no array here",
			expected: "no array here",
		},
		{
			name:     "nested arrays",
			input:    "data: [[1],[2]]",
			expected: "[[1],[2]]",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, extractJSONFromMarkdown(tt.input))
		})
	}
}

func TestBulkCreateAccomplishments_Validation(t *testing.T) {
	svc := NewSuggestionsService(nil, nil, nil, nil)

	t.Run("empty inputs", func(t *testing.T) {
		_, err := svc.BulkCreateAccomplishments(context.Background(), uuid.New(), nil)
		assert.ErrorIs(t, err, domain.ErrValidation)
		assert.Contains(t, err.Error(), "at least one")
	})

	t.Run("too many inputs", func(t *testing.T) {
		inputs := make([]CreateAccomplishmentInput, 51)
		for i := range inputs {
			inputs[i] = CreateAccomplishmentInput{Description: "test"}
		}
		_, err := svc.BulkCreateAccomplishments(context.Background(), uuid.New(), inputs)
		assert.ErrorIs(t, err, domain.ErrValidation)
		assert.Contains(t, err.Error(), "maximum 50")
	})
}

func TestSuggestedAccomplishment_StructFields(t *testing.T) {
	s := SuggestedAccomplishment{
		Description:   "Built a thing",
		Impact:        "Saved $1M",
		Category:      "engineering",
		SuggestedTags: []string{"go", "backend"},
	}
	assert.Equal(t, "Built a thing", s.Description)
	assert.Equal(t, "Saved $1M", s.Impact)
	assert.Equal(t, "engineering", s.Category)
	assert.Equal(t, []string{"go", "backend"}, s.SuggestedTags)
}

func TestSuggestedSkill_StructFields(t *testing.T) {
	s := SuggestedSkill{
		Name:        "Go",
		Category:    "technical",
		Proficiency: "advanced",
	}
	assert.Equal(t, "Go", s.Name)
	assert.Equal(t, "technical", s.Category)
	assert.Equal(t, "advanced", s.Proficiency)
}
