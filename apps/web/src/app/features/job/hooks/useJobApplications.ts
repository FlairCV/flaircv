// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { apiClient } from '@/lib/api';
import type { CreateJobApplicationFormData } from '../types/schemas';
import type { UpdateJobApplicationFormData } from '../types/schemas';

const JOB_APPLICATIONS_QUERY_KEY = ['job-applications'] as const;
const COVER_LETTER_QUERY_KEY = ['cover-letter'] as const;

/** Hook for fetching all job applications with optional status filter.
 *  Automatically polls every 3 s while any item has status "generating". */
export function useJobApplications(filters?: {
  status?: 'draft' | 'generating' | 'completed' | 'failed';
}) {
  return useQuery({
    queryKey: [...JOB_APPLICATIONS_QUERY_KEY, filters],
    queryFn: async () => {
      const { data, error } = await apiClient.GET('/api/v1/jobs', {
        params: {
          query: {
            status: filters?.status || undefined,
          },
        },
      });

      if (error) {
        throw new Error(error.error.message);
      }

      return data.data;
    },
    // Poll while any application is still generating so the badge updates.
    refetchInterval: (query) => {
      const items = query.state.data as { status?: string }[] | undefined;
      if (items?.some((item) => item.status === 'generating')) {
        return 3000;
      }
      return false;
    },
  });
}

/** Hook for fetching a single job application. */
export function useJobApplication(id: string) {
  return useQuery({
    queryKey: [...JOB_APPLICATIONS_QUERY_KEY, id],
    queryFn: async () => {
      const { data, error } = await apiClient.GET('/api/v1/jobs/{id}', {
        params: { path: { id } },
      });

      if (error) {
        throw new Error(error.error.message);
      }

      return data.data;
    },
    enabled: !!id,
  });
}

/** Hook for creating a new job application. */
export function useCreateJobApplication() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (params: CreateJobApplicationFormData) => {
      const { data, error } = await apiClient.POST('/api/v1/jobs', {
        body: {
          job_url: params.job_url || undefined,
          job_title: params.job_title || undefined,
          company_name: params.company_name || undefined,
          location: params.location || undefined,
          job_description: params.job_description || undefined,
        },
      });

      if (error) {
        throw new Error(error.error.message);
      }

      return data.data;
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: JOB_APPLICATIONS_QUERY_KEY });
    },
  });
}

/** Hook for updating a job application. */
export function useUpdateJobApplication() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async ({
      id,
      ...params
    }: UpdateJobApplicationFormData & { id: string }) => {
      const { data, error } = await apiClient.PUT('/api/v1/jobs/{id}', {
        params: { path: { id } },
        body: {
          job_title: params.job_title || undefined,
          company_name: params.company_name || undefined,
          location: params.location || undefined,
          job_description: params.job_description || undefined,
          application_stage: params.application_stage || undefined,
        },
      });

      if (error) {
        throw new Error(error.error.message);
      }

      if (
        params.application_stage !== undefined &&
        (data.data.application_stage ?? 'none') !== params.application_stage
      ) {
        throw new Error(
          'The application stage was not saved. Please update or restart the backend and try again.',
        );
      }

      return data.data;
    },
    onSuccess: async (job, { id }) => {
      // Update the controlled stage selector from the saved record immediately,
      // then keep the mutation pending until application queries are refreshed.
      queryClient.setQueryData([...JOB_APPLICATIONS_QUERY_KEY, id], job);
      await queryClient.invalidateQueries({ queryKey: JOB_APPLICATIONS_QUERY_KEY });
    },
  });
}

/** Hook for deleting a job application. */
export function useDeleteJobApplication() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (id: string) => {
      const { data, error } = await apiClient.DELETE('/api/v1/jobs/{id}', {
        params: { path: { id } },
      });

      if (error) {
        throw new Error(error.error.message);
      }

      return data.data;
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: JOB_APPLICATIONS_QUERY_KEY });
    },
  });
}

const GENERATED_CV_QUERY_KEY = ['generated-cv'] as const;

/** Options for per-generation overrides. */
export interface GenerateCVInput {
  jobId: string;
  maxAccomplishments?: number;
  maxExperienceDetails?: number;
}

/** Hook for triggering CV generation for a job application.
 *  The backend returns 202 Accepted immediately and runs the AI pipeline in
 *  the background. The frontend polls for status changes via useJobApplication.
 *  Accepts optional overrides for max_accomplishments and max_experience_details. */
export function useGenerateCV() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (input: GenerateCVInput) => {
      // Only include overrides that the user explicitly set — omitting them
      // lets the backend fall through to the user's saved preferences.
      const body: { max_accomplishments?: number; max_experience_details?: number } = {};
      if (input.maxAccomplishments != null) {
        body.max_accomplishments = input.maxAccomplishments;
      }
      if (input.maxExperienceDetails != null) {
        body.max_experience_details = input.maxExperienceDetails;
      }
      const hasOverrides = Object.keys(body).length > 0;

      const { error } = await apiClient.POST(
        '/api/v1/jobs/{id}/generate',
        {
          params: { path: { id: input.jobId } },
          ...(hasOverrides ? { body } : {}),
        },
      );

      if (error) {
        throw new Error(error.error.message);
      }

      // No response body needed — the frontend polls for status updates.
    },
    onSuccess: (_data, input) => {
      queryClient.invalidateQueries({ queryKey: JOB_APPLICATIONS_QUERY_KEY });
      queryClient.invalidateQueries({
        queryKey: [...GENERATED_CV_QUERY_KEY, input.jobId],
      });
      queryClient.invalidateQueries({ queryKey: ['dashboard'] });
    },
  });
}

/** Hook for fetching the generated CV for a job application. */
export function useGeneratedCV(jobId: string, enabled = true) {
  return useQuery({
    queryKey: [...GENERATED_CV_QUERY_KEY, jobId],
    queryFn: async () => {
      const { data, error } = await apiClient.GET('/api/v1/jobs/{id}/cv', {
        params: { path: { id: jobId } },
      });

      if (error) {
        // 404 means no CV generated yet — not an error.
        if ('status' in error && error.status === 404) {
          return null;
        }
        throw new Error(error.error.message);
      }

      return data.data;
    },
    enabled: !!jobId && enabled,
  });
}

/** Hook for generating a cover letter for a job application. */
export function useGenerateCoverLetter() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (jobId: string) => {
      const { data, error } = await apiClient.POST(
        '/api/v1/jobs/{id}/cover-letter',
        {
          params: { path: { id: jobId } },
        },
      );

      if (error) {
        throw new Error(error.error.message);
      }

      return data.data;
    },
    onSuccess: (_data, jobId) => {
      queryClient.invalidateQueries({ queryKey: JOB_APPLICATIONS_QUERY_KEY });
      queryClient.invalidateQueries({
        queryKey: [...COVER_LETTER_QUERY_KEY, jobId],
      });
      queryClient.invalidateQueries({ queryKey: ['dashboard'] });
    },
  });
}

/** Hook for fetching the cover letter for a job application. */
export function useCoverLetter(jobId: string, enabled = true) {
  return useQuery({
    queryKey: [...COVER_LETTER_QUERY_KEY, jobId],
    queryFn: async () => {
      const { data, error } = await apiClient.GET(
        '/api/v1/jobs/{id}/cover-letter',
        {
          params: { path: { id: jobId } },
        },
      );

      if (error) {
        // 404 means no cover letter generated yet — not an error.
        if ('status' in error && error.status === 404) {
          return null;
        }
        throw new Error(error.error.message);
      }

      return data.data;
    },
    enabled: !!jobId && enabled,
  });
}
