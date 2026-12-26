// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { apiClient } from '@/lib/api';
import { useAuthStore } from '@/app/stores/auth-store';

const STORAGE_STATUS_QUERY_KEY = ['storage-status'] as const;

/** Hook for fetching storage provider status. */
export function useStorageStatus() {
  return useQuery({
    queryKey: STORAGE_STATUS_QUERY_KEY,
    queryFn: async () => {
      const { data, error } = await apiClient.GET('/api/v1/storage/status');

      if (error) {
        throw new Error(error.error.message);
      }

      return data.data;
    },
    staleTime: 30 * 1000, // Cache for 30 seconds.
  });
}

/** Hook for connecting a cloud storage provider. Returns an OAuth URL. */
export function useConnectStorage() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async ({
      provider,
      folder_name,
    }: {
      provider: 'gdrive' | 'dropbox';
      folder_name: string;
    }) => {
      const { data, error } = await apiClient.POST(
        '/api/v1/storage/connect',
        {
          body: { provider, folder_name },
        },
      );

      if (error) {
        throw new Error(error.error.message);
      }

      return data.data;
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: STORAGE_STATUS_QUERY_KEY });
    },
  });
}

/** Hook for disconnecting cloud storage provider. */
export function useDisconnectStorage() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async () => {
      const { data, error } = await apiClient.POST(
        '/api/v1/storage/disconnect',
      );

      if (error) {
        throw new Error(error.error.message);
      }

      return data.data;
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: STORAGE_STATUS_QUERY_KEY });
    },
  });
}

/** Hook for exporting all user data as a ZIP. Downloads the file directly. */
export function useExportData() {
  return useMutation({
    mutationFn: async () => {
      const { accessToken } = useAuthStore.getState();

      const response = await fetch('/api/v1/storage/export', {
        method: 'POST',
        headers: {
          ...(accessToken ? { Authorization: `Bearer ${accessToken}` } : {}),
        },
      });

      if (!response.ok) {
        const body = await response.json().catch(() => null);
        throw new Error(
          body?.error?.message ?? `Export failed (${response.status})`,
        );
      }

      // Trigger browser download from the response blob.
      const blob = await response.blob();
      const url = URL.createObjectURL(blob);
      const link = document.createElement('a');
      link.href = url;
      link.download = 'flaircv-export.zip';
      document.body.appendChild(link);
      link.click();
      document.body.removeChild(link);
      URL.revokeObjectURL(url);
    },
  });
}

/** Result returned by the import endpoint. */
export interface ImportResult {
  message: string;
  counts: {
    profile_updated?: boolean;
    experiences: number;
    accomplishments: number;
    skills: number;
    experience_details?: number;
    education: number;
    applications: number;
    generated_cvs?: number;
    custom_sections?: number;
    custom_section_entries?: number;
    /** Records that failed to import; the first few are named in skipped_items. */
    skipped?: number;
    skipped_items?: string[];
  };
}

/** Hook for importing user data from a previously exported ZIP archive. */
export function useImportData() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (file: File): Promise<ImportResult> => {
      const { accessToken } = useAuthStore.getState();

      const formData = new FormData();
      formData.append('file', file);

      const response = await fetch('/api/v1/storage/import', {
        method: 'POST',
        headers: {
          ...(accessToken ? { Authorization: `Bearer ${accessToken}` } : {}),
        },
        body: formData,
      });

      if (!response.ok) {
        const body = await response.json().catch(() => null);
        throw new Error(
          body?.error?.message ?? `Import failed (${response.status})`,
        );
      }

      const json = await response.json();
      return json.data as ImportResult;
    },
    onSuccess: () => {
      // Invalidate all relevant queries so the UI refreshes with imported data.
      queryClient.invalidateQueries({ queryKey: STORAGE_STATUS_QUERY_KEY });
      queryClient.invalidateQueries();
    },
  });
}
