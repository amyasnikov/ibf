import { describe, expect, it } from 'vitest';

import {
  changeLines,
  classifyChanges,
  collapseContext,
  formatPath,
  jsonLines,
  lineDiff,
  parsePointer,
} from './diff';

describe('parsePointer', () => {
  it('unescapes segments and renders appends', () => {
    expect(parsePointer('/block/1/values/a~1b/c~0d/-')).toEqual([
      'block',
      '1',
      'values',
      'a/b',
      'c~d',
      '-',
    ]);
    expect(formatPath(['tags', '-'])).toBe('tags/[append]');
    expect(parsePointer(undefined)).toEqual([]);
  });
});

describe('classifyChanges', () => {
  it('separates the root change, field changes, and cascades', () => {
    const result = classifyChanges({
      changes: [
        { op: 'remove', path: '/infra_scope/3', old: { name: 'prod' } },
        {
          op: 'remove',
          path: '/block/9',
          old: { entity_type: 'block', id: 9, name: 'vm' },
        },
      ],
      secret_changes: [],
    });
    expect(result.root?.path).toBe('/infra_scope/3');
    expect(result.fields).toEqual([]);
    expect(result.cascade).toEqual([
      { entity_type: 'block', id: 9, name: 'vm' },
    ]);
  });

  it('strips the entity prefix from update paths', () => {
    const result = classifyChanges({
      changes: [
        {
          op: 'replace',
          path: '/block/1/values/region',
          old: 'eu',
          value: 'us',
        },
        { op: 'add', path: '/block/1/values/tags/-', old: null, value: 'x' },
      ],
      secret_changes: [],
    });
    expect(result.root).toBeUndefined();
    expect(result.fields.map((field) => field.label)).toEqual([
      'values/region',
      'values/tags/[append]',
    ]);
  });
});

describe('changeLines', () => {
  it('renders scalar replaces as remove and add lines', () => {
    expect(
      changeLines({ op: 'replace', path: '/x', old: 'eu', value: 'us' }),
    ).toEqual([
      { kind: 'remove', text: '"eu"' },
      { kind: 'add', text: '"us"' },
    ]);
  });

  it('shows an explicit null and omits the absent side', () => {
    expect(
      changeLines({ op: 'replace', path: '/x', old: null, value: 1 }),
    ).toEqual([
      { kind: 'remove', text: 'null' },
      { kind: 'add', text: '1' },
    ]);
    expect(changeLines({ op: 'add', path: '/x', old: null, value: 1 })).toEqual(
      [{ kind: 'add', text: '1' }],
    );
    expect(
      changeLines({ op: 'remove', path: '/x', old: true, value: null }),
    ).toEqual([{ kind: 'remove', text: 'true' }]);
  });

  it('line-diffs nested replaces with sorted keys', () => {
    expect(
      changeLines({
        op: 'replace',
        path: '/x',
        old: { owner: 'alice', env: 'prod' },
        value: { env: 'prod', owner: 'bob' },
      }),
    ).toEqual([
      { kind: 'context', text: '{' },
      { kind: 'context', text: '  "env": "prod",' },
      { kind: 'remove', text: '  "owner": "alice"' },
      { kind: 'add', text: '  "owner": "bob"' },
      { kind: 'context', text: '}' },
    ]);
  });
});

describe('lineDiff', () => {
  it('falls back to full remove and add for very large inputs', () => {
    const before = Array.from({ length: 2001 }, (_, i) => `a${i}`);
    const after = Array.from({ length: 2001 }, (_, i) => `a${i}`);
    const lines = lineDiff(before, after);
    expect(lines).toHaveLength(4002);
    expect(lines[0].kind).toBe('remove');
    expect(lines.at(-1)?.kind).toBe('add');
  });
});

describe('collapseContext', () => {
  it('collapses unchanged runs far from changes', () => {
    const lines = lineDiff(
      jsonLines(Object.fromEntries([...'abcdefghij'].map((k) => [k, 1]))),
      jsonLines(
        Object.fromEntries(
          [...'abcdefghij'].map((k) => [k, k === 'j' ? 2 : 1]),
        ),
      ),
    );
    const collapsed = collapseContext(lines, 1);
    expect(collapsed[0]).toEqual({ kind: 'skip', count: 9 });
    expect(collapsed.filter((line) => line.kind === 'remove')).toHaveLength(1);
    expect(collapsed.at(-1)).toEqual({ kind: 'context', text: '}' });
  });

  it('keeps lines without changes as they are', () => {
    const lines = jsonLines({ a: 1 }).map((text) => ({
      kind: 'add' as const,
      text,
    }));
    expect(collapseContext(lines)).toEqual(lines);
  });
});
