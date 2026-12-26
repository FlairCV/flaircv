// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"fmt"

	"github.com/flaircv/flaircv/backend/internal/ai"
	"github.com/flaircv/flaircv/backend/internal/crypto"
	"github.com/flaircv/flaircv/backend/internal/domain"
	"github.com/flaircv/flaircv/backend/internal/repository"
	"github.com/google/uuid"
)

// platformAISalt is the fixed UUID used to derive the encryption key for
// platform-level AI API keys (same salt used in the platform admin handlers).
var platformAISalt = uuid.MustParse("00000000-0000-0000-0000-000000000001")

// serverAI is the provider key taken from the server's environment. It is set
// once at startup, before requests are served, and never written to the
// database. Only self-hosted builds set it.
var serverAI struct {
	provider ai.Provider
	apiKey   string
}

// ServerAIProvider names the provider whose key came from the environment, or
// "" when there is none.
func ServerAIProvider() string {
	return string(serverAI.provider)
}

// applyMaxTokens returns the user's override if > 0, otherwise the per-operation default.
func applyMaxTokens(operationDefault, userOverride int) int {
	if userOverride > 0 {
		return userOverride
	}
	return operationDefault
}

// platformAIResult bundles the AI client with the platform-configured default model.
type platformAIResult struct {
	Client       ai.Client
	DefaultModel string // may be empty if not configured
	MaxTokens    int    // 0 means use per-operation defaults
}

// resolvePlatformAIClient loads the platform-wide AI settings from the
// platform_ai_settings table, decrypts the API key, and returns an ai.Client
// together with the platform's default model (if configured).
// This is called by all services when a user has ai_provider = "platform".
func resolvePlatformAIClient(ctx context.Context, queries *repository.Queries, encryptor *crypto.Encryptor) (platformAIResult, error) {
	if serverAI.provider != "" {
		client, err := ai.NewClientWithEndpoint(serverAI.provider, serverAI.apiKey, "")
		if err != nil {
			return platformAIResult{}, err
		}
		return platformAIResult{Client: client}, nil
	}

	row, err := queries.GetPlatformAISettings(ctx)
	if err != nil {
		return platformAIResult{}, fmt.Errorf("%w: %s", domain.ErrValidation, msgAINotConfigured)
	}

	provider := ai.Provider(row.AiProvider)

	if len(row.AiApiKey) == 0 {
		return platformAIResult{}, fmt.Errorf("%w: %s", domain.ErrValidation, msgAIKeyNotConfigured)
	}

	apiKey, err := encryptor.Decrypt(row.AiApiKey, platformAISalt)
	if err != nil {
		return platformAIResult{}, fmt.Errorf("%w: failed to decrypt platform AI key", domain.ErrInternal)
	}

	endpointURL := ""
	if row.AiEndpointUrl.Valid {
		endpointURL = row.AiEndpointUrl.String
	}

	client, err := ai.NewClientWithEndpoint(provider, apiKey, endpointURL)
	if err != nil {
		return platformAIResult{}, err
	}

	return platformAIResult{
		Client:       client,
		DefaultModel: row.DefaultModel,
		MaxTokens:    int(row.MaxTokens),
	}, nil
}
