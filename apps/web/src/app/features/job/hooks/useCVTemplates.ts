// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { apiClient } from '@/lib/api';

const TEMPLATES_QUERY_KEY = ['cv-templates'] as const;
const GENERATED_CV_QUERY_KEY = ['generated-cv'] as const;

/** Hook for fetching available CV templates. */
export function useCVTemplates() {
  return useQuery({
    queryKey: TEMPLATES_QUERY_KEY,
    queryFn: async () => {
      const { data, error } = await apiClient.GET('/api/v1/templates');

      if (error) {
        throw new Error(error.error.message);
      }

      return data.data;
    },
    staleTime: 5 * 60 * 1000, // Templates don't change often.
  });
}

/** Hook for rendering a CV with a specific template. */
export function useRenderCV() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async ({
      jobId,
      templateId,
    }: {
      jobId: string;
      templateId: string;
    }) => {
      const { data, error } = await apiClient.POST(
        '/api/v1/jobs/{id}/cv/render',
        {
          params: { path: { id: jobId } },
          body: { template_id: templateId },
        },
      );

      if (error) {
        throw new Error(error.error.message);
      }

      return data.data;
    },
    onSuccess: (_data, { jobId }) => {
      // Invalidate the generated CV query to refresh the rendered HTML.
      queryClient.invalidateQueries({
        queryKey: [...GENERATED_CV_QUERY_KEY, jobId],
      });
    },
  });
}

/** Hook for downloading a CV. Returns a blob URL. */
export function useDownloadCV() {
  return useMutation({
    mutationFn: async ({
      jobId,
    }: {
      jobId: string;
    }) => {
      const params = new URLSearchParams({ format: 'pdf' });
      const response = await fetch(
        `/api/v1/jobs/${jobId}/cv/download?${params}`,
        {
          headers: {
            Authorization: `Bearer ${getAccessToken()}`,
          },
        },
      );

      if (!response.ok) {
        const errorData = await response.json().catch(() => null);
        throw new Error(
          errorData?.error?.message ??
            `Download failed with status ${response.status}`,
        );
      }

      const blob = await response.blob();
      return URL.createObjectURL(blob);
    },
  });
}

/** Hook for fetching a rendered template preview with sample data. */
export function useTemplatePreview(templateId: string | null) {
  return useQuery({
    queryKey: ['cv-template-preview', templateId] as const,
    queryFn: async () => {
      const { data, error } = await apiClient.GET(
        '/api/v1/templates/{id}/preview',
        {
          params: { path: { id: templateId! } },
        },
      );

      if (error) {
        throw new Error(error.error.message);
      }

      return data.data;
    },
    enabled: !!templateId,
    staleTime: 10 * 60 * 1000, // Preview doesn't change often.
  });
}

/** Hook for fetching a template thumbnail as an auth'd blob URL. */
export function useThumbnailUrl(templateId: string) {
  return useQuery({
    queryKey: ['cv-template-thumbnail', templateId] as const,
    queryFn: async () => {
      const response = await fetch(`/api/v1/templates/${templateId}/thumbnail`, {
        headers: { Authorization: `Bearer ${getAccessToken()}` },
      });

      if (!response.ok) {
        throw new Error(`Thumbnail fetch failed (${response.status})`);
      }

      const blob = await response.blob();
      return URL.createObjectURL(blob);
    },
    staleTime: 30 * 60 * 1000, // Thumbnails are very stable.
    gcTime: 60 * 60 * 1000, // Keep blob URLs alive for 1 hour.
  });
}

/** Hook for importing a user CV template from JSON. */
export function useImportCVTemplate() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (input: {
      name: string;
      description?: string;
      html_template: string;
    }) => {
      const { data, error } = await apiClient.POST(
        '/api/v1/templates/import',
        {
          body: input,
        },
      );

      if (error) {
        throw new Error(error.error.message);
      }

      return data.data;
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: TEMPLATES_QUERY_KEY });
    },
  });
}

/** Hook for exporting a user CV template as JSON. */
export function useExportCVTemplate() {
  return useMutation({
    mutationFn: async (templateId: string) => {
      const { data, error } = await apiClient.GET(
        '/api/v1/templates/{id}/export',
        {
          params: { path: { id: templateId } },
        },
      );

      if (error) {
        throw new Error(error.error.message);
      }

      return data.data;
    },
  });
}

/** Hook for deleting a user CV template. */
export function useDeleteCVTemplate() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (templateId: string) => {
      const { error } = await apiClient.DELETE('/api/v1/templates/{id}', {
        params: { path: { id: templateId } },
      });

      if (error) {
        throw new Error(error.error.message);
      }
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: TEMPLATES_QUERY_KEY });
    },
  });
}

/** Get the current access token from auth store. */
function getAccessToken(): string {
  try {
    const stored = localStorage.getItem('flaircv-auth');
    if (stored) {
      const parsed = JSON.parse(stored);
      return parsed?.state?.accessToken ?? '';
    }
  } catch {
    // Ignore parse errors.
  }
  return '';
}
