// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"

	"github.com/flaircv/flaircv/backend/internal/repository"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// TxBeginner is the subset of *pgxpool.Pool the credit gate needs to run a
// balance deduction and its ledger insert in one database transaction.
type TxBeginner interface {
	Begin(ctx context.Context) (pgx.Tx, error)
}

// CreditGate abstracts credit-checking and credit-consumption logic so that
// OSS builds skip all credit operations (everything is free) while enterprise
// builds enforce balance checks and record consumption transactions.
//
// Every AI service receives a CreditGate via its constructor. Before calling
// the AI provider the service calls Check(); after a successful AI call the
// service calls RecordConsumption().
type CreditGate interface {
	// Check validates that the user has enough credits for the given operation.
	// Returns the resolved price string ("0" means free / no charge).
	// In OSS builds this always returns ("0", nil).
	Check(ctx context.Context, queries *repository.Queries, userID pgtype.UUID, operationID string, isBYOK bool, fallbackPrice string) (price string, err error)

	// RecordConsumption deducts credits and records a consumption transaction.
	// In OSS builds this is a no-op.
	RecordConsumption(ctx context.Context, queries *repository.Queries, userID uuid.UUID, operationType string, description string, inputTokens int, outputTokens int, price string)

	// RecordCVConsumption is like RecordConsumption but additionally records the
	// generated CV ID and checks whether a low-credit warning email should be
	// sent. Only CV generation needs this variant; all other services use
	// RecordConsumption.
	RecordCVConsumption(ctx context.Context, queries *repository.Queries, userID uuid.UUID, cvID pgtype.UUID, price string, inputTokens int, outputTokens int, totalCost string)
}
