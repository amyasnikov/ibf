import { afterEach, describe, expect, it, vi } from 'vitest';

import { listJobs } from './api';

describe('jobs API', () => {
  afterEach(() => vi.unstubAllGlobals());

  it('uses the backend workflow filter instead of the stale OpenAPI kind name', async () => {
    const fetchMock = vi.fn().mockResolvedValue(
      new Response('{"items":[],"total":0,"last_page":true}', {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      }),
    );
    vi.stubGlobal('fetch', fetchMock);

    await listJobs({
      page: 1,
      size: 50,
      workflow: 'calc_diff',
      status: 'running',
    });

    expect(fetchMock).toHaveBeenCalledWith(
      '/api/v1/jobs?page=1&size=50&workflow=calc_diff&status=running',
      expect.objectContaining({ credentials: 'include' }),
    );
  });
});
