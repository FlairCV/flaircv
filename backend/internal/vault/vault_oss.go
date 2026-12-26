// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build !enterprise

package vault

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// ossVault is a no-op Vault stub. All methods return ErrVaultDisabled.
type ossVault struct{}

// NewVault returns a no-op vault. The parameters are accepted but ignored so
// the constructor signature is identical across builds.
func NewVault(redisURL string, masterKey string, ttlMinutes int) (Vault, error) {
	return &ossVault{}, nil
}

func (v *ossVault) Store(_ context.Context, _ uuid.UUID, _ []byte) error {
	return ErrVaultDisabled
}

func (v *ossVault) Retrieve(_ context.Context, _ uuid.UUID) ([]byte, error) {
	return nil, ErrVaultDisabled
}

func (v *ossVault) Delete(_ context.Context, _ uuid.UUID) error {
	return ErrVaultDisabled
}

func (v *ossVault) Refresh(_ context.Context, _ uuid.UUID) error {
	return ErrVaultDisabled
}

func (v *ossVault) IsUnlocked(_ context.Context, _ uuid.UUID) (bool, error) {
	return false, nil
}

func (v *ossVault) TTL(_ context.Context, _ uuid.UUID) (time.Duration, error) {
	return 0, ErrVaultDisabled
}

func (v *ossVault) Close() error {
	return nil
}
