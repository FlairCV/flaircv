// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build !enterprise

package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSetServerAIKeys(t *testing.T) {
	t.Cleanup(func() { SetServerAIKeys("", "") })

	for _, tc := range []struct{ name, anthropic, openai, want string }{
		{"none", "", "", ""},
		{"anthropic", "a", "", "anthropic"},
		{"openai", "", "o", "openai"},
		{"both prefers anthropic", "a", "o", "anthropic"},
	} {
		SetServerAIKeys(tc.anthropic, tc.openai)
		assert.Equal(t, tc.want, ServerAIProvider(), tc.name)
	}
}

func TestResolvePlatformAIClientUsesServerKey(t *testing.T) {
	t.Cleanup(func() { SetServerAIKeys("", "") })
	SetServerAIKeys("", "sk-test")

	// No queries or encryptor: the database must not be consulted.
	res, err := resolvePlatformAIClient(context.Background(), nil, nil)

	require.NoError(t, err)
	assert.NotNil(t, res.Client)
}
