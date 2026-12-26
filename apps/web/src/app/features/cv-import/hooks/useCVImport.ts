// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { apiClient } from '@/lib/api';

const CV_IMPORT_QUERY_KEY = ['cv-import'] as const;
const CREDITS_QUERY_KEY = ['credits'] as const;

/** Hook for uploading a CV file for AI parsing. */
export function useUploadCV() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (file: File) => {
      const { data, error } = await apiClient.POST(
        '/api/v1/profile/import-cv',
        {
          // openapi-typescript emits `format: binary` as `string`, so the
          // generated request type disagrees with what multipart actually
          // carries. Send the real File and unwrap it in the serializer — the
          // casts are confined to this one boundary.
          body: { file: file as unknown as string },
          bodySerializer: (body) => {
            const formData = new FormData();
            formData.append('file', body.file as unknown as File);
            return formData;
          },
        },
      );

      if (error) {
        throw new Error(error.error.message);
      }

      return data.data;
    },
    onSuccess: (data) => {
      queryClient.setQueryData([...CV_IMPORT_QUERY_KEY, data.id], data);
      queryClient.invalidateQueries({ queryKey: CREDITS_QUERY_KEY });
    },
  });
}

/** Hook for fetching a CV import by ID.
 *  Automatically polls every 2s while status is "parsing". */
export function useCVImport(id: string | null, enabled = true) {
  return useQuery({
    queryKey: [...CV_IMPORT_QUERY_KEY, id],
    queryFn: async () => {
      const { data, error } = await apiClient.GET(
        '/api/v1/profile/import-cv/{id}',
        {
          params: { path: { id: id! } },
        },
      );

      if (error) {
        throw new Error(error.error.message);
      }

      return data.data;
    },
    enabled: !!id && enabled,
    refetchInterval: (query) => {
      const status = query.state.data?.status;
      // Poll every 2s while the backend is still parsing.
      return status === 'parsing' ? 2000 : false;
    },
  });
}

/** Hook for cancelling/deleting a CV import. */
export function useCancelCVImport() {
  return useMutation({
    mutationFn: async (id: string) => {
      const { error } = await apiClient.DELETE(
        '/api/v1/profile/import-cv/{id}',
        {
          params: { path: { id } },
        },
      );

      if (error) {
        throw new Error(error.error.message);
      }
    },
  });
}

/** Hook for confirming a CV import (creates records). */
export function useConfirmCVImport() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async ({
      id,
      parsedData,
    }: {
      id: string;
      parsedData?: Record<string, unknown>;
    }) => {
      const { data, error } = await apiClient.POST(
        '/api/v1/profile/import-cv/{id}/confirm',
        {
          params: { path: { id } },
          body: parsedData ? { parsed_data: parsedData as never } : {},
        },
      );

      if (error) {
        throw new Error(error.error.message);
      }

      return data.data;
    },
    onSuccess: () => {
      // Invalidate all profile-related queries since new records were created.
      // Note: experience details use ['experiences', id, 'details'] so invalidating
      // ['experiences'] covers them too via prefix matching.
      queryClient.invalidateQueries({ queryKey: ['experiences'] });
      queryClient.invalidateQueries({ queryKey: ['skills'] });
      queryClient.invalidateQueries({ queryKey: ['education'] });
      queryClient.invalidateQueries({ queryKey: ['accomplishments'] });
      queryClient.invalidateQueries({ queryKey: ['custom-sections'] });
      queryClient.invalidateQueries({ queryKey: ['dashboard'] });
    },
  });
}
