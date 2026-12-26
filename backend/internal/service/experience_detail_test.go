// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"

	"github.com/flaircv/flaircv/backend/internal/domain"
)

func TestCleanDetailContent(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "plain text unchanged",
			input:    "Built a microservice architecture",
			expected: "Built a microservice architecture",
		},
		{
			name:     "bullet point stripped",
			input:    "• Built a microservice architecture",
			expected: "Built a microservice architecture",
		},
		{
			name:     "dash bullet stripped",
			input:    "- Built a microservice architecture",
			expected: "Built a microservice architecture",
		},
		{
			name:     "asterisk bullet stripped",
			input:    "* Built a microservice architecture",
			expected: "Built a microservice architecture",
		},
		{
			name:     "numbered prefix stripped",
			input:    "1. Built a microservice architecture",
			expected: "Built a microservice architecture",
		},
		{
			name:     "numbered with paren stripped",
			input:    "2) Built a microservice architecture",
			expected: "Built a microservice architecture",
		},
		{
			name:     "parenthetical number stripped",
			input:    "(3) Built a microservice architecture",
			expected: "Built a microservice architecture",
		},
		{
			name:     "unicode triangle bullet stripped",
			input:    "▸ Developed REST API",
			expected: "Developed REST API",
		},
		{
			name:     "arrow stripped",
			input:    "→ Improved performance by 50%",
			expected: "Improved performance by 50%",
		},
		{
			name:     "em dash stripped",
			input:    "— Led team of five engineers",
			expected: "Led team of five engineers",
		},
		{
			name:     "leading whitespace stripped",
			input:    "   Built a microservice architecture   ",
			expected: "Built a microservice architecture",
		},
		{
			name:     "bullet with leading whitespace",
			input:    "   • Built something",
			expected: "Built something",
		},
		{
			name:     "empty string",
			input:    "",
			expected: "",
		},
		{
			name:     "only bullet",
			input:    "•",
			expected: "",
		},
		{
			name:     "double chevron stripped",
			input:    "» Achieved 99.9% uptime",
			expected: "Achieved 99.9% uptime",
		},
		{
			name:     "double-digit numbered prefix",
			input:    "12. Managed cloud infrastructure",
			expected: "Managed cloud infrastructure",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := cleanDetailContent(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestToExperienceDetailData(t *testing.T) {
	id := uuid.New()
	expID := uuid.New()

	data := toExperienceDetailData(
		pgtype.UUID{Bytes: id, Valid: true},
		pgtype.UUID{Bytes: expID, Valid: true},
		"Built CI/CD pipeline",
		int32(3),
		pgtype.Timestamptz{Valid: false},
		pgtype.Timestamptz{Valid: false},
		true,
	)

	assert.Equal(t, id, data.ID)
	assert.Equal(t, expID, data.ExperienceID)
	assert.Equal(t, "Built CI/CD pipeline", data.Content)
	assert.Equal(t, 3, data.SortOrder)
}

func TestExperienceDetailService_BulkCreateDetails_Validation(t *testing.T) {
	svc := NewExperienceDetailService(nil, nil)
	ctx := t

	t.Run("empty contents returns validation error", func(t *testing.T) {
		_, err := svc.BulkCreateDetails(nil, uuid.New(), uuid.New(), []string{})
		assert.ErrorIs(t, err, domain.ErrValidation)
	})

	t.Run("too many contents returns validation error", func(t *testing.T) {
		contents := make([]string, 51)
		for i := range contents {
			contents[i] = "detail"
		}
		_, err := svc.BulkCreateDetails(nil, uuid.New(), uuid.New(), contents)
		assert.ErrorIs(t, err, domain.ErrValidation)
	})

	_ = ctx // avoid unused
}

func TestExperienceDetailService_ReorderDetails_Validation(t *testing.T) {
	svc := NewExperienceDetailService(nil, nil)

	_, err := svc.ReorderDetails(nil, uuid.New(), uuid.New(), []uuid.UUID{})
	assert.ErrorIs(t, err, domain.ErrValidation)
}
