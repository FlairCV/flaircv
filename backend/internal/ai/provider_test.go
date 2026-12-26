// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package ai

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// --- ValidProvider ---

func TestValidProvider_KnownProviders(t *testing.T) {
	for _, p := range []string{"platform", "anthropic", "openai", "openai_compatible"} {
		assert.True(t, ValidProvider(p), "expected %q to be valid", p)
	}
}

func TestValidProvider_UnknownProvider(t *testing.T) {
	for _, p := range []string{"gemini", "", "OPENAI", "openai-compatible", "unknown"} {
		assert.False(t, ValidProvider(p), "expected %q to be invalid", p)
	}
}

// --- NewClient ---

func TestNewClient_KnownProvider(t *testing.T) {
	tests := []struct {
		provider Provider
	}{
		{ProviderAnthropic},
		{ProviderOpenAI},
	}
	for _, tt := range tests {
		t.Run(string(tt.provider), func(t *testing.T) {
			client, err := NewClient(tt.provider, "test-key")
			require.NoError(t, err)
			assert.NotNil(t, client)
			assert.Equal(t, tt.provider, client.ProviderName())
		})
	}
}

func TestNewClient_UnknownProvider(t *testing.T) {
	_, err := NewClient("not_a_real_provider", "test-key")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unsupported")
}

func TestNewClient_OpenAICompatibleRequiresEndpoint(t *testing.T) {
	_, err := NewClient(ProviderOpenAICompatible, "test-key")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "endpoint")
}

// --- NewClientWithEndpoint ---

func TestNewClientWithEndpoint_OpenAICompatible(t *testing.T) {
	client, err := NewClientWithEndpoint(ProviderOpenAICompatible, "test-key", "https://my-llm.example.com/v1")
	require.NoError(t, err)
	assert.NotNil(t, client)
	assert.Equal(t, ProviderOpenAICompatible, client.ProviderName())
}

func TestNewClientWithEndpoint_OpenAICompatibleMissingEndpoint(t *testing.T) {
	_, err := NewClientWithEndpoint(ProviderOpenAICompatible, "test-key", "")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "endpoint")
}

func TestNewClientWithEndpoint_FallsBackToNewClient(t *testing.T) {
	client, err := NewClientWithEndpoint(ProviderAnthropic, "test-key", "")
	require.NoError(t, err)
	assert.Equal(t, ProviderAnthropic, client.ProviderName())
}
