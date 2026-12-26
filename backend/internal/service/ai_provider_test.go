// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"

	"github.com/flaircv/flaircv/backend/internal/domain"
	"github.com/flaircv/flaircv/backend/internal/service/testutil"
)

func TestAIProviderService_UpdateAIProvider_Validation(t *testing.T) {
	svc := NewAIProviderService(nil, nil, &testutil.MockAuditLogger{}, true)
	ctx := context.Background()

	t.Run("invalid provider", func(t *testing.T) {
		_, err := svc.UpdateAIProvider(ctx, [16]byte{}, UpdateAIProviderInput{
			Provider: "invalid_provider",
		})
		assert.True(t, errors.Is(err, domain.ErrValidation))
	})
}

// With bring-your-own-key switched off, every path that would accept or use a
// user-supplied key must be refused before it touches the database or a
// provider. The queries are nil here on purpose: reaching them would panic,
// which is exactly the regression this guards against.
func TestAIProviderService_BYOKDisabled(t *testing.T) {
	svc := NewAIProviderService(nil, nil, &testutil.MockAuditLogger{}, false)
	ctx := context.Background()
	key := "sk-test-key"

	assert.False(t, svc.BYOKEnabled())

	for _, provider := range []string{"anthropic", "openai", "openai_compatible"} {
		t.Run("update rejects "+provider, func(t *testing.T) {
			endpoint := "https://example.com/v1/chat/completions"
			_, err := svc.UpdateAIProvider(ctx, [16]byte{}, UpdateAIProviderInput{
				Provider:    provider,
				APIKey:      &key,
				EndpointURL: &endpoint,
			})
			assert.True(t, errors.Is(err, domain.ErrValidation))
			assert.Contains(t, err.Error(), "disabled")
		})
	}

	t.Run("validate is refused", func(t *testing.T) {
		err := svc.ValidateAIProvider(ctx, [16]byte{})
		assert.True(t, errors.Is(err, domain.ErrValidation))
		assert.Contains(t, err.Error(), "disabled")
	})

	t.Run("test endpoint is refused", func(t *testing.T) {
		err := svc.TestAIEndpoint(ctx, TestAIEndpointInput{
			APIKey:      key,
			EndpointURL: "https://example.com/v1/chat/completions",
		})
		assert.True(t, errors.Is(err, domain.ErrValidation))
		assert.Contains(t, err.Error(), "disabled")
	})

	t.Run("list models is refused", func(t *testing.T) {
		_, err := svc.ListAIModels(ctx, ListAIModelsInput{
			Provider: "openai",
			APIKey:   key,
		})
		assert.True(t, errors.Is(err, domain.ErrValidation))
		assert.Contains(t, err.Error(), "disabled")
	})
}

func TestPlatformProviderParams_ClearsEverything(t *testing.T) {
	params := platformProviderParams(pgtype.UUID{Bytes: [16]byte{1}, Valid: true})

	assert.Equal(t, "platform", params.AiProvider)
	assert.Nil(t, params.AiApiKey)
	assert.False(t, params.AiKeyID.Valid)
	assert.False(t, params.AiEndpointUrl.Valid)
	assert.Equal(t, "", params.AiModel)
	assert.Equal(t, int32(0), params.AiMaxTokens)
}

func TestAIProviderService_TestAIEndpoint_Validation(t *testing.T) {
	svc := NewAIProviderService(nil, nil, &testutil.MockAuditLogger{}, true)
	ctx := context.Background()

	t.Run("empty API key", func(t *testing.T) {
		err := svc.TestAIEndpoint(ctx, TestAIEndpointInput{
			APIKey:      "",
			EndpointURL: "http://localhost:8080",
		})
		assert.True(t, errors.Is(err, domain.ErrValidation))
	})

	t.Run("empty endpoint URL", func(t *testing.T) {
		err := svc.TestAIEndpoint(ctx, TestAIEndpointInput{
			APIKey:      "sk-test",
			EndpointURL: "",
		})
		assert.True(t, errors.Is(err, domain.ErrValidation))
	})

	t.Run("invalid endpoint URL", func(t *testing.T) {
		err := svc.TestAIEndpoint(ctx, TestAIEndpointInput{
			APIKey:      "sk-test",
			EndpointURL: "not a url",
		})
		assert.True(t, errors.Is(err, domain.ErrValidation))
	})
}

func TestAIProviderData_StructFields(t *testing.T) {
	data := AIProviderData{
		Provider:     "openai",
		BYOKEnabled:  true,
		HasAPIKey:    true,
		MaskedAPIKey: "sk-...abcd",
		EndpointURL:  "",
		Model:        "gpt-4o",
	}
	assert.Equal(t, "openai", data.Provider)
	assert.True(t, data.HasAPIKey)
	assert.Equal(t, "gpt-4o", data.Model)
}

func TestMaskAPIKey_InProvider(t *testing.T) {
	// Test via the exported function.
	assert.Equal(t, "sk-...bcde", maskAPIKey("sk-test-abcde"))
}
