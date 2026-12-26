// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package billing

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// DB is the subset of *pgxpool.Pool the billing provider needs to run
// balance updates and ledger inserts in a single database transaction.
type DB interface {
	Begin(ctx context.Context) (pgx.Tx, error)
}

// CreditPack represents a purchasable credit pack.
type CreditPack struct {
	ID         string // "pack_2", "pack_5", "pack_10"
	Name       string
	Amount     string // Decimal string: "5.00", "10.00", etc.
	PriceCents int64  // Stripe price in cents: 500, 1000, etc.
}

// CreditPacks is the list of available credit packs.
var CreditPacks = map[string]CreditPack{
	"pack_2":  {ID: "pack_2", Name: "$2 Credit Pack", Amount: "2.0000", PriceCents: 200},
	"pack_5":  {ID: "pack_5", Name: "$5 Credit Pack", Amount: "5.0000", PriceCents: 500},
	"pack_10": {ID: "pack_10", Name: "$10 Credit Pack", Amount: "10.0000", PriceCents: 1000},
}

// CheckoutResult contains the result of creating a Stripe Checkout session.
type CheckoutResult struct {
	CheckoutURL string
	SessionID   string
}

// WebhookResult contains the result of processing a Stripe webhook event.
type WebhookResult struct {
	EventType string
	Handled   bool
}

// Config holds configuration for the billing provider.
type Config struct {
	StripeKey     string
	WebhookSecret string
	BaseURL       string // Application base URL for redirect URLs.

	// CreditExpiryMonths returns how many months purchased credits live for. It is
	// a function so a hot-reloaded config applies to the next purchase.
	CreditExpiryMonths func() int
}

// BillingProvider abstracts payment processing.
// Implementation is provided by build-tagged code.
type BillingProvider interface {
	// CreateCheckoutSession creates a Stripe Checkout session for the given credit pack.
	CreateCheckoutSession(ctx context.Context, userID uuid.UUID, packID string, successURL string, cancelURL string) (*CheckoutResult, error)

	// HandleWebhook processes a raw Stripe webhook event.
	// The payload is the raw request body, signature is the Stripe-Signature header value.
	HandleWebhook(ctx context.Context, payload []byte, signature string) (*WebhookResult, error)
}
