// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package ai

import (
	"context"
	"fmt"
)

// Provider identifies an AI provider.
type Provider string

const (
	// ProviderPlatform means the platform manages AI keys.
	ProviderPlatform Provider = "platform"
	// ProviderAnthropic means the user's own Anthropic API key.
	ProviderAnthropic Provider = "anthropic"
	// ProviderOpenAI means the user's own OpenAI API key.
	ProviderOpenAI Provider = "openai"
	// ProviderOpenAICompatible means any OpenAI-compatible endpoint with the user's own key.
	ProviderOpenAICompatible Provider = "openai_compatible"
)

// ValidProvider returns true if the provider string is recognised.
func ValidProvider(p string) bool {
	switch Provider(p) {
	case ProviderPlatform, ProviderAnthropic, ProviderOpenAI, ProviderOpenAICompatible:
		return true
	default:
		return false
	}
}

// Message represents a single message in a conversation.
type Message struct {
	Role    string `json:"role"`    // "system", "user", or "assistant"
	Content string `json:"content"` // message content
}

// CompletionRequest is the input for a text completion call.
type CompletionRequest struct {
	Model       string    // e.g. "claude-haiku-5-5", "gpt-4o-mini"
	Messages    []Message // conversation history
	MaxTokens   int       // maximum tokens to generate
	Temperature float64   // sampling temperature (0.0–1.0)
}

// CompletionResponse is the output from a text completion call.
type CompletionResponse struct {
	Content      string // the generated text
	Model        string // the model that was actually used
	InputTokens  int    // tokens consumed by input
	OutputTokens int    // tokens generated
}

// Client defines the interface for AI provider interactions.
// Each provider (Anthropic, OpenAI) implements this interface.
type Client interface {
	// Complete sends a completion request and returns the response.
	Complete(ctx context.Context, req CompletionRequest) (*CompletionResponse, error)

	// Validate performs a lightweight test call to verify the API key works.
	// Returns nil if the key is valid, an error otherwise.
	Validate(ctx context.Context) error

	// ProviderName returns which provider this client represents.
	ProviderName() Provider
}

// ModelInfo describes a single model available from a provider.
type ModelInfo struct {
	ID   string // model identifier (e.g. "gpt-4o", "llama-3.1-70b")
	Name string // optional human-readable name
}

// ModelLister can enumerate available models. Not all providers support this.
type ModelLister interface {
	ListModels(ctx context.Context) ([]ModelInfo, error)
}

// NewClient creates an AI client for the given provider and API key.
// For OpenAI-compatible providers, use NewOpenAICompatibleClient directly.
func NewClient(provider Provider, apiKey string) (Client, error) {
	switch provider {
	case ProviderAnthropic:
		return NewAnthropicClient(apiKey), nil
	case ProviderOpenAI:
		return NewOpenAIClient(apiKey), nil
	case ProviderOpenAICompatible:
		return nil, fmt.Errorf("openai_compatible provider requires an endpoint URL — use NewClientWithEndpoint instead")
	default:
		return nil, fmt.Errorf("unsupported AI provider: %s", provider)
	}
}

// NewClientWithEndpoint creates an AI client for providers that need a custom endpoint URL.
// Falls back to NewClient for providers that don't require one.
func NewClientWithEndpoint(provider Provider, apiKey string, endpointURL string) (Client, error) {
	if provider == ProviderOpenAICompatible {
		if endpointURL == "" {
			return nil, fmt.Errorf("endpoint URL is required for openai_compatible provider")
		}
		return NewOpenAICompatibleClient(apiKey, endpointURL), nil
	}
	return NewClient(provider, apiKey)
}
