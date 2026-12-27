// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

// A self-hosted install has no privacy policy of its own: the data goes to the
// provider its owner configured.
export function AIConsentStatement() {
  return (
    <p>
      By proceeding, you acknowledge and consent to the remaining CV content
      being transmitted to the AI provider configured for this installation,
      under that provider&apos;s privacy terms.
    </p>
  );
}
