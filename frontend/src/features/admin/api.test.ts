import { afterEach, describe, expect, it, vi } from 'vitest';

import { removeTeamMembers } from './api';

describe('admin API', () => {
  afterEach(() => vi.unstubAllGlobals());

  it('sends the required users payload with membership DELETE requests', async () => {
    const fetchMock = vi
      .fn()
      .mockResolvedValue(new Response(null, { status: 204 }));
    vi.stubGlobal('fetch', fetchMock);

    await removeTeamMembers(8, [3, 5]);

    const [url, request] = fetchMock.mock.calls[0] as [string, RequestInit];
    expect(url).toBe('/api/v1/teams/8/members');
    expect(request.method).toBe('DELETE');
    expect(request.body).toBe('{"users":[3,5]}');
  });
});
