// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

export {
  useStorageStatus,
  useConnectStorage,
  useDisconnectStorage,
  useExportData,
  useImportData,
} from './hooks/useStorage';

export type { ImportResult } from './hooks/useStorage';

export {
  useVaultStatus,
  useSyncStatus,
  useUnlockVault,
  useLockVault,
  useSetupVaultPassphrase,
  useHydrateFromCloud,
  VAULT_STATUS_KEY,
  SYNC_STATUS_KEY,
} from './hooks/useVault';

export type {
  VaultStatusResponse,
  SyncStatusResponse,
} from './hooks/useVault';
