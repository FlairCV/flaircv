// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build !enterprise

package service

import (
	"context"

	"github.com/google/uuid"
)

// GetCredits returns an empty credit overview in OSS builds.
// Credits are not used in the open-source edition.
func (s *CreditService) GetCredits(_ context.Context, _ uuid.UUID, _, _ int32) (*CreditOverview, error) {
	return &CreditOverview{
		Balance:           "0.0000",
		TotalExpiring30d:  "0.0000",
		Transactions:      []CreditTransactionItem{},
		TotalTransactions: 0,
	}, nil
}

// GetOperationPrices returns an empty price list in OSS builds.
// All AI operations are free in the open-source edition.
func (s *CreditService) GetOperationPrices(_ context.Context) ([]OperationPriceItem, error) {
	return []OperationPriceItem{}, nil
}
