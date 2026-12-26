// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

import { useQuery } from '@tanstack/react-query';
import { useAuthStore } from '@/app/stores/auth-store';

interface TemplateSyncStatus {
  /** Whether the FLAIRCV_TEMPLATES_REPO_URL environment variable is set. */
  configured: boolean;
  /** ISO timestamp of the last successful sync, if any. */
  last_sync?: string;
  /** Error message from the last sync attempt, if any. */
  error?: string;
}

const SYNC_STATUS_QUERY_KEY = ['template-sync-status'] as const;

/**
 * Fetches template sync status from the backend.
 * Returns whether the template git repo is configured and any sync errors.
 */
export function useTemplateSyncStatus() {
  return useQuery({
    queryKey: SYNC_STATUS_QUERY_KEY,
    queryFn: async (): Promise<TemplateSyncStatus> => {
      const { accessToken } = useAuthStore.getState();

      const res = await fetch('/api/v1/system/template-sync-status', {
        headers: accessToken
          ? { Authorization: `Bearer ${accessToken}` }
          : {},
      });

      if (!res.ok) {
        throw new Error('Failed to fetch template sync status');
      }

      return res.json();
    },
    staleTime: 60 * 1000, // re-check once per minute at most
  });
}
