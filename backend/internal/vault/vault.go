// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package vault

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

// ErrVaultLocked is returned when the user's vault key is not available (expired or never stored).
var ErrVaultLocked = errors.New("vault: user vault is locked")

// ErrVaultDisabled is returned when the vault feature is not configured.
var ErrVaultDisabled = errors.New("vault: feature not available")

// Vault manages the temporary storage of user-derived decryption keys.
// When configured, keys are stored in Redis encrypted with the server
// master key. Keys have a configurable TTL and are automatically
// evicted when the TTL expires.
// Implementation is provided by build-tagged code.
type Vault interface {
	// Store encrypts the user's decryption key with the server master key
	// and stores it in the vault with the configured TTL.
	Store(ctx context.Context, userID uuid.UUID, decryptionKey []byte) error

	// Retrieve fetches and decrypts the user's decryption key from the vault.
	// Returns ErrVaultLocked if the key has expired or was never stored.
	Retrieve(ctx context.Context, userID uuid.UUID) ([]byte, error)

	// Delete removes the user's decryption key from the vault (explicit lock).
	Delete(ctx context.Context, userID uuid.UUID) error

	// Refresh extends the TTL on the user's vault key without retrieving it.
	// This is called by the heartbeat middleware on every authenticated request.
	// Returns ErrVaultLocked if the key does not exist.
	Refresh(ctx context.Context, userID uuid.UUID) error

	// IsUnlocked checks whether the user's vault key exists without retrieving it.
	IsUnlocked(ctx context.Context, userID uuid.UUID) (bool, error)

	// TTL returns the remaining time-to-live on the user's vault key.
	// Returns 0 and ErrVaultLocked if the key does not exist.
	TTL(ctx context.Context, userID uuid.UUID) (time.Duration, error)

	// Close releases any resources held by the vault (e.g. Redis connection).
	Close() error
}
