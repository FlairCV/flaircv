// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"

	"github.com/flaircv/flaircv/backend/internal/ai"
	"github.com/flaircv/flaircv/backend/internal/audit"
	"github.com/flaircv/flaircv/backend/internal/crypto"
	"github.com/flaircv/flaircv/backend/internal/domain"
	"github.com/flaircv/flaircv/backend/internal/repository"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// AIProviderData holds the AI provider settings returned to the caller.
type AIProviderData struct {
	Provider       string
	BYOKEnabled    bool // whether this deployment lets users store their own key
	HasAPIKey      bool
	ServerProvider string // provider whose key comes from the environment, or ""
	MaskedAPIKey   string // e.g. "sk-...7x2F" or "" if no key
	EndpointURL    string // custom endpoint URL for openai_compatible provider
	Model          string // user-preferred model name (e.g. "claude-sonnet-5-5", "gpt-4o")
	MaxTokens      int    // user-configured max tokens override (0 = use defaults)
}

// UpdateAIProviderInput holds the input for updating AI provider settings.
type UpdateAIProviderInput struct {
	Provider    string
	APIKey      *string // nil means don't change the key (only when switching to platform)
	EndpointURL *string // custom endpoint URL for openai_compatible provider
	Model       *string // user-preferred model name (nil means don't change)
	MaxTokens   *int    // max tokens override (nil means don't change, 0 means reset to defaults)
}

// AIProviderService handles AI provider settings business logic.
type AIProviderService struct {
	queries     *repository.Queries
	encryptor   *crypto.Encryptor
	auditLogger audit.Logger
	byokEnabled bool
}

// NewAIProviderService creates a new AI provider service. byokEnabled controls
// whether users may store their own provider key; when false, only the
// platform provider can be selected and the key-handling endpoints are refused.
func NewAIProviderService(queries *repository.Queries, encryptor *crypto.Encryptor, auditLogger audit.Logger, byokEnabled bool) *AIProviderService {
	return &AIProviderService{
		queries:     queries,
		encryptor:   encryptor,
		auditLogger: auditLogger,
		byokEnabled: byokEnabled,
	}
}

// errBYOKDisabled is returned by every entry point that would accept or use
// a user-supplied provider key on a deployment that has the feature off.
var errBYOKDisabled = fmt.Errorf("%w: bring-your-own-key is disabled on this deployment", domain.ErrValidation)

// BYOKEnabled reports whether users may store their own provider key.
func (s *AIProviderService) BYOKEnabled() bool {
	return s.byokEnabled
}

// CountUsersWithOwnKey returns how many users still have a non-platform
// provider selected. Used at startup to warn operators who switch BYOK off
// while users have keys stored.
func (s *AIProviderService) CountUsersWithOwnKey(ctx context.Context) (int64, error) {
	count, err := s.queries.CountUsersWithOwnAIKey(ctx)
	if err != nil {
		return 0, fmt.Errorf("counting users with own AI key: %w", err)
	}
	return count, nil
}

// GetAIProvider returns the user's current AI provider settings.
func (s *AIProviderService) GetAIProvider(ctx context.Context, userID uuid.UUID) (*AIProviderData, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}

	row, err := s.queries.GetAIProviderSettings(ctx, pgUserID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("%w: user not found", domain.ErrNotFound)
		}
		return nil, fmt.Errorf("getting AI provider settings: %w", err)
	}

	data := &AIProviderData{
		Provider:       row.AiProvider,
		BYOKEnabled:    s.byokEnabled,
		ServerProvider: ServerAIProvider(),
		HasAPIKey:      len(row.AiApiKey) > 0,
		Model:          row.AiModel,
		MaxTokens:      int(row.AiMaxTokens),
	}

	// Include the endpoint URL for openai_compatible provider.
	if row.AiEndpointUrl.Valid {
		data.EndpointURL = row.AiEndpointUrl.String
	}

	// Mask the API key if one is configured.
	if len(row.AiApiKey) > 0 {
		decryptedKey, err := s.encryptor.Decrypt(row.AiApiKey, userID)
		if err != nil {
			slog.Error("failed to decrypt AI API key",
				slog.String("user_id", userID.String()),
				slog.String("error", err.Error()),
			)
			// Still report that a key exists, just can't mask it properly.
			data.MaskedAPIKey = "***"
		} else {
			data.MaskedAPIKey = maskAPIKey(decryptedKey)
		}
	}

	return data, nil
}

// UpdateAIProvider updates the user's AI provider settings.
func (s *AIProviderService) UpdateAIProvider(ctx context.Context, userID uuid.UUID, input UpdateAIProviderInput) (*AIProviderData, error) {
	if !ai.ValidProvider(input.Provider) {
		return nil, fmt.Errorf("%w: invalid AI provider: %s", domain.ErrValidation, input.Provider)
	}

	provider := ai.Provider(input.Provider)

	if provider != ai.ProviderPlatform && !s.byokEnabled {
		return nil, errBYOKDisabled
	}

	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}

	// BYOK providers require an API key. A save that changes only the model or
	// token override omits the key, so the one already stored is carried over
	// as long as the provider is unchanged; keys are not portable between
	// providers, so a switch always needs a fresh key.
	var existingKey []byte
	var existingKeyID pgtype.Text
	if provider != ai.ProviderPlatform && (input.APIKey == nil || *input.APIKey == "") {
		row, err := s.queries.GetAIProviderSettings(ctx, pgUserID)
		if err != nil {
			return nil, fmt.Errorf("getting AI provider settings: %w", err)
		}
		if row.AiProvider != input.Provider || len(row.AiApiKey) == 0 {
			return nil, fmt.Errorf("%w: API key is required for %s provider", domain.ErrValidation, input.Provider)
		}
		existingKey = row.AiApiKey
		existingKeyID = row.AiKeyID
	}

	// OpenAI-compatible provider requires an endpoint URL.
	if provider == ai.ProviderOpenAICompatible {
		if input.EndpointURL == nil || *input.EndpointURL == "" {
			return nil, fmt.Errorf("%w: endpoint URL is required for openai_compatible provider", domain.ErrValidation)
		}
		// Validate that the endpoint URL is well-formed.
		if _, err := url.ParseRequestURI(*input.EndpointURL); err != nil {
			return nil, fmt.Errorf("%w: invalid endpoint URL: %s", domain.ErrValidation, err.Error())
		}
	}

	// Switching to platform clears the key, endpoint, model and token override.
	params := platformProviderParams(pgUserID)

	if provider != ai.ProviderPlatform {
		params.AiProvider = input.Provider
		params.AiApiKey = existingKey
		params.AiKeyID = existingKeyID

		if input.APIKey != nil && *input.APIKey != "" {
			// Encrypt the new API key.
			encrypted, err := s.encryptor.Encrypt(*input.APIKey, userID)
			if err != nil {
				return nil, fmt.Errorf("encrypting API key: %w", err)
			}
			params.AiApiKey = encrypted
			params.AiKeyID = pgtype.Text{String: "v1", Valid: true}
		}

		// Set endpoint URL for openai_compatible, clear for others.
		if provider == ai.ProviderOpenAICompatible && input.EndpointURL != nil && *input.EndpointURL != "" {
			params.AiEndpointUrl = pgtype.Text{String: *input.EndpointURL, Valid: true}
		}

		// Set model preference if provided.
		if input.Model != nil {
			params.AiModel = *input.Model
		}

		// Set max tokens override if provided.
		if input.MaxTokens != nil {
			params.AiMaxTokens = int32(*input.MaxTokens)
		}
	}

	if err := s.queries.UpdateAIProviderSettings(ctx, params); err != nil {
		return nil, fmt.Errorf("updating AI provider settings: %w", err)
	}

	slog.Info("AI provider updated",
		slog.String("user_id", userID.String()),
		slog.String("provider", input.Provider),
	)

	_ = s.auditLogger.Log(ctx, audit.Event{
		ActorType:    "user",
		ActorID:      userID,
		ActorEmail:   s.lookupActorEmail(ctx, pgUserID),
		EventType:    "ai",
		Action:       "ai.provider_changed",
		ResourceType: "user",
		ResourceID:   userID,
		Metadata: map[string]interface{}{
			"provider":    input.Provider,
			"has_api_key": len(params.AiApiKey) > 0,
		},
	})

	// Return the updated settings.
	return s.GetAIProvider(ctx, userID)
}

// RemoveAIProviderKey deletes the user's stored provider key together with
// the endpoint, model and token override that only make sense alongside it,
// and puts the account back on the platform provider. Always permitted: it is
// the safe direction regardless of whether BYOK is enabled.
func (s *AIProviderService) RemoveAIProviderKey(ctx context.Context, userID uuid.UUID) (*AIProviderData, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}

	if err := s.queries.UpdateAIProviderSettings(ctx, platformProviderParams(pgUserID)); err != nil {
		return nil, fmt.Errorf("removing AI provider key: %w", err)
	}

	slog.Info("AI provider key removed",
		slog.String("user_id", userID.String()),
	)

	_ = s.auditLogger.Log(ctx, audit.Event{
		ActorType:    "user",
		ActorID:      userID,
		ActorEmail:   s.lookupActorEmail(ctx, pgUserID),
		EventType:    "ai",
		Action:       "ai.key_removed",
		ResourceType: "user",
		ResourceID:   userID,
		Metadata: map[string]interface{}{
			"provider": string(ai.ProviderPlatform),
		},
	})

	return s.GetAIProvider(ctx, userID)
}

// platformProviderParams is the row state for a user on the platform provider:
// no key, no key id, no endpoint, no model, no token override.
func platformProviderParams(pgUserID pgtype.UUID) repository.UpdateAIProviderSettingsParams {
	return repository.UpdateAIProviderSettingsParams{
		ID:            pgUserID,
		AiProvider:    string(ai.ProviderPlatform),
		AiApiKey:      nil,
		AiKeyID:       pgtype.Text{Valid: false},
		AiEndpointUrl: pgtype.Text{Valid: false},
		AiModel:       "",
		AiMaxTokens:   0,
	}
}

// lookupActorEmail returns the user's email for audit events, or "" when the
// lookup fails; audit must never block the operation it describes.
func (s *AIProviderService) lookupActorEmail(ctx context.Context, pgUserID pgtype.UUID) string {
	u, err := s.queries.GetUserByID(ctx, pgUserID)
	if err != nil {
		return ""
	}
	return u.Email
}

// ValidateAIProvider tests the user's configured API key by making a lightweight call.
func (s *AIProviderService) ValidateAIProvider(ctx context.Context, userID uuid.UUID) error {
	if !s.byokEnabled {
		return errBYOKDisabled
	}

	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}

	row, err := s.queries.GetAIProviderSettings(ctx, pgUserID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return fmt.Errorf("%w: user not found", domain.ErrNotFound)
		}
		return fmt.Errorf("getting AI provider settings: %w", err)
	}

	provider := ai.Provider(row.AiProvider)

	if provider == ai.ProviderPlatform {
		return fmt.Errorf("%w: cannot validate platform provider — no user key to test", domain.ErrValidation)
	}

	if len(row.AiApiKey) == 0 {
		return fmt.Errorf("%w: no API key configured", domain.ErrValidation)
	}

	// Decrypt the API key.
	apiKey, err := s.encryptor.Decrypt(row.AiApiKey, userID)
	if err != nil {
		return fmt.Errorf("%w: failed to decrypt API key", domain.ErrInternal)
	}

	// Create a client and validate.
	endpointURL := ""
	if row.AiEndpointUrl.Valid {
		endpointURL = row.AiEndpointUrl.String
	}

	client, err := ai.NewClientWithEndpoint(provider, apiKey, endpointURL)
	if err != nil {
		return fmt.Errorf("%w: invalid AI provider or API key", domain.ErrValidation)
	}

	if err := client.Validate(ctx); err != nil {
		slog.Warn("AI provider key validation failed",
			slog.String("user_id", userID.String()),
			slog.String("provider", string(provider)),
			slog.String("error", err.Error()),
		)
		return fmt.Errorf("%w: %s", domain.ErrValidation, keyValidationFailure(err))
	}

	slog.Info("AI provider key validated",
		slog.String("user_id", userID.String()),
		slog.String("provider", string(provider)),
	)

	return nil
}

// TestAIEndpointInput holds the input for testing an OpenAI-compatible endpoint.
type TestAIEndpointInput struct {
	APIKey      string
	EndpointURL string
}

// TestAIEndpoint tests an OpenAI-compatible endpoint with the provided credentials
// without saving them. Creates a temporary client and makes a minimal completion request.
func (s *AIProviderService) TestAIEndpoint(ctx context.Context, input TestAIEndpointInput) error {
	if !s.byokEnabled {
		return errBYOKDisabled
	}
	if input.APIKey == "" {
		return fmt.Errorf("%w: API key is required", domain.ErrValidation)
	}
	if input.EndpointURL == "" {
		return fmt.Errorf("%w: endpoint URL is required", domain.ErrValidation)
	}
	if _, err := url.ParseRequestURI(input.EndpointURL); err != nil {
		return fmt.Errorf("%w: invalid endpoint URL: %s", domain.ErrValidation, err.Error())
	}

	client := ai.NewOpenAICompatibleClient(input.APIKey, input.EndpointURL)

	if err := client.Validate(ctx); err != nil {
		slog.Warn("AI endpoint test failed",
			slog.String("endpoint_url", input.EndpointURL),
			slog.String("error", err.Error()),
		)
		return fmt.Errorf("%w: endpoint test failed — check that the URL is correct and the API key is valid", domain.ErrValidation)
	}

	slog.Info("AI endpoint test succeeded",
		slog.String("endpoint_url", input.EndpointURL),
	)

	return nil
}

// ListAIModelsInput holds the input for fetching available models from a provider.
type ListAIModelsInput struct {
	Provider    string
	APIKey      string
	EndpointURL string
}

// ListAIModels creates a temporary client for the given provider and queries
// the available models. Returns model IDs that can be used in a dropdown.
func (s *AIProviderService) ListAIModels(ctx context.Context, input ListAIModelsInput) ([]ai.ModelInfo, error) {
	if !s.byokEnabled {
		return nil, errBYOKDisabled
	}

	provider := ai.Provider(input.Provider)

	if !ai.ValidProvider(input.Provider) || provider == ai.ProviderPlatform {
		return nil, fmt.Errorf("%w: invalid provider for model listing: %s", domain.ErrValidation, input.Provider)
	}

	if input.APIKey == "" {
		return nil, fmt.Errorf("%w: API key is required", domain.ErrValidation)
	}

	if provider == ai.ProviderOpenAICompatible {
		if input.EndpointURL == "" {
			return nil, fmt.Errorf("%w: endpoint URL is required for openai_compatible provider", domain.ErrValidation)
		}
		if _, err := url.ParseRequestURI(input.EndpointURL); err != nil {
			return nil, fmt.Errorf("%w: invalid endpoint URL: %s", domain.ErrValidation, err.Error())
		}
	}

	client, err := ai.NewClientWithEndpoint(provider, input.APIKey, input.EndpointURL)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", domain.ErrValidation, err.Error())
	}

	lister, ok := client.(ai.ModelLister)
	if !ok {
		return nil, fmt.Errorf("%w: provider %s does not support model listing", domain.ErrValidation, input.Provider)
	}

	models, err := lister.ListModels(ctx)
	if err != nil {
		slog.Warn("failed to fetch models from provider",
			slog.String("provider", input.Provider),
			slog.String("error", err.Error()),
		)
		return nil, fmt.Errorf("%w: failed to fetch models — check that the API key and endpoint are correct", domain.ErrValidation)
	}

	return models, nil
}

// ResolveClient creates an AI client for the given user based on their settings.
// This is used by the AI pipeline to get the right client for a generation request.
func (s *AIProviderService) ResolveClient(ctx context.Context, userID uuid.UUID) (ai.Client, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}

	row, err := s.queries.GetAIProviderSettings(ctx, pgUserID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("%w: user not found", domain.ErrNotFound)
		}
		return nil, fmt.Errorf("getting AI provider settings: %w", err)
	}

	provider := ai.Provider(row.AiProvider)

	if provider == ai.ProviderPlatform {
		res, err := resolvePlatformAIClient(ctx, s.queries, s.encryptor)
		if err != nil {
			return nil, err
		}
		return res.Client, nil
	}

	if len(row.AiApiKey) == 0 {
		return nil, fmt.Errorf("%w: no API key configured — set one in Settings > AI Provider", domain.ErrValidation)
	}

	apiKey, err := s.encryptor.Decrypt(row.AiApiKey, userID)
	if err != nil {
		return nil, fmt.Errorf("%w: failed to decrypt API key", domain.ErrInternal)
	}

	endpointURL := ""
	if row.AiEndpointUrl.Valid {
		endpointURL = row.AiEndpointUrl.String
	}

	return ai.NewClientWithEndpoint(provider, apiKey, endpointURL)
}

// maskAPIKey returns a masked version of the API key.
// Shows first 3 and last 4 characters: "sk-...7x2F"
func maskAPIKey(key string) string {
	if len(key) <= 8 {
		return "***"
	}
	return key[:3] + "..." + key[len(key)-4:]
}

// keyValidationFailure tells apart a server that never answered from one that
// refused the request, so the advice points at the setting that is wrong.
func keyValidationFailure(err error) string {
	var pe *ai.ProviderError
	if errors.As(err, &pe) {
		switch pe.Status {
		case 0:
			return "could not reach the AI provider — check the endpoint URL and that the server is running"
		case http.StatusUnauthorized, http.StatusForbidden:
			return "API key validation failed — check that the key is correct and has sufficient permissions"
		default:
			return fmt.Sprintf("the AI provider answered HTTP %d — check the endpoint URL, model and key", pe.Status)
		}
	}
	return "API key validation failed — check that the key is correct and has sufficient permissions"
}
