import { afterEach, describe, expect, it, vi } from 'vitest';

import {
  createValidatorDataFile,
  findBlockTemplateBrief,
  listDataFiles,
  listInfras,
  updateValidatorDataFile,
} from './api';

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
      '/api/datasources/42/files?page=2&size=10&q=validator&sort=path',
      expect.objectContaining({
        credentials: 'include',
        signal: controller.signal,
      }),
    );
  });

  it('loads a block template relation label with one exact-ID brief request', async () => {
    const fetchMock = vi
      .fn()
      .mockResolvedValue(
        new Response(
          '{"items":[{"id":2,"name":"Database"}],"total":1,"last_page":true}',
          { status: 200, headers: { 'Content-Type': 'application/json' } },
        ),
      );
    vi.stubGlobal('fetch', fetchMock);
    const controller = new AbortController();

    await expect(
      findBlockTemplateBrief(4, 2, controller.signal),
    ).resolves.toEqual({ id: 2, name: 'Database' });
    expect(fetchMock).toHaveBeenCalledTimes(1);
    expect(fetchMock).toHaveBeenCalledWith(
      '/api/infras/4/blocktemplates?page=1&size=1&sort=name&id=2',
      expect.objectContaining({
        credentials: 'include',
        signal: controller.signal,
      }),
    );
  });

  it('can include all visible infras instead of only owned infras', async () => {
    const fetchMock = vi.fn().mockResolvedValue(
      new Response('{"items":[],"total":0,"last_page":true}', {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      }),
    );
    vi.stubGlobal('fetch', fetchMock);

    await listInfras({
      page: 1,
      size: 50,
      q: '',
      sort: 'name',
      mine: false,
    });

    expect(fetchMock).toHaveBeenCalledWith(
      '/api/infras?page=1&size=50&sort=name&mine=false',
      expect.objectContaining({ credentials: 'include' }),
    );
  });

  it('requests js validator validation when creating validator files', async () => {
    const fetchMock = vi.fn().mockResolvedValue(
      new Response('{"id":7,"path":"validators/check.js"}', {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      }),
    );
    vi.stubGlobal('fetch', fetchMock);

    await createValidatorDataFile(
      3,
      'validators/check.js',
      'function validate(block, context) { return null; }\n',
    );

    expect(fetchMock).toHaveBeenCalledWith(
      '/api/datasources/3/files',
      expect.objectContaining({
        method: 'POST',
        body: JSON.stringify({
          path: 'validators/check.js',
          data: 'function validate(block, context) { return null; }\n',
          validate_contents: 'js_validate',
        }),
      }),
    );
  });

  it('requests js validator validation when updating validator files', async () => {
    const fetchMock = vi
      .fn()
      .mockResolvedValue(new Response(null, { status: 204 }));
    vi.stubGlobal('fetch', fetchMock);

    await updateValidatorDataFile(
      9,
      'function validate(block, context) { return null; }\n',
    );

    expect(fetchMock).toHaveBeenCalledWith(
      '/api/files/9',
      expect.objectContaining({
        method: 'PATCH',
        body: JSON.stringify({
          data: 'function validate(block, context) { return null; }\n',
          validate_contents: 'js_validate',
        }),
      }),
    );
  });
});
