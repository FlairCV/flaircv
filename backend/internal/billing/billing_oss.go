// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build !enterprise

package billing

import (
	"context"
	"fmt"

	"github.com/flaircv/flaircv/backend/internal/domain"
	"github.com/flaircv/flaircv/backend/internal/repository"
	"github.com/google/uuid"
)

type ossBillingProvider struct{}

// NewBillingProvider returns a billing provider that returns ErrNotAvailable
// for all payment operations. Credit balances are managed manually by admins.
func NewBillingProvider(_ Config, _ DB, _ *repository.Queries) BillingProvider {
	return &ossBillingProvider{}
}

func (p *ossBillingProvider) CreateCheckoutSession(_ context.Context, _ uuid.UUID, _ string, _ string, _ string) (*CheckoutResult, error) {
	return nil, fmt.Errorf("%w: stripe billing is not available — credit balances are managed manually by admins", domain.ErrNotAvailable)
}

func (p *ossBillingProvider) HandleWebhook(_ context.Context, _ []byte, _ string) (*WebhookResult, error) {
	return nil, fmt.Errorf("%w: stripe webhooks are not available", domain.ErrNotAvailable)
}
