// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

import { useEffect } from 'react';
import {
  keepPreviousData,
  useQuery,
  useQueryClient,
} from '@tanstack/react-query';
import { apiClient } from '@/lib/api';

const PROFILE_CV_PREVIEW_QUERY_KEY = ['profile-cv-preview'] as const;

/**
 * Fetches the user's full CV rendered with the given template.
 *
 * The preview is built on demand from profile data — it does not depend on
 * any job application and costs no credits. `templateId` null lets the server
 * pick the default template. The previous render stays on screen while a new
 * one loads, so switching themes or editing data never blanks the preview.
 */
export function useProfileCVPreview(
  templateId: string | null,
  enabled: boolean,
) {
  return useQuery({
    queryKey: [...PROFILE_CV_PREVIEW_QUERY_KEY, templateId] as const,
    queryFn: async () => {
      const { data, error } = await apiClient.GET(
        '/api/v1/profile/cv/preview',
        {
          params: {
            query: templateId ? { template_id: templateId } : {},
          },
        },
      );

      if (error) {
        throw new Error(error.error.message);
      }

      return data.data;
    },
    enabled,
    placeholderData: keepPreviousData,
    staleTime: 60 * 1000,
  });
}

/**
 * Marks the preview stale whenever any mutation succeeds.
 *
 * The preview draws on every CV-data resource (profile, experience, role
 * highlights, accomplishments, education, skills, custom sections, imports),
 * so rather than wiring an invalidation into each of their mutation hooks —
 * and silently missing the next one added — it listens to the mutation cache.
 * The render is cheap and only refetches while the preview is on screen.
 */
export function useInvalidatePreviewOnMutations() {
  const queryClient = useQueryClient();

  useEffect(() => {
    return queryClient.getMutationCache().subscribe((event) => {
      if (
        event.type === 'updated' &&
        event.action.type === 'success'
      ) {
        queryClient.invalidateQueries({
          queryKey: PROFILE_CV_PREVIEW_QUERY_KEY,
        });
      }
    });
  }, [queryClient]);
}
