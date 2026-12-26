// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

/**
 * Stub exports for enterprise components in OSS builds.
 * Vite aliases `@/features/enterprise` to this file when VITE_EDITION !== 'enterprise'.
 * All enterprise exports resolve to null so tree-shaking eliminates dead imports.
 *
 * Typed as `ComponentType | null` so truthiness checks in consuming code
 * narrow correctly: `if (AccountDeletion) { <AccountDeletion /> }`.
 */
export const AccountDeletion: React.ComponentType | null = null;
export const SSEProgress: React.ComponentType | null = null;
export const StorageSettings: React.ComponentType<{ currentProvider: string }> | null = null;
export const StripeCheckout: React.ComponentType | null = null;
export const VaultPassphraseDialog: React.ComponentType<{
  open: boolean;
  onOpenChange: (open: boolean) => void;
  mode: 'setup' | 'unlock';
}> | null = null;
export const SyncStatus: React.ComponentType | null = null;
export const StorageRequiredBanner: React.ComponentType | null = null;
export const HydrationOverlay: React.ComponentType | null = null;
export const VaultRelockBanner: React.ComponentType | null = null;
export const FeedbackBubble: React.ComponentType | null = null;
export const ExperienceLinkSettings: React.ComponentType | null = null;
export const ExperienceLinkDetails: React.ComponentType<{
  jobId: string;
  cvVersion: string | number;
}> | null = null;
