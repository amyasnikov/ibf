import { describe, expect, it } from 'vitest';

import type { DataSource, User } from '../../api/types';
import {
  buildDataSourceTypeValues,
  canEditLocalDataFiles,
  canManageDataSource,
  dataSourceRole,
  dataSourceRoleTone,
  dataSourceTypeLabel,
  dataSourceTypeValuesEqual,
  isSynchronizedDataSource,
} from './model';
import { restDataSourceDraft } from './rest';

const source: DataSource = {
  team: { id: 1, name: 'OPS' },
  type: 'local',
};

describe('dataSourceRole', () => {
  it('uses superuser, owner, then read-only precedence', () => {
    expect(dataSourceRole({ is_superuser: true } satisfies User, source)).toBe(
      'Superuser',
    );
    expect(dataSourceRole({ teams: [{ id: 1 }] } satisfies User, source)).toBe(
      'Owner',
    );
    expect(dataSourceRole({ teams: [{ id: 2 }] } satisfies User, source)).toBe(
      'Read-only',
    );
    expect(dataSourceRole({ teams: [] } satisfies User, source)).toBe(
      'Read-only',
    );
  });
});

describe('canManageDataSource', () => {
  it('allows owners and superusers only', () => {
    expect(canManageDataSource('Owner')).toBe(true);
    expect(canManageDataSource('Superuser')).toBe(true);
    expect(canManageDataSource('Read-only')).toBe(false);
  });
});

describe('canEditLocalDataFiles', () => {
  it('requires owner access and a local source', () => {
    expect(canEditLocalDataFiles('Owner', 'local')).toBe(true);
    expect(canEditLocalDataFiles('Owner', 'git')).toBe(false);
    expect(canEditLocalDataFiles('Owner', 'rest')).toBe(false);
    expect(canEditLocalDataFiles('Read-only', 'local')).toBe(false);
  });
});

describe('data source types', () => {
  it('labels REST and recognizes Git and REST as synchronized', () => {
    expect(dataSourceTypeLabel('rest')).toBe('REST');
    expect(isSynchronizedDataSource('local')).toBe(false);
    expect(isSynchronizedDataSource('git')).toBe(true);
    expect(isSynchronizedDataSource('rest')).toBe(true);
  });
});

describe('dataSourceRoleTone', () => {
  it('maps roles to status tones', () => {
    expect(dataSourceRoleTone('Superuser')).toBe('info');
    expect(dataSourceRoleTone('Owner')).toBe('success');
    expect(dataSourceRoleTone('Read-only')).toBe('neutral');
  });
});

describe('data source type values comparison', () => {
  it('treats a blank git password as unchanged and a typed one as changed', () => {
    const git: DataSource = {
      type: 'git',
      type_values: {
        url: 'https://example.com/repo.git',
        branch: 'main',
        username: 'bot',
        include_patterns: ['modules/**'],
      },
    };
    const form = new FormData();
    form.set('url', 'https://example.com/repo.git');
    form.set('branch', 'main');
    form.set('username', 'bot');
    form.set('password', '');
    form.set('include_patterns', 'modules/**');

    const unchanged = buildDataSourceTypeValues(
      'git',
      form,
      restDataSourceDraft(),
      true,
    );
    expect(unchanged).not.toHaveProperty('password');
    expect(dataSourceTypeValuesEqual(git, unchanged)).toBe(true);

    form.set('password', 'new-secret');
    const changed = buildDataSourceTypeValues(
      'git',
      form,
      restDataSourceDraft(),
      true,
    );
    expect(dataSourceTypeValuesEqual(git, changed)).toBe(false);
  });

  it('detects REST changes while ignoring untouched redacted secrets', () => {
    const rest: DataSource = {
      type: 'rest',
      type_values: {
        base_url: 'https://api.example.com',
        max_parallel: 5,
        headers: [{ name: 'Authorization', secret: true }],
        endpoints: [{ path: '/devices', file: 'devices.json' }],
      },
    };
    const draft = restDataSourceDraft(rest.type_values);
    const form = new FormData();
    const same = buildDataSourceTypeValues('rest', form, draft, true);
    expect(dataSourceTypeValuesEqual(rest, same)).toBe(true);

    const next = { ...draft, baseUrl: 'https://other.example.com' };
    const different = buildDataSourceTypeValues('rest', form, next, true);
    expect(dataSourceTypeValuesEqual(rest, different)).toBe(false);
  });
});
