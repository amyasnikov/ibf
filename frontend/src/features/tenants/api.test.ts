import { afterEach, describe, expect, it, vi } from 'vitest';

import { listBlocks } from './api';

describe('tenant API', () => {
  afterEach(() => vi.unstubAllGlobals());

  it('combines tenant, template, search, and ten-item pagination for block pickers', async () => {
    const fetchMock = vi.fn().mockResolvedValue(
      new Response('{"items":[],"total":0,"last_page":true}', {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      }),
    );
    vi.stubGlobal('fetch', fetchMock);
    const controller = new AbortController();

    await listBlocks(
      12,
      {
        blockTemplate: 34,
        page: 2,
        q: 'network',
        size: 10,
        sort: 'name',
      },
      controller.signal,
    );

    expect(fetchMock).toHaveBeenCalledWith(
      '/api/v1/tenants/12/blocks?page=2&size=10&q=network&sort=name&block_template=34',
      expect.objectContaining({
        credentials: 'include',
        signal: controller.signal,
      }),
    );
  });
});
