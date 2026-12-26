// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import type { components } from '@flaircv/api-client';
import { apiClient } from '@/lib/api';

export type SkillGroupName = components['schemas']['SkillGroupName'];
export type SkillGroupNames = components['schemas']['SkillGroupNames'];

export const SKILL_GROUP_NAMES_QUERY_KEY = ['skill-group-names'] as const;
// Mirrors PROFILE_CV_PREVIEW_QUERY_KEY in features/cv-preview: the live CV
// preview shows the group names, so it refreshes when they change.
const PROFILE_CV_PREVIEW_QUERY_KEY = ['profile-cv-preview'] as const;

/** The user's skill groups and their names on CVs in the CV language. */
export function useSkillGroupNames() {
  return useQuery({
    queryKey: SKILL_GROUP_NAMES_QUERY_KEY,
    queryFn: async () => {
      const { data, error } = await apiClient.GET('/api/v1/settings/skill-group-names');
      if (error) throw new Error(error.error.message);
      return data.data;
    },
  });
}

/** Replaces the user's own names for the CV language. */
export function useUpdateSkillGroupNames() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (names: Record<string, string>) => {
      const { data, error } = await apiClient.PUT('/api/v1/settings/skill-group-names', {
        body: { names },
      });
      if (error) throw new Error(error.error.message);
      return data.data;
    },
    onSuccess: (data) => {
      queryClient.setQueryData(SKILL_GROUP_NAMES_QUERY_KEY, data);
      queryClient.invalidateQueries({ queryKey: PROFILE_CV_PREVIEW_QUERY_KEY });
    },
  });
}
