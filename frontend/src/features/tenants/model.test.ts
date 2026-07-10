import { describe, expect, it } from 'vitest';

import type { Infra, Tenant, User } from '../../api/types';
import {
  blockStatusTone,
  blockValuesFor,
  formFields,
  sameBlockValues,
  tenantRole,
} from './model';

const infra: Infra = { team: { id: 1, name: 'OPS' } };
const tenant: Tenant = { granted_to: { id: 2, name: 'APP' } };

describe('tenantRole', () => {
  it('uses superuser, owner, customer, then read-only precedence', () => {
    expect(
      tenantRole({ is_superuser: true } satisfies User, tenant, infra),
    ).toBe('Superuser');
    expect(
      tenantRole({ teams: [{ id: 1 }] } satisfies User, tenant, infra),
    ).toBe('Owner');
    expect(
      tenantRole({ teams: [{ id: 2 }] } satisfies User, tenant, infra),
    ).toBe('Customer');
    expect(tenantRole({ teams: [] } satisfies User, tenant, infra)).toBe(
      'Read-only',
    );
  });
});

describe('formFields', () => {
  it('keeps supported generated fields and rejects malformed entries', () => {
    expect(
      formFields([
        { name: 'region', type: 'string', choices: ['eu', 'us'] },
        { name: 'replicas', type: 'number', min: 1, max: 5 },
        { name: 'bad', type: 'unsupported' },
        null,
      ]),
    ).toEqual([
      { name: 'region', type: 'string', choices: ['eu', 'us'] },
      { name: 'replicas', type: 'number', min: 1, max: 5 },
    ]);
  });
});

describe('blockValuesFor', () => {
  it('preserves explicit nulls and initializes required booleans to false', () => {
    expect(
      blockValuesFor(
        [
          { name: 'optional', type: 'string', mode: 'optional' },
          { name: 'enabled', type: 'boolean', mode: 'required' },
        ],
        { optional: null },
      ),
    ).toEqual({ optional: null, enabled: false });
  });

  it('recognizes unchanged primitive value maps regardless of key order', () => {
    expect(
      sameBlockValues({ name: 'a', count: 2 }, { count: 2, name: 'a' }),
    ).toBe(true);
  });
});

describe('blockStatusTone', () => {
  it('uses the neutral status tone for new Resource Blocks', () => {
    expect(blockStatusTone('new')).toBe('neutral');
  });
});
