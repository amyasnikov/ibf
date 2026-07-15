import { afterEach, describe, expect, it, vi } from 'vitest';

import { listDataFiles } from './api';

describe('infra API', () => {
  afterEach(() => vi.unstubAllGlobals());

  it('pages and searches files within the selected data source', async () => {
    const fetchMock = vi.fn().mockResolvedValue(
      new Response('{"items":[],"total":0,"last_page":true}', {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      }),
    );
    vi.stubGlobal('fetch', fetchMock);
    const controller = new AbortController();

    await listDataFiles(
      42,
      { page: 2, size: 10, q: 'validator', sort: 'path' },
      controller.signal,
    );

    expect(fetchMock).toHaveBeenCalledWith(
      '/api/v1/datasources/42/files?page=2&size=10&q=validator&sort=path',
      expect.objectContaining({
        credentials: 'include',
        signal: controller.signal,
      }),
    );
  });
});
