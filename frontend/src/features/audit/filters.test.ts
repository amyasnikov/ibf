import { describe, expect, it } from 'vitest';

import {
  activeAuditFilterCount,
  auditCriteria,
  auditFilterDraft,
  auditFilterParams,
  emptyAuditFilter,
  fromLocalInput,
  parseIds,
  toLocalInput,
} from './filters';

const global = { kind: 'global' } as const;
const scope = { kind: 'scope', id: 4 } as const;

describe('audit filters', () => {
  it('round-trips repeated URL criteria through the draft', () => {
    const url = new URLSearchParams(
      'q=prod&page=2&action=create&action=delete&object_type=block&object=5&object=6' +
        '&actor=3&workflow=apply_planned&job=10&job=11&context_infra=7',
    );
    const criteria = auditCriteria(url, global);
    expect(criteria.has('q')).toBe(false);
    expect(criteria.has('page')).toBe(false);
    expect(activeAuditFilterCount(criteria)).toBe(7);

    const draft = auditFilterDraft(criteria, 'prod');
    expect(draft).toMatchObject({
      search: 'prod',
      actions: ['create', 'delete'],
      objects: '5, 6',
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

  it('drops context filters for non-global sources', () => {
    const url = new URLSearchParams('context_team=2&action=update');
    expect(auditCriteria(url, scope).toString()).toBe('action=update');
    expect(
      auditFilterParams(
        { ...emptyAuditFilter, contextTeam: 2, actions: ['update'] },
        scope,
      ).toString(),
    ).toBe('action=update');
  });
});
