// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build !enterprise

package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCreditExpiryWorker_SweepIsANoOpInOSS(t *testing.T) {
	assert.NoError(t, (&CreditExpiryWorker{}).sweepAll(context.Background(), "boot"))
}

func TestCreditExpiryWorker_NoChecksInOSS(t *testing.T) {
	checks, err := (&CreditExpiryWorker{}).Checks(context.Background())

	assert.NoError(t, err)
	assert.Empty(t, checks)
}
