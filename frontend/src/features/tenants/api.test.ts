import { afterEach, describe, expect, it, vi } from 'vitest';

import { applyTenantPlan, calculateTenantDiff, listBlocks } from './api';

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

  it('calculates a scoped diff and applies that exact job', async () => {
    const fetchMock = vi.fn().mockImplementation(() =>
      Promise.resolve(
        new Response('{"id":42}', {
          status: 200,
          headers: { 'Content-Type': 'application/json' },
        }),
      ),
    );
    vi.stubGlobal('fetch', fetchMock);

    await calculateTenantDiff(12, [3, 7]);
    await applyTenantPlan(12, 42);

    expect(fetchMock).toHaveBeenNthCalledWith(
      1,
      '/api/v1/tenants/12/calcdiff',
      expect.objectContaining({ body: '{"block_ids":[3,7]}', method: 'POST' }),
    );
    expect(fetchMock).toHaveBeenNthCalledWith(
      2,
      '/api/v1/tenants/12/applyplanned',
      expect.objectContaining({ body: '{"plan_job_id":42}', method: 'POST' }),
    );
  });

  it('omits the body when diffing all blocks', async () => {
    const fetchMock = vi.fn().mockResolvedValue(
      new Response('{"id":43}', {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      }),
    );
    vi.stubGlobal('fetch', fetchMock);

    await calculateTenantDiff(12);

    expect(fetchMock).toHaveBeenCalledWith(
      '/api/v1/tenants/12/calcdiff',
      expect.objectContaining({ body: undefined, method: 'POST' }),
    );
  });
});
