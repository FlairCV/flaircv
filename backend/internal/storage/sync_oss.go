// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build !enterprise

package storage

import (
	"context"
	"fmt"

	"github.com/flaircv/flaircv/backend/internal/crypto"
	"github.com/flaircv/flaircv/backend/internal/vault"
	"github.com/google/uuid"
)

// SyncService is a no-op sync service stub.
type SyncService struct{}

// NewSyncService returns a no-op sync service.
func NewSyncService(_ interface{}, _ interface{}, _ *crypto.Encryptor, _ vault.Vault, _ Config, _ StorageProvider) *SyncService {
	return &SyncService{}
}

var errSyncNotAvailable = fmt.Errorf("data sync is not available")

func (s *SyncService) SyncUser(_ context.Context, _ uuid.UUID, _ string, _ string) error {
	return errSyncNotAvailable
}

func (s *SyncService) RestoreUser(_ context.Context, _ uuid.UUID, _ string, _ string) error {
	return errSyncNotAvailable
}

func (s *SyncService) PurgeUserContent(_ context.Context, _ uuid.UUID) error {
	return errSyncNotAvailable
}

// ResolveProviderForUser reports that there is no per-user backend to resolve.
// OSS has only platform storage, and the handler's OSS seam never calls this —
// it returns the platform provider directly. The method exists so the type
// still satisfies handler.UserProviderResolver, which is declared in both
// editions so the handler compiles unchanged.
func (s *SyncService) ResolveProviderForUser(_ context.Context, _ uuid.UUID) (StorageProvider, error) {
	return nil, errSyncNotAvailable
}
