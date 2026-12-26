// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

/** The FlairCV mark. public/favicon.svg is its one source in the web app. */
export function BrandLogo({ className }: { className?: string }) {
  return <img src="/favicon.svg?v=2" alt="" aria-hidden="true" className={`shrink-0 ${className ?? ''}`} />;
}
