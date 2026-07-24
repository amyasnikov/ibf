import { describe, expect, it } from 'vitest';

import type { DataSource, User } from '../../api/types';
import {
  canEditLocalDataFiles,
  canManageDataSource,
  dataSourceRole,
  dataSourceRoleTone,
} from './model';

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
    expect(canEditLocalDataFiles('Read-only', 'local')).toBe(false);
  });
});

describe('dataSourceRoleTone', () => {
  it('maps roles to status tones', () => {
    expect(dataSourceRoleTone('Superuser')).toBe('info');
    expect(dataSourceRoleTone('Owner')).toBe('success');
    expect(dataSourceRoleTone('Read-only')).toBe('neutral');
  });
});
