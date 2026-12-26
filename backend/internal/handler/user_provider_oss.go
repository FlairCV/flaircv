// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build !enterprise

package handler

import (
	"context"

	"github.com/flaircv/flaircv/backend/internal/storage"
	"github.com/google/uuid"
)

// UserProviderResolver exists so the handler compiles in both editions. OSS has
// no bring-your-own cloud storage, so nothing implements it.
type UserProviderResolver interface {
	ResolveProviderForUser(ctx context.Context, userID uuid.UUID) (storage.StorageProvider, error)
}

// resolveUserProvider always returns the platform provider in OSS: it is the
// only backend there is, and it is the user's storage rather than a fallback.
func resolveUserProvider(
	_ context.Context,
	_ UserProviderResolver,
	platform storage.StorageProvider,
	_ uuid.UUID,
) (storage.StorageProvider, error) {
	return platform, nil
}
