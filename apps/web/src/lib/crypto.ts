// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

/**
 * OSS stub for crypto utilities. Enterprise builds swap this file for
 * crypto_enterprise.ts via the editionOverride Vite plugin.
 *
 * In OSS, vault key derivation is never called (no cloud sync), but
 * the function signatures exist for type-checking purposes.
 */

/** No-op in OSS — vault key derivation is enterprise-only. */
export async function deriveVaultKey(
  _secret: string,
  _userUUID: string,
): Promise<Uint8Array> {
  throw new Error('Vault key derivation is not available in OSS edition');
}

/** Encode bytes as base64 for JSON transport. */
export function bytesToBase64(bytes: Uint8Array): string {
  let binary = '';
  for (let i = 0; i < bytes.length; i++) {
    binary += String.fromCharCode(bytes[i]!);
  }
  return btoa(binary);
}
