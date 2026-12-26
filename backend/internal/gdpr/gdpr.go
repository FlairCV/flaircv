// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package gdpr

import (
	"context"

	"github.com/google/uuid"
)

// DeletionStatus represents the current account deletion state for a user.
type DeletionStatus struct {
	DeletionPending  bool   `json:"deletion_pending"`
	RequestedAt      string `json:"requested_at,omitempty"`
	ScheduledAt      string `json:"scheduled_at,omitempty"`
	GracePeriodEnds  string `json:"grace_period_ends,omitempty"`
	HasGracePeriod   bool   `json:"has_grace_period"`
	CanCancel        bool   `json:"can_cancel"`        // true if within grace period
	EditionSupported bool   `json:"edition_supported"` // true if GDPR deletion is available
}

// AccountDeletionService abstracts the account deletion pipeline.
// Implementation is provided by build-tagged code.
type AccountDeletionService interface {
	// RequestDeletion initiates account deletion.
	RequestDeletion(ctx context.Context, userID uuid.UUID) (*DeletionStatus, error)

	// CancelDeletion cancels a pending deletion within the grace period.
	CancelDeletion(ctx context.Context, userID uuid.UUID) error

	// GetStatus returns the current deletion status for a user.
	GetStatus(ctx context.Context, userID uuid.UUID) (*DeletionStatus, error)

	// ExecutePendingDeletions processes all users whose grace period has expired.
	ExecutePendingDeletions(ctx context.Context) (int, error)

	// Close stops any background goroutines.
	Close()
}
