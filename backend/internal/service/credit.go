// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"time"

	"github.com/flaircv/flaircv/backend/internal/repository"
	"github.com/google/uuid"
)

// CreditOverview is the combined response for the credits page.
type CreditOverview struct {
	Balance           string
	NextExpiry        *CreditExpirySummary // nil when no credits are due to expire
	TotalExpiring30d  string
	Transactions      []CreditTransactionItem
	TotalTransactions int64
}

// CreditExpirySummary describes the user's earliest upcoming credit expiry.
type CreditExpirySummary struct {
	Amount    string // total of all lots expiring on ExpiresAt
	ExpiresAt time.Time
}

// CreditTransactionItem is a single credit transaction for display.
type CreditTransactionItem struct {
	ID            uuid.UUID
	Type          string
	Amount        string
	BalanceAfter  string
	OperationType *string
	Description   *string
	InputTokens   *int32
	OutputTokens  *int32
	ExpiresAt     *time.Time
	CreatedAt     time.Time
}

// OperationPriceItem is a single operation price for display.
type OperationPriceItem struct {
	ID        string
	Name      string
	Price     string
	ByokPrice string
}

// CreditService handles credit balance and transaction history business logic.
type CreditService struct {
	queries *repository.Queries
}

// NewCreditService creates a new credit service.
func NewCreditService(queries *repository.Queries) *CreditService {
	return &CreditService{queries: queries}
}
