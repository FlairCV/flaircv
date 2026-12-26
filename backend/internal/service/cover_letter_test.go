// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestNewCoverLetterService(t *testing.T) {
	svc := NewCoverLetterService(nil, nil, nil, nil)
	assert.NotNil(t, svc)
}

func TestCoverLetterResult_StructFields(t *testing.T) {
	jobID := uuid.New()
	result := CoverLetterResult{
		JobApplicationID: jobID,
		Content:          "Dear Hiring Team, ...",
		ModelUsed:        "gpt-4o",
		InputTokens:      1500,
		OutputTokens:     800,
	}

	assert.Equal(t, jobID, result.JobApplicationID)
	assert.Equal(t, "Dear Hiring Team, ...", result.Content)
	assert.Equal(t, "gpt-4o", result.ModelUsed)
	assert.Equal(t, 1500, result.InputTokens)
	assert.Equal(t, 800, result.OutputTokens)
}

func TestCoverLetterFallbackPrice(t *testing.T) {
	assert.Equal(t, "0.1500", coverLetterFallbackPrice)
}

func TestMarshalJSON(t *testing.T) {
	t.Run("valid input", func(t *testing.T) {
		result, err := marshalJSON([]string{"a", "b"})
		assert.NoError(t, err)
		assert.Equal(t, `["a","b"]`, result)
	})

	t.Run("empty slice", func(t *testing.T) {
		result, err := marshalJSON([]string{})
		assert.NoError(t, err)
		assert.Equal(t, `[]`, result)
	})

	t.Run("nil", func(t *testing.T) {
		result, err := marshalJSON(nil)
		assert.NoError(t, err)
		assert.Equal(t, "null", result)
	})

	t.Run("map", func(t *testing.T) {
		result, err := marshalJSON(map[string]string{"k": "v"})
		assert.NoError(t, err)
		assert.Contains(t, result, `"k":"v"`)
	})
}
