// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { apiClient } from '@/lib/api';

const CV_PREFERENCES_QUERY_KEY = ['cv-preferences'] as const;

/** Hook for fetching the user's CV generation preferences. */
export function useCVPreferences() {
  return useQuery({
    queryKey: CV_PREFERENCES_QUERY_KEY,
    queryFn: async () => {
      const { data, error } = await apiClient.GET(
        '/api/v1/settings/cv-preferences',
      );

      if (error) {
        throw new Error(error.error.message);
      }

      return data.data;
    },
  });
}

/** Hook for updating the user's CV generation preferences. */
export function useUpdateCVPreferences() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (params: {
      max_accomplishments?: number;
      max_experience_details?: number;
    }) => {
      const { data, error } = await apiClient.PUT(
        '/api/v1/settings/cv-preferences',
        {
          body: params,
        },
      );

      if (error) {
        throw new Error(error.error.message);
      }

      return data.data;
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: CV_PREFERENCES_QUERY_KEY });
    },
  });
}
