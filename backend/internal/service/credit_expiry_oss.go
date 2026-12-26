// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build !enterprise

package service

import (
	"context"

	"github.com/flaircv/flaircv/backend/internal/jobs"
)

// creditExpirySupported is false in OSS: credits are not used, so the worker
// exits immediately and no credit lot is ever created.
const creditExpirySupported = false

// sweepAll is a no-op in OSS.
func (w *CreditExpiryWorker) sweepAll(_ context.Context, _ string) error {
	return nil
}

// Checks has nothing to report in OSS, which has no credits to expire.
func (w *CreditExpiryWorker) Checks(_ context.Context) ([]jobs.Check, error) {
	return nil, nil
}
