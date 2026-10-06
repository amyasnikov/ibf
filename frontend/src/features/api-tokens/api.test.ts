import { afterEach, expect, it, vi } from 'vitest';
import { createToken, decodeTokens, getToken, listTokens } from './api';
import { deleteJson } from '../../api/client';

afterEach(() => vi.unstubAllGlobals());

it('preserves 64-bit IDs and leaves strings and other numeric values intact', () => {
  const name = '9223372036854775807 "quoted" \\ escaped';
  const token = decodeTokens(
    `{"id":9223372036854775807,"name":${JSON.stringify(name)},"expires_at":null,"user":{"id":4},"decimal":1.5,"exponent":1e3}`,
  );
  expect(token).toEqual({
    id: '9223372036854775807',
    name,
    expires_at: null,
    user: { id: 4 },
    decimal: 1.5,
    exponent: 1000,
  });
  expect(
    decodeTokens('{"items":[{"id":9007199254740993},{"id":42}],"total":2}'),
  ).toEqual({ items: [{ id: '9007199254740993' }, { id: '42' }], total: 2 });
});

it('uses sessions, filters personal lists, and keeps exact IDs in read/delete paths', async () => {
  const fetchMock = vi.fn((path: string, init?: RequestInit) =>
    Promise.resolve(
      init?.method === 'DELETE'
        ? new Response(null, { status: 204 })
        : new Response(
            path.includes('?')
              ? '{"items":[{"id":9223372036854775807}]}'
              : '{"id":9223372036854775807,"token":"credential"}',
          ),
    ),
  );
  vi.stubGlobal('fetch', fetchMock);
  const params = {
    page: 1,
    size: 50,
    sort: '-created_at',
    q: 'prod',
    name: 'exact',
    user: 3,
  };
  const own = await listTokens(params, false);
  await listTokens(params, true);
  await getToken(own.items![0].id);
  await deleteJson(`/apitokens/${own.items![0].id}`);
  await createToken({ name: 'own', expires_at: null });
  await createToken({ name: 'other', user_id: 3 });
  expect(fetchMock.mock.calls[0][0]).toContain('mine=true');
  expect(fetchMock.mock.calls[1][0]).not.toContain('mine=');
  expect(fetchMock.mock.calls[2][0]).toBe(
    '/api/v1/apitokens/9223372036854775807',
  );
  expect(fetchMock.mock.calls[3][0]).toBe(
    '/api/v1/apitokens/9223372036854775807',
  );
  expect(
    JSON.parse(String(fetchMock.mock.calls[4][1]?.body)),
  ).not.toHaveProperty('user_id');
  expect(JSON.parse(String(fetchMock.mock.calls[5][1]?.body))).toHaveProperty(
    'user_id',
    3,
  );
  for (const [, request] of fetchMock.mock.calls) {
    expect(request?.credentials).toBe('include');
    expect(new Headers(request?.headers).has('Authorization')).toBe(false);
  }
});
