// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build !enterprise

package gdpr

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/flaircv/flaircv/backend/internal/domain"
	"github.com/flaircv/flaircv/backend/internal/repository"
	"github.com/flaircv/flaircv/backend/internal/storage"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// ossAccountDeletion implements AccountDeletionService with immediate deletion,
// no grace period and no audit anonymisation.
type ossAccountDeletion struct {
	queries         *repository.Queries
	storageProvider storage.StorageProvider
}

// NewAccountDeletionService creates the account deletion service.
func NewAccountDeletionService(
	queries *repository.Queries,
	storageProvider storage.StorageProvider,
	_ interface{}, // auditLogger — unused in this build
	_ interface{}, // auditPool — unused in this build
) AccountDeletionService {
	return &ossAccountDeletion{
		queries:         queries,
		storageProvider: storageProvider,
	}
}

// RequestDeletion immediately purges the user's data (no grace period).
func (s *ossAccountDeletion) RequestDeletion(ctx context.Context, userID uuid.UUID) (*DeletionStatus, error) {
	pgID := pgtype.UUID{Bytes: userID, Valid: true}

	// Delete all user data.
	if err := s.purgeUser(ctx, pgID, userID.String()); err != nil {
		return nil, err
	}

	return &DeletionStatus{
		DeletionPending:  false,
		HasGracePeriod:   false,
		CanCancel:        false,
		EditionSupported: true,
	}, nil
}

// CancelDeletion is a no-op (deletion is immediate, no grace period).
func (s *ossAccountDeletion) CancelDeletion(_ context.Context, _ uuid.UUID) error {
	return nil // No-op: deletion is immediate.
}

// GetStatus returns the deletion status.
func (s *ossAccountDeletion) GetStatus(ctx context.Context, userID uuid.UUID) (*DeletionStatus, error) {
	pgID := pgtype.UUID{Bytes: userID, Valid: true}
	user, err := s.queries.GetAccountDeletionStatus(ctx, pgID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("%w: user not found", domain.ErrNotFound)
		}
		return nil, fmt.Errorf("getting deletion status: %w", err)
	}

	return &DeletionStatus{
		DeletionPending:  user.DeletionRequestedAt.Valid,
		HasGracePeriod:   false,
		CanCancel:        false,
		EditionSupported: true,
	}, nil
}

// ExecutePendingDeletions is a no-op (deletion is immediate).
func (s *ossAccountDeletion) ExecutePendingDeletions(_ context.Context) (int, error) {
	return 0, nil
}

// Close is a no-op.
func (s *ossAccountDeletion) Close() {}

// purgeUser deletes all data for a user.
func (s *ossAccountDeletion) purgeUser(ctx context.Context, pgID pgtype.UUID, userIDStr string) error {
	// Delete storage files (best-effort).
	files, err := s.storageProvider.List(ctx, userIDStr, "")
	if err == nil {
		for _, f := range files {
			if delErr := s.storageProvider.Delete(ctx, userIDStr, f); delErr != nil {
				slog.Warn("failed to delete storage file during account deletion",
					slog.String("user_id", userIDStr),
					slog.String("path", f),
					slog.String("error", delErr.Error()),
				)
			}
		}
	}

	// Delete all related records.
	// Order matters: delete child records before parent data.
	// credit_transactions references generated_cvs (no CASCADE), so must go first.
	_ = s.queries.DeleteUserRefreshTokens(ctx, pgID)
	_ = s.queries.DeleteUserPasswordResetTokens(ctx, pgID)
	_ = s.queries.DeleteUserCVImports(ctx, pgID)
	_ = s.queries.DeleteUserCreditTransactions(ctx, pgID)
	_ = s.queries.DeleteUserGeneratedCVs(ctx, pgID)
	_ = s.queries.DeleteUserJobApplications(ctx, pgID)
	_ = s.queries.DeleteUserPromptTemplates(ctx, pgID)
	_ = s.queries.DeleteUserCVTemplates(ctx, pgID)
	_ = s.queries.DeleteUserCustomSectionEntries(ctx, pgID)
	_ = s.queries.DeleteUserCustomSections(ctx, pgID)
	_ = s.queries.DeleteUserAccomplishments(ctx, pgID)
	_ = s.queries.DeleteUserSkills(ctx, pgID)
	_ = s.queries.DeleteUserEducation(ctx, pgID)
	_ = s.queries.DeleteUserWorkExperiences(ctx, pgID)

	// Purge user PII and deactivate.
	if err := s.queries.PurgeUserData(ctx, pgID); err != nil {
		return err
	}

	slog.Info("user account deleted (immediate)",
		slog.String("user_id", userIDStr),
	)

	return nil
}
