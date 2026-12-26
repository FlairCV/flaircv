// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package ai

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAnthropicRequestTuneForModel(t *testing.T) {
	tests := []struct {
		model     string
		maxTokens int
		thinking  string
		effort    string
		keepsTemp bool
	}{
		{model: "claude-haiku-4-5", maxTokens: 900, keepsTemp: true},
		{model: "claude-sonnet-4-6", maxTokens: 900, keepsTemp: true},
		{model: "claude-haiku-5-5", maxTokens: 1200, thinking: "disabled"},
		{model: "claude-sonnet-5-5", maxTokens: 1200, thinking: "between_tools"},
		{model: "claude-opus-5-5", maxTokens: 1200 + anthropicThinkingHeadroom, effort: "low"},
		{model: "claude-some-later-model", maxTokens: 1200 + anthropicThinkingHeadroom},
	}
	for _, tt := range tests {
		t.Run(tt.model, func(t *testing.T) {
			r := anthropicRequest{Model: tt.model, MaxTokens: 900, Temperature: 0.5}
			r.tuneForModel()

			raw, err := json.Marshal(r)
			require.NoError(t, err)
			var got map[string]any
			require.NoError(t, json.Unmarshal(raw, &got))

			assert.EqualValues(t, tt.maxTokens, got["max_tokens"])
			assert.Equal(t, tt.keepsTemp, got["temperature"] != nil)
			if tt.thinking == "" {
				assert.NotContains(t, got, "thinking")
			} else {
				assert.Equal(t, map[string]any{"type": tt.thinking}, got["thinking"])
			}
			if tt.effort == "" {
				assert.NotContains(t, got, "output_config")
			} else {
				assert.Equal(t, map[string]any{"effort": tt.effort}, got["output_config"])
			}
		})
	}
}
