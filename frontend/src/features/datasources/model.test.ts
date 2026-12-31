import { describe, expect, it } from 'vitest';

import type { DataSource } from '../../api/types';
import { buildDataSourceUpdate } from './model';
import { restDataSourceDraft } from './rest';

describe('buildDataSourceUpdate', () => {
  const git: DataSource = {
    type: 'git',
    name: 'repo',
    type_values: {
      url: 'https://example.com/repo.git',
      branch: 'main',
      username: 'bot',
      include_patterns: ['modules/**'],
    },
  };

  function gitForm() {
    const form = new FormData();
    form.set('name', 'repo');
    form.set('url', 'https://example.com/repo.git');
    form.set('branch', 'main');
    form.set('username', 'bot');
    form.set('password', '');
    form.set('include_patterns', 'modules/**');
    return form;
  }

  it('returns undefined for a no-op git update and omits blank password', () => {
    expect(buildDataSourceUpdate(git, gitForm(), restDataSourceDraft())).toBe(
      undefined,
    );

    const form = gitForm();
    form.set('password', 'new-secret');
    expect(buildDataSourceUpdate(git, form, restDataSourceDraft())).toEqual({
      type_values: {
        url: 'https://example.com/repo.git',
        branch: 'main',
        username: 'bot',
        password: 'new-secret',
        include_patterns: ['modules/**'],
      },
    });
  });

  it('sends only changed git fields', () => {
    const form = gitForm();
    form.set('branch', 'develop');
    expect(buildDataSourceUpdate(git, form, restDataSourceDraft())).toEqual({
      type_values: {
        url: 'https://example.com/repo.git',
        branch: 'develop',
        username: 'bot',
        include_patterns: ['modules/**'],
      },
    });
  });

  const rest: DataSource = {
    type: 'rest',
    name: 'netbox',
    type_values: {
      base_url: 'https://api.example.com',
      max_parallel: 5,
      headers: [{ name: 'Authorization', secret: true }],
      endpoints: [{ path: '/devices', file: 'devices.json' }],
    },
  };

  it('ignores untouched redacted REST secrets when checking for changes', () => {
    const draft = restDataSourceDraft(rest.type_values);
    const form = new FormData();
    form.set('name', 'netbox');
    expect(buildDataSourceUpdate(rest, form, draft)).toBeUndefined();

    expect(
      buildDataSourceUpdate(rest, form, {
        ...draft,
        baseUrl: 'https://other.example.com',
      }),
    ).toEqual({
      type_values: {
        base_url: 'https://other.example.com',
        max_parallel: 5,
        headers: [{ name: 'Authorization', secret: true }],
        endpoints: [{ path: '/devices', file: 'devices.json' }],
      },
    });
  });

  it('sends only name for local data sources', () => {
    const local: DataSource = { type: 'local', name: 'vars', type_values: {} };
    const form = new FormData();
    form.set('name', 'renamed');
    expect(buildDataSourceUpdate(local, form, restDataSourceDraft())).toEqual({
      name: 'renamed',
    });

    form.set('name', 'vars');
    expect(
      buildDataSourceUpdate(local, form, restDataSourceDraft()),
    ).toBeUndefined();
  });
});
