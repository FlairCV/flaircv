// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build !enterprise

package service

import "github.com/flaircv/flaircv/backend/internal/ai"

const (
	msgAINotConfigured    = "no AI provider is connected — set one up in Settings > AI Provider"
	msgAIKeyNotConfigured = msgAINotConfigured
)

// SetServerAIKeys makes a key from the environment the default for every user
// who has not saved their own. Anthropic wins when both are set.
func SetServerAIKeys(anthropicKey, openAIKey string) {
	switch {
	case anthropicKey != "":
		serverAI.provider, serverAI.apiKey = ai.ProviderAnthropic, anthropicKey
	case openAIKey != "":
		serverAI.provider, serverAI.apiKey = ai.ProviderOpenAI, openAIKey
	default:
		serverAI.provider, serverAI.apiKey = "", ""
	}
}
