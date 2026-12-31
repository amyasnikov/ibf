import { describe, expect, it } from 'vitest';

import { restDataSourceDraft, restDataSourceTypeValues } from './rest';

describe('REST data source drafts', () => {
  it('provides create defaults and empty lists', () => {
    const draft = restDataSourceDraft();

    expect(draft).toMatchObject({
      baseUrl: '',
      maxParallel: '5',
      headers: [],
      endpoints: [],
    });
    expect(restDataSourceTypeValues(draft, false)).toEqual({
      base_url: '',
      max_parallel: 5,
      headers: [],
      endpoints: [],
    });
  });

  it('hydrates redacted secrets and numeric pagination settings', () => {
    const draft = restDataSourceDraft({
      base_url: 'https://api.example.com',
      max_parallel: 3,
      headers: [
        { name: 'Authorization', secret: true },
        { name: 'Accept', value: 'application/json', secret: false },
      ],
      endpoints: [
        {
          path: '/devices',
          file: 'devices.json',
          jq: '.results',
          pagination: {
            query_param: 'page',
            start_from: 0,
            increment_by: 100,
          },
        },
      ],
    });

    expect(draft.maxParallel).toBe('3');
    expect(draft.headers[0]).toMatchObject({
      value: '',
      secret: true,
      storedSecret: true,
    });
    expect(draft.endpoints[0].pagination).toEqual({
      queryParam: 'page',
      startFrom: '0',
      incrementBy: '100',
    });
  });

  it('serializes complete lists and preserves an untouched saved secret on edit', () => {
    const draft = restDataSourceDraft({
      base_url: ' https://api.example.com ',
      headers: [
        { name: 'Authorization', secret: true },
        { name: 'X-Public', value: ' visible ' },
      ],
      endpoints: [
        { path: ' /devices ', file: ' devices.json ', jq: ' ' },
        { path: '/sites', file: 'sites.json', jq: '.results' },
      ],
    });
    draft.endpoints[1].pagination = {
      queryParam: ' page ',
      startFrom: '1',
      incrementBy: '25',
    };

    expect(restDataSourceTypeValues(draft, true)).toEqual({
      base_url: 'https://api.example.com',
      max_parallel: 5,
      headers: [
        { name: 'Authorization', secret: true },
        { name: 'X-Public', secret: false, value: ' visible ' },
      ],
      endpoints: [
        { path: '/devices', file: 'devices.json' },
        {
          path: '/sites',
          file: 'sites.json',
          jq: '.results',
          pagination: {
            query_param: 'page',
            start_from: 1,
            increment_by: 25,
          },
        },
      ],
    });

    draft.headers[0].value = 'Token replacement';
    expect(restDataSourceTypeValues(draft, true).headers).toContainEqual({
      name: 'Authorization',
      secret: true,
      value: 'Token replacement',
    });
  });

  it('includes a value when a saved secret header becomes public', () => {
    const draft = restDataSourceDraft({
      headers: [{ name: 'Authorization', secret: true }],
    });
    draft.headers[0].secret = false;

    expect(restDataSourceTypeValues(draft, true).headers).toEqual([
      { name: 'Authorization', secret: false, value: '' },
    ]);
  });
});
