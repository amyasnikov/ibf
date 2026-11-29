import { afterEach, describe, expect, it, vi } from 'vitest';

import {
  applyScopePlan,
  calculateScopeDiff,
  calculateScopeImport,
  findBlockOption,
  findProviderOption,
  importScopeResources,
  listBlocks,
  listScopes,
} from './api';

describe('scope API', () => {
  afterEach(() => vi.unstubAllGlobals());

  it('combines scope, template, search, and ten-item pagination for block pickers', async () => {
    const fetchMock = vi.fn().mockResolvedValue(
      new Response('{"items":[],"total":0,"last_page":true}', {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      }),
    );
    vi.stubGlobal('fetch', fetchMock);
    const controller = new AbortController();

    await listBlocks(
      4,
      {
        scope: 12,
        blockTemplate: 34,
        page: 2,
        q: 'network',
        size: 10,
        sort: 'name',
      },
      controller.signal,
    );

    expect(fetchMock).toHaveBeenCalledWith(
      '/api/infras/4/blocks?page=2&size=10&q=network&sort=name&scope=12&block_template=34',
      expect.objectContaining({
        credentials: 'include',
        signal: controller.signal,
      }),
    );
  });

  it('loads a selected block name with one filtered exact-ID brief request', async () => {
    const fetchMock = vi
      .fn()
      .mockResolvedValue(
        new Response(
          '{"items":[{"id":56,"name":"network"}],"total":1,"last_page":true}',
          { status: 200, headers: { 'Content-Type': 'application/json' } },
        ),
      );
    vi.stubGlobal('fetch', fetchMock);
    const controller = new AbortController();

    await expect(
      findBlockOption(
        4,
        56,
        { scope: 12, blockTemplate: 34, ownerManaged: true },
        controller.signal,
      ),
    ).resolves.toEqual({ id: 56, name: 'network' });
    expect(fetchMock).toHaveBeenCalledTimes(1);
    expect(fetchMock).toHaveBeenCalledWith(
      '/api/infras/4/blocks?page=1&size=1&sort=name&id=56&scope=12&block_template=34&owner_managed=true',
      expect.objectContaining({
        credentials: 'include',
        signal: controller.signal,
      }),
    );
  });

  it('loads a selected provider name with one filtered exact-ID brief request', async () => {
    const fetchMock = vi
      .fn()
      .mockResolvedValue(
        new Response(
          '{"items":[{"id":8,"name":"AWS production"}],"total":1,"last_page":true}',
          { status: 200, headers: { 'Content-Type': 'application/json' } },
        ),
      );
    vi.stubGlobal('fetch', fetchMock);
    const controller = new AbortController();

    await expect(
      findProviderOption(4, 8, 5, controller.signal),
    ).resolves.toEqual({ id: 8, name: 'AWS production' });
    expect(fetchMock).toHaveBeenCalledTimes(1);
    expect(fetchMock).toHaveBeenCalledWith(
      '/api/infras/4/providers?page=1&size=1&sort=name&id=8&provider_type=5',
      expect.objectContaining({
        credentials: 'include',
        signal: controller.signal,
      }),
    );
  });

  it('passes the selected saved filter to the blocks API', async () => {
    const fetchMock = vi.fn().mockResolvedValue(
      new Response('{"items":[],"total":0,"last_page":true}', {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      }),
    );
    vi.stubGlobal('fetch', fetchMock);

    await listBlocks(4, {
      page: 1,
      size: 50,
      sort: 'name',
      scope: 12,
      savedFilter: 7,
    });

    expect(fetchMock).toHaveBeenCalledWith(
      '/api/infras/4/blocks?page=1&size=50&sort=name&scope=12&saved_filter=7',
      expect.objectContaining({ credentials: 'include' }),
    );
  });

  it('lists only the current teams scopes when requested', async () => {
    const fetchMock = vi.fn().mockResolvedValue(
      new Response('{"items":[],"total":0,"last_page":true}', {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      }),
    );
    vi.stubGlobal('fetch', fetchMock);

    await listScopes({
      page: 2,
      size: 20,
      q: 'network',
      sort: 'name',
      mine: true,
    });

    expect(fetchMock).toHaveBeenCalledWith(
      '/api/scopes?page=2&size=20&q=network&sort=name&mine=true',
      expect.objectContaining({ credentials: 'include' }),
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

    await calculateScopeDiff(12, [3, 7]);
    await applyScopePlan(12, 42);

    expect(fetchMock).toHaveBeenNthCalledWith(
      1,
      '/api/scopes/12/calcdiff',
      expect.objectContaining({ body: '{"block_ids":[3,7]}', method: 'POST' }),
    );
    expect(fetchMock).toHaveBeenNthCalledWith(
      2,
      '/api/scopes/12/applyplanned',
      expect.objectContaining({ body: '{"plan_job_id":42}', method: 'POST' }),
    );
  });

  it('discovers and imports selected Block resources', async () => {
    const fetchMock = vi.fn().mockImplementation(() =>
      Promise.resolve(
        new Response('{"id":44}', {
          status: 200,
          headers: { 'Content-Type': 'application/json' },
        }),
      ),
    );
    vi.stubGlobal('fetch', fetchMock);

    await calculateScopeImport(12, [3, 7]);
    await importScopeResources(12, [
      { name: 'module.app.aws_vpc.main', id: 'vpc-123' },
      { name: 'module.db.aws_db_instance.main', id: 'db-456' },
    ]);

    expect(fetchMock).toHaveBeenNthCalledWith(
      1,
      '/api/scopes/12/calcimport',
      expect.objectContaining({ body: '{"block_ids":[3,7]}', method: 'POST' }),
    );
    expect(fetchMock).toHaveBeenNthCalledWith(
      2,
      '/api/scopes/12/doimport',
      expect.objectContaining({
        body: '{"import_resources":[{"name":"module.app.aws_vpc.main","id":"vpc-123"},{"name":"module.db.aws_db_instance.main","id":"db-456"}]}',
        method: 'POST',
      }),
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

    await calculateScopeDiff(12);

    expect(fetchMock).toHaveBeenCalledWith(
      '/api/scopes/12/calcdiff',
      expect.objectContaining({ body: undefined, method: 'POST' }),
    );
  });
});
