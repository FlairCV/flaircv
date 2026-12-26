// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

import { useQuery } from '@tanstack/react-query';

interface VersionInfo {
  /** Backend API version (e.g. "1.2.0" or "dev"). */
  api: string;
  /** Backend edition ("oss" | "enterprise"). */
  edition: string;
  /** Short git commit SHA of the backend build. */
  commit: string;
  /** Frontend app version injected at build time. */
  app: string;
}

/**
 * Fetches version information from the backend /healthz endpoint
 * and combines it with the frontend build-time version.
 */
export function useVersionInfo() {
  return useQuery({
    queryKey: ['version-info'],
    queryFn: async (): Promise<VersionInfo> => {
      const res = await fetch('/healthz');

      if (!res.ok) {
        throw new Error('Failed to fetch version info');
      }

      const data = await res.json();

      return {
        api: data.version ?? 'unknown',
        edition: data.edition ?? 'unknown',
        commit: data.commit ?? 'unknown',
        app: import.meta.env.VITE_APP_VERSION || 'dev',
      };
    },
    staleTime: Infinity,
    gcTime: Infinity,
  });
}
