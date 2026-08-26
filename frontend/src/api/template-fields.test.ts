import { describe, expect, it } from 'vitest';

import {
  changeBlockTemplateFieldMode,
  changeBlockTemplateFieldType,
  duplicateFieldNames,
  newBlockTemplateField,
  blockTemplateFields,
} from './template-fields';

describe('blockTemplateFields', () => {
  it('preserves common properties and all supported modes', () => {
    expect(
      blockTemplateFields([
        {
          name: 'region',
          verbose_name: 'Region',
          description: 'Deployment region',
          type: 'string',
          mode: 'required',
          choices: ['eu', 'us'],
        },
        { name: 'count', type: 'number', mode: 'optional', min: 1 },
        { name: 'enabled', type: 'boolean', mode: 'internal', default: true },
        {
          name: 'router',
          type: 'provider',
          mode: 'required',
          provider_type: 7,
          provider_alias: 'primary',
        },
        {
          name: 'network',
          type: 'block',
          mode: 'optional',
          block_template: 9,
          block_accessor: 'network.id',
        },
      ]),
    ).toEqual([
      {
        name: 'region',
        verbose_name: 'Region',
        description: 'Deployment region',
        type: 'string',
        mode: 'required',
        choices: ['eu', 'us'],
      },
      { name: 'count', type: 'number', mode: 'optional', min: 1 },
      { name: 'enabled', type: 'boolean', mode: 'internal', default: true },
      {
        name: 'router',
        type: 'provider',
        mode: 'required',
        provider_type: 7,
        provider_alias: 'primary',
      },
      {
        name: 'network',
        type: 'block',
        mode: 'optional',
        block_template: 9,
        block_accessor: 'network.id',
      },
    ]);
  });

  it('normalizes legacy missing modes and rejects unsupported fields', () => {
    expect(blockTemplateFields([{ name: 'region', type: 'string' }])).toEqual([
      { name: 'region', type: 'string', mode: 'optional' },
    ]);
    expect(blockTemplateFields([{ name: 'future', type: 'array' }])).toBeNull();
  });

  it('treats an empty string as no default value', () => {
    expect(
      blockTemplateFields([
        { name: 'region', type: 'string', mode: 'optional', default: '' },
      ]),
    ).toEqual([{ name: 'region', type: 'string', mode: 'optional' }]);
  });
});

describe('block template field changes', () => {
  it('preserves only common properties when changing type', () => {
    expect(
      changeBlockTemplateFieldType(
        {
          name: 'region',
          verbose_name: 'Region',
          description: 'Where to deploy',
          secret: true,
          type: 'string',
          mode: 'required',
          regex: '^eu-',
        },
        'provider',
      ),
    ).toEqual({
      name: 'region',
      verbose_name: 'Region',
      description: 'Where to deploy',
      type: 'provider',
      mode: 'required',
      provider_alias: '',
    });
  });

  it('removes controls forbidden for internal fields', () => {
    expect(
      changeBlockTemplateFieldMode(
        {
          name: 'region',
          type: 'string',
          mode: 'required',
          regex: '^eu-',
          choices: ['eu-west'],
          default: 'eu-west',
        },
        'internal',
      ),
    ).toEqual({
      name: 'region',
      type: 'string',
      mode: 'internal',
      default: 'eu-west',
    });
    expect(
      changeBlockTemplateFieldMode(
        {
          name: 'count',
          type: 'number',
          mode: 'required',
          default: 10,
          min: 1,
          max: 20,
        },
        'internal',
      ),
    ).toEqual({
      name: 'count',
      type: 'number',
      mode: 'internal',
      default: 10,
    });
  });

  it('creates required strings and finds duplicate non-empty names', () => {
    expect(newBlockTemplateField()).toEqual({
      name: '',
      type: 'string',
      mode: 'required',
    });
    expect([
      ...duplicateFieldNames([
        newBlockTemplateField('string', { name: '' }),
        newBlockTemplateField('string', { name: 'region' }),
        newBlockTemplateField('number', { name: 'region' }),
      ]),
    ]).toEqual(['region']);
  });

  it('keeps secret only for string fields', () => {
    expect(
      blockTemplateFields([
        { name: 'token', type: 'string', mode: 'required', secret: true },
        { name: 'count', type: 'number', mode: 'required', secret: true },
      ]),
    ).toEqual([
      { name: 'token', type: 'string', mode: 'required', secret: true },
      { name: 'count', type: 'number', mode: 'required' },
    ]);
  });
});
