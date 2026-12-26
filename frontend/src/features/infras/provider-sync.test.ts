import { describe, expect, it } from 'vitest';

import {
  providerSyncResults,
  ruleDraft,
  rulesWith,
  rulesWithout,
  unboundRequiredFields,
} from './provider-sync';

const rules = [
  {
    provider_type: { id: 5, name: 'aws' },
    enabled: true,
    file: 'aws.json',
    name_path: '/name',
    fields: [{ field_name: 'region', path: '/region' }],
  },
  {
    provider_type: { id: 6, name: 'dns' },
    enabled: false,
    file: 'dns.json',
    name_path: '/id',
    fields: [],
  },
];

const schema = {
  type: 'object',
  required: ['host', 'region', 'a/b'],
  properties: { host: {}, region: {}, port: {}, 'a/b': {} },
};

describe('provider sync rules', () => {
  it('replaces one rule and resends the others unchanged', () => {
    const draft = {
      enabled: false,
      file: 'aws-v2.json',
      name_path: '/hostname',
      fields: [],
    };
    expect(rulesWith(rules, 5, draft)).toEqual([
      { provider_type: 5, ...draft },
      {
        provider_type: 6,
        enabled: false,
        file: 'dns.json',
        name_path: '/id',
        fields: [],
      },
    ]);
  });

  it('appends a rule for a new provider type', () => {
    const draft = {
      enabled: true,
      file: 'k8s.json',
      name_path: '/n',
      fields: [],
    };
    const next = rulesWith(rules, 7, draft);
    expect(next.map((rule) => rule.provider_type)).toEqual([5, 6, 7]);
    expect(next[2]).toEqual({ provider_type: 7, ...draft });
  });

  it('drops one rule and keeps the others', () => {
    expect(rulesWithout(rules, 5)).toEqual([
      {
        provider_type: 6,
        enabled: false,
        file: 'dns.json',
        name_path: '/id',
        fields: [],
      },
    ]);
    expect(rulesWithout(undefined, 5)).toEqual([]);
  });

  it('lists required fields that have neither a binding nor a default', () => {
    expect(
      unboundRequiredFields(schema, { region: 'eu' }, [
        { field_name: 'host', path: '/address' },
      ]),
    ).toEqual(['a/b']);
    expect(unboundRequiredFields(undefined, undefined, [])).toEqual([]);
  });

  it('starts a new rule with escaped bindings for unbound required fields', () => {
    expect(ruleDraft(undefined, schema, { region: 'eu' })).toEqual({
      enabled: true,
      file: '',
      name_path: '/name',
      fields: [
        { field_name: 'host', path: '/host' },
        { field_name: 'a/b', path: '/a~1b' },
      ],
    });
  });

  it('copies an existing rule into the draft', () => {
    expect(ruleDraft(rules[0], schema, {})).toEqual({
      enabled: true,
      file: 'aws.json',
      name_path: '/name',
      fields: [{ field_name: 'region', path: '/region' }],
    });
  });
});

describe('provider sync results', () => {
  it('reads per-type counts, conflicts, retained providers, and errors', () => {
    const results = providerSyncResults({
      workflow: 'provider_sync',
      output: {
        provider_types: [
          {
            provider_type: { id: 5, name: 'aws' },
            created: 2,
            updated: 1,
            unchanged: 3,
            deleted: 0,
            conflicts: ['manual'],
            retained: [
              {
                provider: { id: 9, name: 'old' },
                blockers: [
                  { entity: 'infra_scope', items: [{ id: 2, name: 'prod' }] },
                ],
              },
            ],
          },
          {
            provider_type: { id: 6, name: 'dns' },
            created: 0,
            updated: 0,
            unchanged: 0,
            deleted: 0,
            error: 'inventory file "dns.json" does not exist',
          },
        ],
      },
    });

    expect(results).toEqual([
      {
        provider_type: { id: 5, name: 'aws' },
        created: 2,
        updated: 1,
        unchanged: 3,
        deleted: 0,
        conflicts: ['manual'],
        retained: [
          {
            provider: { id: 9, name: 'old' },
            blockers: [
              { entity: 'infra_scope', items: [{ id: 2, name: 'prod' }] },
            ],
          },
        ],
        error: undefined,
      },
      {
        provider_type: { id: 6, name: 'dns' },
        created: 0,
        updated: 0,
        unchanged: 0,
        deleted: 0,
        conflicts: [],
        retained: [],
        error: 'inventory file "dns.json" does not exist',
      },
    ]);
  });

  it('ignores other workflows and jobs without output', () => {
    expect(
      providerSyncResults({
        workflow: 'datasource_sync',
        output: { provider_types: [] },
      }),
    ).toBeUndefined();
    expect(providerSyncResults({ workflow: 'provider_sync' })).toBeUndefined();
    expect(providerSyncResults(undefined)).toBeUndefined();
  });
});
