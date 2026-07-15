import { afterEach, describe, expect, it, vi } from 'vitest';

import {
  apiRequest,
  ApiRequestError,
  isAuthenticationError,
  postJson,
  withQuery,
} from './client';

describe('apiRequest', () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it('uses the API base path and sends credentials', async () => {
    const fetchMock = vi.fn().mockResolvedValue(
      new Response(JSON.stringify({ id: 7 }), {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      }),
    );
    vi.stubGlobal('fetch', fetchMock);

    await expect(apiRequest<{ id: number }>('/users/me')).resolves.toEqual({
      id: 7,
    });
    expect(fetchMock).toHaveBeenCalledWith(
      '/api/v1/users/me',
      expect.objectContaining({ credentials: 'include' }),
    );
  });

  it('serializes JSON posts with the expected content type', async () => {
    const fetchMock = vi
      .fn()
      .mockResolvedValue(new Response('', { status: 200 }));
    vi.stubGlobal('fetch', fetchMock);

    await postJson('/login', { username: 'alice', password: 'secret' });

    const [, request] = fetchMock.mock.calls[0] as [string, RequestInit];
    expect(request.body).toBe('{"username":"alice","password":"secret"}');
    expect(new Headers(request.headers).get('Content-Type')).toBe(
      'application/json',
    );
  });

  it('normalizes authentication responses', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(
        new Response(
          JSON.stringify({
            category: 'authentication',
            code: 401,
            detail: 'authentication required',
          }),
          {
            status: 401,
            headers: { 'Content-Type': 'application/json' },
          },
        ),
      ),
    );

    let receivedError: unknown;
    try {
      await apiRequest('/users/me');
    } catch (error) {
      receivedError = error;
    }

    expect(receivedError).toMatchObject({
      category: 'authentication',
      status: 401,
    } satisfies Partial<ApiRequestError>);
    expect(isAuthenticationError(receivedError)).toBe(true);
  });

  it('preserves abort errors so cancelled picker searches stay silent', async () => {
    const controller = new AbortController();
    const aborted = new DOMException('Aborted', 'AbortError');
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(aborted));
    controller.abort();

    await expect(
      apiRequest('/teams?page=1&size=10', { signal: controller.signal }),
    ).rejects.toBe(aborted);
  });
});

describe('withQuery', () => {
  it('encodes set values and omits empty ones', () => {
    expect(
      withQuery('/jobs', {
        page: 2,
        q: 'plan & apply',
        status: '',
        workflow: undefined,
      }),
    ).toBe('/jobs?page=2&q=plan+%26+apply');
  });

  it('preserves false boolean filters', () => {
    expect(withQuery('/users', { is_superuser: false })).toBe(
      '/users?is_superuser=false',
    );
  });
});
