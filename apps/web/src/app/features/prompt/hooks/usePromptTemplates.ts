// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { apiClient } from '@/lib/api';

const PROMPTS_QUERY_KEY = ['prompt-templates'] as const;
const CUSTOM_TEMPLATES_QUERY_KEY = ['custom-templates'] as const;
const ACTIVE_TEMPLATES_QUERY_KEY = ['active-templates'] as const;

/** Fetches both platform and custom templates. */
export function usePromptTemplates() {
  return useQuery({
    queryKey: PROMPTS_QUERY_KEY,
    queryFn: async () => {
      const { data, error } = await apiClient.GET('/api/v1/prompts');

      if (error) {
        throw new Error(error.error.message);
      }

      return data.data;
    },
  });
}

/** Fetches only the user's custom templates. */
export function useCustomTemplates() {
  return useQuery({
    queryKey: CUSTOM_TEMPLATES_QUERY_KEY,
    queryFn: async () => {
      const { data, error } = await apiClient.GET('/api/v1/prompts/custom');

      if (error) {
        throw new Error(error.error.message);
      }

      return data.data;
    },
  });
}

/** Fetches which template is active per pipeline step. */
export function useActiveTemplates() {
  return useQuery({
    queryKey: ACTIVE_TEMPLATES_QUERY_KEY,
    queryFn: async () => {
      const { data, error } = await apiClient.GET('/api/v1/prompts/active');

      if (error) {
        throw new Error(error.error.message);
      }

      return data.data;
    },
  });
}

/**
 * Fetches the full active template for a specific pipeline step,
 * including prompt_body and required_placeholders.
 * Returns null while loading or if no step is provided.
 */
export function useActiveTemplateDetail(step: string | null) {
  return useQuery({
    queryKey: ['active-template-detail', step] as const,
    queryFn: async () => {
      if (!step) return null;

      const { data, error } = await apiClient.GET(
        '/api/v1/prompts/active/{step}',
        {
          params: { path: { step: step as never } },
        },
      );

      if (error) {
        throw new Error(error.error.message);
      }

      return data.data;
    },
    enabled: !!step,
  });
}

/** Creates a new custom template. */
export function useCreateCustomTemplate() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (params: {
      pipeline_step:
        | 'parse_job'
        | 'research_company'
        | 'select_accomplishments'
        | 'select_experience_details'
        | 'cover_letter'
        | 'suggest_accomplishments'
        | 'suggest_experience_details'
        | 'polish_experience_detail'
        | 'suggest_accomplishment_tags'
        | 'parse_cv_upload'
        | 'polish_accomplishment'
        | 'polish_experience'
        | 'polish_profile_summary'
        | 'suggest_skills'
        | 'grammar_check_custom_section'
        | 'recover_accomplishments'
        | 'polish_custom_section_entry'
        | 'polish_education';
      name: string;
      prompt_body: string;
      description?: string;
      model_hint?: string;
    }) => {
      const { data, error } = await apiClient.POST('/api/v1/prompts/custom', {
        body: params,
      });

      if (error) {
        throw new Error(error.error.message);
      }

      return data.data;
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: PROMPTS_QUERY_KEY });
      queryClient.invalidateQueries({ queryKey: CUSTOM_TEMPLATES_QUERY_KEY });
    },
  });
}

/** Updates an existing custom template. */
export function useUpdateCustomTemplate() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (params: {
      id: string;
      name: string;
      prompt_body: string;
      description?: string;
      model_hint?: string;
    }) => {
      const { id, ...body } = params;
      const { data, error } = await apiClient.PUT(
        '/api/v1/prompts/custom/{id}',
        {
          params: { path: { id } },
          body,
        },
      );

      if (error) {
        throw new Error(error.error.message);
      }

      return data.data;
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: PROMPTS_QUERY_KEY });
      queryClient.invalidateQueries({ queryKey: CUSTOM_TEMPLATES_QUERY_KEY });
      queryClient.invalidateQueries({ queryKey: ACTIVE_TEMPLATES_QUERY_KEY });
    },
  });
}

/** Deletes a custom template. */
export function useDeleteCustomTemplate() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (id: string) => {
      const { data, error } = await apiClient.DELETE(
        '/api/v1/prompts/custom/{id}',
        {
          params: { path: { id } },
        },
      );

      if (error) {
        throw new Error(error.error.message);
      }

      return data.data;
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: PROMPTS_QUERY_KEY });
      queryClient.invalidateQueries({ queryKey: CUSTOM_TEMPLATES_QUERY_KEY });
      queryClient.invalidateQueries({ queryKey: ACTIVE_TEMPLATES_QUERY_KEY });
    },
  });
}

/** Switches the active template for a pipeline step. */
export function useSetActiveTemplate() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (params: {
      pipeline_step:
        | 'parse_job'
        | 'research_company'
        | 'select_accomplishments'
        | 'select_experience_details'
        | 'cover_letter'
        | 'suggest_accomplishments'
        | 'suggest_experience_details'
        | 'polish_experience_detail'
        | 'suggest_accomplishment_tags'
        | 'parse_cv_upload'
        | 'polish_accomplishment'
        | 'polish_experience'
        | 'polish_profile_summary'
        | 'suggest_skills'
        | 'grammar_check_custom_section'
        | 'recover_accomplishments'
        | 'polish_custom_section_entry'
        | 'polish_education';
      template_id?: string | null;
    }) => {
      const { data, error } = await apiClient.PUT('/api/v1/prompts/active', {
        body: params,
      });

      if (error) {
        throw new Error(error.error.message);
      }

      return data.data;
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ACTIVE_TEMPLATES_QUERY_KEY });
      queryClient.invalidateQueries({ queryKey: PROMPTS_QUERY_KEY });
      queryClient.invalidateQueries({ queryKey: CUSTOM_TEMPLATES_QUERY_KEY });
    },
  });
}
