// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build !enterprise

package service

import (
	"context"

	"github.com/flaircv/flaircv/backend/internal/repository"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// ossCreditGate is the OSS implementation of CreditGate.
// All AI operations are free — no balance checks, no consumption recording.
type ossCreditGate struct{}

// NewCreditGate returns a no-op credit gate for OSS builds.
// All AI operations run without credit checks or consumption tracking.
func NewCreditGate(_ TxBeginner, _ *repository.Queries, _ interface{}, _ interface{}, _ string) CreditGate {
	return &ossCreditGate{}
}

func (g *ossCreditGate) Check(_ context.Context, _ *repository.Queries, _ pgtype.UUID, _ string, _ bool, _ string) (string, error) {
	return "0", nil
}

func (g *ossCreditGate) RecordConsumption(_ context.Context, _ *repository.Queries, _ uuid.UUID, _ string, _ string, _ int, _ int, _ string) {
}

func (g *ossCreditGate) RecordCVConsumption(_ context.Context, _ *repository.Queries, _ uuid.UUID, _ pgtype.UUID, _ string, _ int, _ int, _ string) {
}
