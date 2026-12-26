// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	anthropicAPIURL       = "https://api.anthropic.com/v1/messages"
	anthropicAPIVersion   = "2023-06-01"
	anthropicDefaultModel = "claude-haiku-5-5"
)

// AnthropicClient implements the Client interface for Anthropic's Claude API.
type AnthropicClient struct {
	apiKey     string
	httpClient *http.Client
}

// NewAnthropicClient creates a new Anthropic client with the given API key.
func NewAnthropicClient(apiKey string) *AnthropicClient {
	return &AnthropicClient{
		apiKey: apiKey,
		httpClient: &http.Client{
			Timeout: 300 * time.Second,
		},
	}
}

// ProviderName returns the provider identifier.
func (c *AnthropicClient) ProviderName() Provider {
	return ProviderAnthropic
}

// anthropicRequest is the request body for the Anthropic Messages API.
type anthropicRequest struct {
	Model       string             `json:"model"`
	MaxTokens   int                `json:"max_tokens"`
	Temperature float64            `json:"temperature,omitempty"`
	System      string             `json:"system,omitempty"`
	Messages    []anthropicMessage `json:"messages"`

	Thinking     *anthropicThinking     `json:"thinking,omitempty"`
	OutputConfig *anthropicOutputConfig `json:"output_config,omitempty"`
}

type anthropicThinking struct {
	Type string `json:"type"`
}

type anthropicOutputConfig struct {
	Effort string `json:"effort"`
}

// anthropicThinkingHeadroom is added to max_tokens on models whose thinking
// cannot be switched off: thinking is billed against max_tokens, and the
// callers' limits are sized for the answer alone.
const anthropicThinkingHeadroom = 8000

// anthropicSamplingModels are the model families that still accept a
// temperature. Every later model rejects a non-default value with a 400.
var anthropicSamplingModels = []string{
	"claude-3", "claude-haiku-4-5",
	"claude-sonnet-4-5", "claude-sonnet-4-6",
	"claude-opus-4-1", "claude-opus-4-5", "claude-opus-4-6",
}

// tuneForModel adapts a request, whose limits assume no thinking, to what the
// chosen model accepts.
func (r *anthropicRequest) tuneForModel() {
	for _, prefix := range anthropicSamplingModels {
		if strings.HasPrefix(r.Model, prefix) {
			return
		}
	}

	r.Temperature = 0 // omitted from the JSON
	// Newer tokenizers count the same text as roughly 30% more tokens.
	r.MaxTokens += r.MaxTokens / 3

	switch {
	case strings.HasPrefix(r.Model, "claude-haiku-5-5"):
		r.Thinking = &anthropicThinking{Type: "disabled"}
	case strings.HasPrefix(r.Model, "claude-sonnet-5-5"):
		// This model's name for "no thinking before the answer".
		r.Thinking = &anthropicThinking{Type: "between_tools"}
	case strings.HasPrefix(r.Model, "claude-opus-5-5"):
		r.OutputConfig = &anthropicOutputConfig{Effort: "low"}
		r.MaxTokens += anthropicThinkingHeadroom
	default:
		r.MaxTokens += anthropicThinkingHeadroom
	}
}

type anthropicMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// anthropicResponse is the response body from the Anthropic Messages API.
type anthropicResponse struct {
	ID      string `json:"id"`
	Type    string `json:"type"`
	Role    string `json:"role"`
	Content []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"content"`
	Model      string `json:"model"`
	StopReason string `json:"stop_reason"`
	Usage      struct {
		InputTokens  int `json:"input_tokens"`
		OutputTokens int `json:"output_tokens"`
	} `json:"usage"`
}

type anthropicError struct {
	Type  string `json:"type"`
	Error struct {
		Type    string `json:"type"`
		Message string `json:"message"`
	} `json:"error"`
}

// Complete sends a completion request to the Anthropic API.
func (c *AnthropicClient) Complete(ctx context.Context, req CompletionRequest) (*CompletionResponse, error) {
	model := req.Model
	if model == "" {
		model = anthropicDefaultModel
	}

	maxTokens := req.MaxTokens
	if maxTokens == 0 {
		maxTokens = 4096
	}

	// Separate system message from conversation messages.
	var systemPrompt string
	messages := make([]anthropicMessage, 0, len(req.Messages))
	for _, msg := range req.Messages {
		if msg.Role == "system" {
			systemPrompt = msg.Content
			continue
		}
		messages = append(messages, anthropicMessage{
			Role:    msg.Role,
			Content: msg.Content,
		})
	}

	body := anthropicRequest{
		Model:       model,
		MaxTokens:   maxTokens,
		Temperature: req.Temperature,
		System:      systemPrompt,
		Messages:    messages,
	}

	body.tuneForModel()

	jsonBody, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("marshalling anthropic request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, anthropicAPIURL, bytes.NewReader(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("creating anthropic request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("x-api-key", c.apiKey)
	httpReq.Header.Set("anthropic-version", anthropicAPIVersion)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, &ProviderError{Err: fmt.Errorf("calling anthropic API: %w", err)}
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading anthropic response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		var apiErr anthropicError
		if err := json.Unmarshal(respBody, &apiErr); err == nil && apiErr.Error.Message != "" {
			return nil, &ProviderError{Status: resp.StatusCode, Err: fmt.Errorf("anthropic API error (%d): %s", resp.StatusCode, apiErr.Error.Message)}
		}
		return nil, &ProviderError{Status: resp.StatusCode, Err: fmt.Errorf("anthropic API error (%d): %s", resp.StatusCode, string(respBody))}
	}

	var apiResp anthropicResponse
	if err := json.Unmarshal(respBody, &apiResp); err != nil {
		return nil, fmt.Errorf("unmarshalling anthropic response: %w", err)
	}

	// A declined request is an HTTP 200 with little or no text.
	if apiResp.StopReason == "refusal" {
		return nil, fmt.Errorf("anthropic model %s declined the request", apiResp.Model)
	}

	// Extract text content from the response.
	var content string
	for _, block := range apiResp.Content {
		if block.Type == "text" {
			content += block.Text
		}
	}

	return &CompletionResponse{
		Content:      content,
		Model:        apiResp.Model,
		InputTokens:  apiResp.Usage.InputTokens,
		OutputTokens: apiResp.Usage.OutputTokens,
	}, nil
}

// anthropicKnownModels is a curated list of Anthropic models that support chat.
// Anthropic does not expose a public /models endpoint, so we maintain this manually.
var anthropicKnownModels = []ModelInfo{
	{ID: "claude-haiku-5-5", Name: "Claude Haiku 5.5"},
	{ID: "claude-sonnet-5-5", Name: "Claude Sonnet 5.5"},
	{ID: "claude-opus-5-5", Name: "Claude Opus 5.5"},
}

// ListModels returns the curated list of known Anthropic models.
func (c *AnthropicClient) ListModels(_ context.Context) ([]ModelInfo, error) {
	return anthropicKnownModels, nil
}

// Validate checks that the API key is valid by making a minimal request.
func (c *AnthropicClient) Validate(ctx context.Context) error {
	_, err := c.Complete(ctx, CompletionRequest{
		Model:     anthropicDefaultModel,
		MaxTokens: 1,
		Messages: []Message{
			{Role: "user", Content: "Hi"},
		},
	})
	if err != nil {
		return fmt.Errorf("anthropic key validation failed: %w", err)
	}
	return nil
}
