// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { apiClient } from '@/lib/api';

const AI_PROVIDER_QUERY_KEY = ['ai-provider'] as const;

/** Hook for fetching AI provider settings. */
export function useAIProvider() {
  return useQuery({
    queryKey: AI_PROVIDER_QUERY_KEY,
    queryFn: async () => {
      const { data, error } = await apiClient.GET('/api/v1/ai-provider');

      if (error) {
        throw new Error(error.error.message);
      }

      return data.data;
    },
  });
}

/** Hook for updating AI provider settings. */
export function useUpdateAIProvider() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (params: {
      provider: 'platform' | 'anthropic' | 'openai' | 'openai_compatible';
      api_key?: string;
      endpoint_url?: string;
      model?: string;
      max_tokens?: number;
    }) => {
      const { data, error } = await apiClient.PUT('/api/v1/ai-provider', {
        body: {
          provider: params.provider,
          api_key: params.api_key,
          endpoint_url: params.endpoint_url,
          model: params.model,
          max_tokens: params.max_tokens,
        },
      });

      if (error) {
        throw new Error(error.error.message);
      }

      return data.data;
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: AI_PROVIDER_QUERY_KEY });
    },
  });
}

/** Hook for removing the stored API key and returning to the platform provider. */
export function useRemoveAIProviderKey() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async () => {
      const { data, error } = await apiClient.DELETE('/api/v1/ai-provider/key');

      if (error) {
        throw new Error(error.error.message);
      }

      return data.data;
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: AI_PROVIDER_QUERY_KEY });
    },
  });
}

/** Hook for validating the configured AI provider API key. */
export function useValidateAIProvider() {
  return useMutation({
    mutationFn: async () => {
      const { data, error } = await apiClient.POST(
        '/api/v1/ai-provider/validate',
      );

      if (error) {
        throw new Error(error.error.message);
      }

      return data.data;
    },
  });
}

/** Hook for fetching available models from a provider. */
export function useFetchAIModels() {
  return useMutation({
    mutationFn: async (params: {
      provider: 'anthropic' | 'openai' | 'openai_compatible';
      api_key: string;
      endpoint_url?: string;
    }) => {
      const { data, error } = await apiClient.POST(
        '/api/v1/ai-provider/models',
        {
          body: {
            provider: params.provider,
            api_key: params.api_key,
            endpoint_url: params.endpoint_url,
          },
        },
      );

      if (error) {
        throw new Error(error.error.message);
      }

      return data.data;
    },
  });
}

/** Hook for testing an OpenAI-compatible endpoint before saving. */
export function useTestAIEndpoint() {
  return useMutation({
    mutationFn: async (params: { api_key: string; endpoint_url: string }) => {
      const { data, error } = await apiClient.POST(
        '/api/v1/ai-provider/test-endpoint',
        {
          body: {
            api_key: params.api_key,
            endpoint_url: params.endpoint_url,
          },
        },
      );

      if (error) {
        throw new Error(error.error.message);
      }

      return data.data;
    },
  });
}
