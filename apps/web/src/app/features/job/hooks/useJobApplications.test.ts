// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

import { createElement } from 'react';
import { renderToString } from 'react-dom/server';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { apiClient } from '@/lib/api';
import { useUpdateJobApplication } from './useJobApplications';

vi.mock('@/lib/api', () => ({
  apiClient: { PUT: vi.fn() },
}));

describe('application stage updates', () => {
  let client: QueryClient;
  const id = 'b19a7586-1544-42ab-987e-2c9e294c8ec7';
  const original = {
    id,
    job_title: 'Software Engineer',
    status: 'completed' as const,
    fetch_status: 'none' as const,
    application_stage: 'saved' as const,
    created_at: '2026-11-03T12:00:00Z',
    updated_at: '2026-11-03T12:00:00Z',
  };

  function mutation() {
    let result: ReturnType<typeof useUpdateJobApplication> | undefined;
    function Harness() {
      result = useUpdateJobApplication();
      return null;
    }
    renderToString(createElement(QueryClientProvider, { client }, createElement(Harness)));
    return result!;
  }

  beforeEach(() => {
    client = new QueryClient({ defaultOptions: { mutations: { retry: false } } });
    client.setQueryData(['job-applications', id], original);
  });

  afterEach(() => {
    client.clear();
    vi.restoreAllMocks();
    vi.clearAllMocks();
  });

  it.each(['none', 'saved', 'applied', 'interview', 'offer', 'rejected'] as const)(
    'sends and displays the saved %s stage without changing pipeline status',
    async (stage) => {
      const saved = { ...original, application_stage: stage };
      vi.mocked(apiClient.PUT).mockResolvedValue({ data: { data: saved }, response: new Response() });

      await mutation().mutateAsync({ id, application_stage: stage });

      expect(apiClient.PUT).toHaveBeenCalledWith('/api/v1/jobs/{id}', {
        params: { path: { id } },
        body: expect.objectContaining({ application_stage: stage }),
      });
      expect(client.getQueryData(['job-applications', id])).toEqual(saved);
    },
  );

  it('rejects a successful HTTP response that did not save the stage', async () => {
    vi.mocked(apiClient.PUT).mockResolvedValue({ data: { data: original }, response: new Response() });

    await expect(mutation().mutateAsync({ id, application_stage: 'offer' }))
      .rejects.toThrow('The application stage was not saved.');
    expect(client.getQueryData(['job-applications', id])).toEqual(original);
  });

  it('rejects a backend that silently omits the requested stage', async () => {
    const { application_stage: _stage, ...legacyResponse } = original;
    vi.mocked(apiClient.PUT).mockResolvedValue({ data: { data: legacyResponse }, response: new Response() });

    await expect(mutation().mutateAsync({ id, application_stage: 'applied' }))
      .rejects.toThrow('The application stage was not saved.');
  });

  it('keeps the mutation pending until the application queries have refreshed', async () => {
    const saved = { ...original, application_stage: 'offer' as const };
    vi.mocked(apiClient.PUT).mockResolvedValue({ data: { data: saved }, response: new Response() });
    let finishRefresh!: () => void;
    const refresh = new Promise<void>((resolve) => { finishRefresh = resolve; });
    const invalidate = vi.spyOn(client, 'invalidateQueries').mockReturnValue(refresh);
    const update = mutation().mutateAsync({ id, application_stage: 'offer' });

    await vi.waitFor(() => expect(invalidate).toHaveBeenCalledWith({ queryKey: ['job-applications'] }));
    expect(client.isMutating()).toBe(1);
    expect(client.getQueryData(['job-applications', id])).toEqual(saved);

    finishRefresh();
    await update;
    expect(client.isMutating()).toBe(0);
  });
});
