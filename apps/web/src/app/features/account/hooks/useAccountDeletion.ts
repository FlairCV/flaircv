// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { apiClient } from '@/lib/api';

const DELETION_STATUS_QUERY_KEY = ['account-deletion-status'] as const;

/** Hook for fetching the current account deletion status. */
export function useAccountDeletionStatus(enabled = true) {
  return useQuery({
    queryKey: DELETION_STATUS_QUERY_KEY,
    enabled,
    queryFn: async () => {
      const { data, error } = await apiClient.GET(
        '/api/v1/account/deletion',
      );

      if (error) {
        throw new Error(error.error.message);
      }

      return data.data;
    },
  });
}

/** Hook for requesting account deletion. */
export function useRequestAccountDeletion() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async () => {
      const { data, error } = await apiClient.DELETE(
        '/api/v1/account/deletion',
      );

      if (error) {
        throw new Error(error.error.message);
      }

      return data.data;
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: DELETION_STATUS_QUERY_KEY });
    },
  });
}

/** Hook for cancelling a pending account deletion. */
export function useCancelAccountDeletion() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async () => {
      const { data, error } = await apiClient.POST(
        '/api/v1/account/cancel-deletion',
      );

      if (error) {
        throw new Error(error.error.message);
      }

      return data.data;
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: DELETION_STATUS_QUERY_KEY });
    },
  });
}
