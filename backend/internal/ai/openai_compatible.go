// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

const (
	openaiCompatibleDefaultModel = "gpt-3.5-turbo"
)

// OpenAICompatibleClient implements the Client interface for any OpenAI-compatible API.
// It uses the same request/response format as OpenAI but allows a custom endpoint URL.
type OpenAICompatibleClient struct {
	apiKey      string
	endpointURL string // e.g. "https://my-llm.example.com/v1/chat/completions"
	httpClient  *http.Client
}

// NewOpenAICompatibleClient creates a new client for an OpenAI-compatible API endpoint.
// The endpointURL should be the full base URL (e.g. "https://api.example.com/v1").
// The client will append "/chat/completions" if the URL doesn't already end with it.
func NewOpenAICompatibleClient(apiKey string, endpointURL string) *OpenAICompatibleClient {
	return &OpenAICompatibleClient{
		apiKey:      apiKey,
		endpointURL: normalizeEndpointURL(endpointURL),
		httpClient: &http.Client{
			Timeout: 300 * time.Second,
		},
	}
}

// ProviderName returns the provider identifier.
func (c *OpenAICompatibleClient) ProviderName() Provider {
	return ProviderOpenAICompatible
}

// openaiCompatibleRequest sends both max_tokens and max_completion_tokens for
// maximum compatibility with third-party providers (vLLM, LM Studio, Ollama,
// etc. may only support the older max_tokens field, while OpenAI-hosted
// endpoints require the newer max_completion_tokens).
type openaiCompatibleRequest struct {
	Model               string          `json:"model"`
	Messages            []openaiMessage `json:"messages"`
	MaxTokens           int             `json:"max_tokens,omitempty"`
	MaxCompletionTokens int             `json:"max_completion_tokens,omitempty"`
	Temperature         float64         `json:"temperature,omitempty"`
}

// Complete sends a completion request to the OpenAI-compatible API.
func (c *OpenAICompatibleClient) Complete(ctx context.Context, req CompletionRequest) (*CompletionResponse, error) {
	model := req.Model
	if model == "" {
		model = openaiCompatibleDefaultModel
	}

	messages := make([]openaiMessage, 0, len(req.Messages))
	for _, msg := range req.Messages {
		messages = append(messages, openaiMessage{
			Role:    msg.Role,
			Content: msg.Content,
		})
	}

	body := openaiCompatibleRequest{
		Model:               model,
		Messages:            messages,
		MaxTokens:           req.MaxTokens,
		MaxCompletionTokens: req.MaxTokens,
		Temperature:         req.Temperature,
	}

	jsonBody, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("marshalling openai-compatible request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpointURL, bytes.NewReader(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("creating openai-compatible request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, &ProviderError{Err: fmt.Errorf("calling openai-compatible API: %w", err)}
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading openai-compatible response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		var apiErr openaiError
		if err := json.Unmarshal(respBody, &apiErr); err == nil && apiErr.Error.Message != "" {
			return nil, &ProviderError{Status: resp.StatusCode, Err: fmt.Errorf("openai-compatible API error (%d): %s", resp.StatusCode, apiErr.Error.Message)}
		}
		return nil, &ProviderError{Status: resp.StatusCode, Err: fmt.Errorf("openai-compatible API error (%d): %s", resp.StatusCode, string(respBody))}
	}

	var apiResp openaiResponse
	if err := json.Unmarshal(respBody, &apiResp); err != nil {
		return nil, fmt.Errorf("unmarshalling openai-compatible response: %w", err)
	}

	if len(apiResp.Choices) == 0 {
		return nil, fmt.Errorf("openai-compatible API returned no choices")
	}

	content := apiResp.Choices[0].Message.Content

	// Some models separate chain-of-thought into a non-standard
	// "reasoning_content" field. When the token budget is too low, the model
	// spends all tokens on reasoning and never produces a final answer —
	// content comes back empty. Detect this and return a clear error.
	if content == "" && apiResp.Choices[0].Message.ReasoningContent != "" {
		return nil, fmt.Errorf("the AI model used all available tokens on internal reasoning and produced no final answer — try increasing the max tokens setting or selecting a different model")
	}

	return &CompletionResponse{
		Content:      content,
		Model:        apiResp.Model,
		InputTokens:  apiResp.Usage.PromptTokens,
		OutputTokens: apiResp.Usage.CompletionTokens,
	}, nil
}

// Validate checks that the API key and endpoint are valid.
// It first tries the /models endpoint (lightweight, no generation cost).
// If models discovery isn't available, falls back to a minimal completion.
func (c *OpenAICompatibleClient) Validate(ctx context.Context) error {
	// Prefer /models — it validates the key without incurring generation costs.
	models, err := c.ListModels(ctx)
	if err == nil && len(models) > 0 {
		return nil // key is valid, models are accessible
	}

	slog.Debug("models endpoint unavailable, falling back to completion test",
		slog.String("endpoint", c.endpointURL),
		slog.String("error", fmt.Sprintf("%v", err)),
	)

	// Fall back to a minimal completion for providers that don't expose /models
	// (e.g. some llama.cpp setups). Use the default model.
	_, err = c.Complete(ctx, CompletionRequest{
		Model:     openaiCompatibleDefaultModel,
		MaxTokens: 5,
		Messages: []Message{
			{Role: "user", Content: "Hi"},
		},
	})
	if err != nil {
		// Tolerate the "reasoning-only" error — the API call itself succeeded,
		// which means the endpoint and key are valid.
		if strings.Contains(err.Error(), "reasoning and produced no final answer") {
			return nil
		}
		return fmt.Errorf("openai-compatible key validation failed: %w", err)
	}
	return nil
}

// modelsResponse is the response from the OpenAI-compatible GET /models endpoint.
type modelsResponse struct {
	Data []modelsResponseEntry `json:"data"`
}

type modelsResponseEntry struct {
	ID      string `json:"id"`
	OwnedBy string `json:"owned_by,omitempty"`
}

// ListModels queries the provider's /models endpoint and returns all available models.
func (c *OpenAICompatibleClient) ListModels(ctx context.Context) ([]ModelInfo, error) {
	modelsURL := c.modelsURL()
	if modelsURL == "" {
		return nil, fmt.Errorf("cannot derive models URL from endpoint: %s", c.endpointURL)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, modelsURL, nil)
	if err != nil {
		return nil, fmt.Errorf("creating models request: %w", err)
	}

	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("calling models endpoint: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("models endpoint returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading models response: %w", err)
	}

	var models modelsResponse
	if err := json.Unmarshal(body, &models); err != nil {
		return nil, fmt.Errorf("unmarshalling models response: %w", err)
	}

	result := make([]ModelInfo, 0, len(models.Data))
	for _, m := range models.Data {
		result = append(result, ModelInfo{ID: m.ID})
	}
	return result, nil
}

// discoverModel queries the provider's /models endpoint and returns the first
// available model ID. Used by Validate() to find a valid model for testing.
func (c *OpenAICompatibleClient) discoverModel(ctx context.Context) (string, error) {
	models, err := c.ListModels(ctx)
	if err != nil {
		return "", err
	}
	if len(models) == 0 {
		return "", fmt.Errorf("no models available")
	}
	return models[0].ID, nil
}

// normalizeEndpointURL ensures the endpoint URL points to the chat completions path.
// If the URL ends with "/v1" or "/v1/", it appends "/chat/completions".
// If the URL doesn't contain a path hint, it's used as-is (user provides the full URL).
func normalizeEndpointURL(url string) string {
	url = strings.TrimRight(url, "/")

	// If user provided a base URL ending in /v1, append the completions path.
	if strings.HasSuffix(url, "/v1") {
		return url + "/chat/completions"
	}

	return url
}

// modelsURL derives the /models endpoint URL from the chat completions URL.
// It replaces "/chat/completions" with "/models". If the URL doesn't end with
// "/chat/completions", it returns empty (we can't safely guess the models path).
func (c *OpenAICompatibleClient) modelsURL() string {
	if strings.HasSuffix(c.endpointURL, "/chat/completions") {
		return strings.TrimSuffix(c.endpointURL, "/chat/completions") + "/models"
	}
	return ""
}
