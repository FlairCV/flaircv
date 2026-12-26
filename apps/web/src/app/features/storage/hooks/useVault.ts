// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

/**
 * OSS stub for vault hooks. Enterprise builds swap this file for
 * useVault_enterprise.ts via the editionOverride Vite plugin.
 *
 * All hooks return no-op / empty state so tree-shaking eliminates
 * them in OSS builds.
 */

import { useQuery, useMutation } from '@tanstack/react-query';
import type { components } from '@flaircv/api-client';

export const VAULT_STATUS_KEY = ['vault-status'] as const;
export const SYNC_STATUS_KEY = ['sync-status'] as const;

// Generated from api/openapi.yaml (D6). These were hand-written interfaces
// kept in parallel with the endpoints, which is how `indicator` and
// `needs_storage_reconnect` — the two fields the sync badge reads — came to be
// typed by hand in two files with nothing checking them against the server.
export type VaultStatusResponse = components['schemas']['VaultStatusResponse'];
export type SyncStatusResponse = components['schemas']['SyncStatusResponse'];

/** No-op in OSS — vault is not used. */
export function useVaultStatus() {
  return useQuery({
    queryKey: VAULT_STATUS_KEY,
    queryFn: async (): Promise<VaultStatusResponse> => ({
      unlocked: true,
      storage_provider: 'platform',
    }),
    enabled: false,
  });
}

/** No-op in OSS — sync is not used. */
export function useSyncStatus() {
  return useQuery({
    queryKey: SYNC_STATUS_KEY,
    queryFn: async (): Promise<SyncStatusResponse> => ({
      storage_provider: 'platform',
      data_hydrated: true,
      needs_storage_reconnect: false,
      has_vault_passphrase: false,
      vault_unlocked: true,
      has_password: true,
      indicator: 'green',
    }),
    enabled: false,
  });
}

/** No-op in OSS. */
export function useUnlockVault() {
  return useMutation({
    mutationFn: async (_decryptionKeyBase64: string) =>
      ({ status: 'noop', needs_hydration: false }) as const,
  });
}

/** No-op in OSS. */
export function useLockVault() {
  return useMutation({
    mutationFn: async () => ({ status: 'noop' }) as const,
  });
}

/** No-op in OSS. */
export function useSetupVaultPassphrase() {
  return useMutation({
    mutationFn: async (_params: {
      passphrase: string;
      decryptionKeyBase64: string;
    }) => ({ status: 'noop' }) as const,
  });
}

/** No-op in OSS. */
export function useHydrateFromCloud() {
  return useMutation({
    mutationFn: async () => ({ status: 'noop' }) as const,
  });
}
