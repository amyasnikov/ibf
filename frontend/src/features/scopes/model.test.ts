import { describe, expect, it } from 'vitest';

import type { Infra, Scope, User } from '../../api/types';
import type { FormField } from '../../api/template-fields';
import {
  blockStatusTone,
  blockValuesFor,
  formFields,
  sameBlockValues,
  scopeRole,
} from './model';

const infra: Infra = { team: { id: 1, name: 'OPS' } };
const scope: Scope = { granted_to: { id: 2, name: 'APP' } };

describe('scopeRole', () => {
  it('uses superuser, owner, customer, then read-only precedence', () => {
    expect(scopeRole({ is_superuser: true } satisfies User, scope, infra)).toBe(
      'Superuser',
    );
    expect(scopeRole({ teams: [{ id: 1 }] } satisfies User, scope, infra)).toBe(
      'Owner',
    );
    expect(scopeRole({ teams: [{ id: 2 }] } satisfies User, scope, infra)).toBe(
      'Customer',
    );
    expect(scopeRole({ teams: [] } satisfies User, scope, infra)).toBe(
      'Read-only',
    );
  });
});

describe('formFields', () => {
  it('rejects a template containing malformed fields rather than dropping them', () => {
    expect(
      formFields([
        { name: 'region', type: 'string', choices: ['eu', 'us'] },
        { name: 'replicas', type: 'number', min: 1, max: 5 },
        { name: 'bad', type: 'unsupported' },
        null,
      ]),
    ).toBeNull();
  });

  it('accepts nested object and array form fields', () => {
    expect(
      formFields([
        {
          name: 'config',
          type: 'object',
          schema: [{ name: 'region', type: 'string', mode: 'required' }],
        },
        { name: 'tags', type: 'array', item_schema: { type: 'string' } },
      ]),
    ).toEqual([
      {
        name: 'config',
        type: 'object',
        schema: [{ name: 'region', type: 'string', mode: 'required' }],
      },
      { name: 'tags', type: 'array', item_schema: { type: 'string' } },
    ]);
  });
});

describe('blockValuesFor', () => {
  it('does not copy template defaults into block values', () => {
    expect(
      blockValuesFor(
        [
          {
            name: 'region',
            type: 'string',
            mode: 'optional',
            default: 'eu-central-1',
          },
          {
            name: 'replicas',
            type: 'number',
            mode: 'optional',
            default: 2,
          },
        ],
        {},
      ),
    ).toEqual({});
  });

  it('preserves explicit nulls and leaves unset booleans unselected', () => {
    expect(
      blockValuesFor(
        [
          { name: 'optional', type: 'string', mode: 'optional' },
          { name: 'enabled', type: 'boolean', mode: 'required' },
        ],
        { optional: null },
      ),
    ).toEqual({ optional: null });
    expect(
      blockValuesFor([{ name: 'enabled', type: 'boolean', mode: 'required' }], {
        enabled: false,
      }),
    ).toEqual({ enabled: false });
  });

  it('omits empty string secrets while editing, including defaults', () => {
    expect(
      blockValuesFor(
        [
          {
            name: 'token',
            type: 'string',
            mode: 'required',
            default: 'default-token',
            secret: true,
          },
          { name: 'region', type: 'string', mode: 'required' },
        ],
        { region: 'eu' },
        true,
      ),
    ).toEqual({ region: 'eu' });
  });

  it('sends explicit secret values and nulls while editing', () => {
    const fields: FormField[] = [
      {
        name: 'token',
        type: 'string' as const,
        mode: 'optional',
        secret: true,
      },
    ];

    expect(blockValuesFor(fields, { token: 'new' }, true)).toEqual({
      token: 'new',
    });
    expect(blockValuesFor(fields, { token: null }, true)).toEqual({
      token: null,
    });
  });

  it('leaves missing required nested booleans unset for backend validation', () => {
    expect(
      blockValuesFor(
        [
          {
            name: 'config',
            type: 'object',
            mode: 'required',
            schema: [{ name: 'enabled', type: 'boolean', mode: 'required' }],
          },
          {
            name: 'nodes',
            type: 'array',
            mode: 'optional',
            item_schema: {
              type: 'object',
              schema: [{ name: 'enabled', type: 'boolean', mode: 'required' }],
            },
          },
        ],
        { nodes: [{}] },
      ),
    ).toEqual({ config: {}, nodes: [{}] });
  });

  it('keeps required empty arrays and distinguishes optional empty from unset', () => {
    const fields: FormField[] = [
      {
        name: 'required_tags',
        type: 'array',
        mode: 'required',
        item_schema: { type: 'string' },
      },
      {
        name: 'optional_tags',
        type: 'array',
        mode: 'optional',
        item_schema: { type: 'string' },
      },
    ];

    expect(blockValuesFor(fields, {})).toEqual({ required_tags: [] });
    expect(blockValuesFor(fields, { optional_tags: [] })).toEqual({
      required_tags: [],
      optional_tags: [],
    });
  });

  it('never sends context fields as block values', () => {
    expect(
      blockValuesFor(
        [
          { name: 'ctx', type: 'context', mode: 'internal' },
          { name: 'region', type: 'string', mode: 'required' },
        ],
        { ctx: 'stale', region: 'eu' },
      ),
    ).toEqual({ region: 'eu' });
  });

  it('recognizes unchanged primitive value maps regardless of key order', () => {
    expect(
      sameBlockValues({ name: 'a', count: 2 }, { count: 2, name: 'a' }),
    ).toBe(true);
  });

  it('compares nested JSON values structurally', () => {
    expect(
      sameBlockValues(
        { config: { region: 'eu', tags: ['a', 'b'] } },
        { config: { tags: ['a', 'b'], region: 'eu' } },
      ),
    ).toBe(true);
    expect(
      sameBlockValues(
        { config: { tags: ['a', 'b'] } },
        { config: { tags: ['b', 'a'] } },
      ),
    ).toBe(false);
  });
});

describe('blockStatusTone', () => {
  it('uses the neutral status tone for new Blocks', () => {
    expect(blockStatusTone('new')).toBe('neutral');
  });
});
