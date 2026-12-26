// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

// OSS base stub — enterprise builds swap to vault-passphrase-dialog_enterprise.tsx.

interface VaultPassphraseDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  mode: 'setup' | 'unlock';
}

/** No-op in OSS — vault passphrase is enterprise-only. */
export function VaultPassphraseDialog(_props: VaultPassphraseDialogProps) {
  return null;
}
