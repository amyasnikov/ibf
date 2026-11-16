import { describe, expect, it } from 'vitest';

import {
  activeAuditFilterChips,
  activeAuditFilterCount,
  auditCriteria,
  auditFilterDraft,
  auditFilterParams,
  emptyAuditFilter,
  fromLocalInput,
  parseDateTimeText,
  parseIds,
  toLocalInput,
} from './filters';

const global = { kind: 'global' } as const;
const scope = { kind: 'scope', id: 4 } as const;

describe('audit filters', () => {
  it('round-trips repeated URL criteria through the draft', () => {
    const url = new URLSearchParams(
      'q=prod&page=2&action=create&action=delete&object_type=block&object_type=infra' +
        '&object=infra:5&actor=3&workflow=apply_planned&job=10&job=11&context_infra=7',
    );
    const criteria = auditCriteria(url, global);
    expect(criteria.has('q')).toBe(false);
    expect(criteria.has('page')).toBe(false);
    expect(criteria.has('object')).toBe(false);
    expect(activeAuditFilterCount(criteria)).toBe(6);

    const draft = auditFilterDraft(criteria, 'prod');
    expect(draft).toMatchObject({
      search: 'prod',
      actions: ['create', 'delete'],
      objectTypes: ['block', 'infra'],
      actors: [3],
      jobs: '10, 11',
      contextInfra: 7,
    });
    expect(auditFilterParams(draft, global).toString()).toBe(
      criteria.toString(),
    );
  });

  it('keeps only positive integer IDs', () => {
    expect(parseIds(' 1, 2 x -3 4.5,,7 ')).toEqual([1, 2, 7]);
    expect(
      auditFilterParams({ ...emptyAuditFilter, jobs: 'a, 0' }, global).size,
    ).toBe(0);
  });

  it('converts local date inputs to RFC 3339 and back', () => {
    const iso = fromLocalInput('2026-03-04T05:06')!;
    expect(iso).toMatch(/^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:00\.000Z$/);
    expect(toLocalInput(iso)).toBe('2026-03-04T05:06');
    expect(toLocalInput('garbage')).toBe('');
    const params = auditFilterParams(
      { ...emptyAuditFilter, createdAfter: '2026-03-04T05:06' },
      global,
    );
    expect(params.get('created_after')).toBe(iso);
  });

  it('drops context and object type filters for scope sources', () => {
    const url = new URLSearchParams(
      'context_team=2&object_type=block&action=update',
    );
    expect(auditCriteria(url, scope).toString()).toBe('action=update');
    expect(
      auditFilterParams(
        {
          ...emptyAuditFilter,
          contextTeam: 2,
          objectTypes: ['block'],
          actions: ['update'],
        },
        scope,
      ).toString(),
    ).toBe('action=update');
  });

  it('drops actor filters for user sources', () => {
    const user = { kind: 'user', id: 4 } as const;
    const url = new URLSearchParams(
      'actor=2&action=update&context_team=3&context_infra=5',
    );
    expect(auditCriteria(url, user).toString()).toBe(
      'action=update&context_infra=5&context_team=3',
    );
    expect(
      auditFilterParams(
        { ...emptyAuditFilter, actors: [2], actions: ['update'] },
        user,
      ).toString(),
    ).toBe('action=update');
  });

  it('parses typed dates with an optional 24-hour time', () => {
    expect(parseDateTimeText('2026-03-04', '23:59')).toBe('2026-03-04T23:59');
    expect(parseDateTimeText(' 2026-03-04 07:05 ', '00:00')).toBe(
      '2026-03-04T07:05',
    );
    expect(parseDateTimeText('2026-03-04T07:05', '00:00')).toBe(
      '2026-03-04T07:05',
    );
    expect(parseDateTimeText('2026-02-30', '00:00')).toBeUndefined();
    expect(parseDateTimeText('2026-03-04 24:00', '00:00')).toBeUndefined();
    expect(parseDateTimeText('04/03/2026', '00:00')).toBeUndefined();
  });

  it('keeps only change filters for block sources', () => {
    const block = { kind: 'block', scopeId: 4, blockId: 9 } as const;
    const url = new URLSearchParams(
      'action=update&workflow=do_import&job=3&object_type=block&object=block:1&actor=2',
    );
    expect(auditCriteria(url, block).toString()).toBe('action=update&actor=2');
    expect(
      auditFilterParams(
        {
          ...emptyAuditFilter,
          actions: ['update'],
          workflows: ['do_import'],
          jobs: '3',
        },
        block,
      ).toString(),
    ).toBe('action=update');
  });

  it('keeps object type and job filters for data source sources', () => {
    const datasource = { kind: 'datasource', id: 7, teamId: 1 } as const;
    const url = new URLSearchParams(
      'action=execute&object_type=data_file&workflow=datasource_sync&job=3&context_infra=2',
    );
    expect(auditCriteria(url, datasource).toString()).toBe(
      'action=execute&object_type=data_file&job=3',
    );
  });
});

describe('active filter chips', () => {
  it('groups values per filter and puts search first', () => {
    const criteria = new URLSearchParams(
      'action=create&action=delete&actor=3&created_after=2026-10-01T00:00:00Z',
    );
    expect(activeAuditFilterChips(criteria, 'vpc')).toEqual([
      { keys: ['q'], label: 'Search', values: ['vpc'] },
      { keys: ['action'], label: 'Action', values: ['create', 'delete'] },
      { keys: ['actor'], label: 'Actor', values: ['3'] },
      {
        keys: ['created_after'],
        label: 'Created after',
        values: ['2026-10-01T00:00:00Z'],
      },
    ]);
    expect(activeAuditFilterChips(new URLSearchParams(), '')).toEqual([]);
  });
});
