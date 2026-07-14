import { describe, expect, it } from 'vitest';

import {
  changeResourceTemplateFieldMode,
  changeResourceTemplateFieldType,
  duplicateFieldNames,
  newResourceTemplateField,
  resourceTemplateFields,
} from './template-fields';

describe('resourceTemplateFields', () => {
  it('preserves common properties and all supported modes', () => {
    expect(
      resourceTemplateFields([
        {
          name: 'region',
          verbose_name: 'Region',
          description: 'Deployment region',
          type: 'string',
          mode: 'required',
          choices: ['eu', 'us'],
        },
        { name: 'count', type: 'number', mode: 'optional', min: 1 },
        { name: 'enabled', type: 'boolean', mode: 'hidden', default: true },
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
      { name: 'enabled', type: 'boolean', mode: 'hidden', default: true },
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
    expect(
      resourceTemplateFields([{ name: 'region', type: 'string' }]),
    ).toEqual([{ name: 'region', type: 'string', mode: 'optional' }]);
    expect(
      resourceTemplateFields([{ name: 'future', type: 'array' }]),
    ).toBeNull();
  });
});

describe('resource template field changes', () => {
  it('preserves only common properties when changing type', () => {
    expect(
      changeResourceTemplateFieldType(
        {
          name: 'region',
          verbose_name: 'Region',
          description: 'Where to deploy',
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

  it('removes controls forbidden for hidden fields', () => {
    expect(
      changeResourceTemplateFieldMode(
        {
          name: 'region',
          type: 'string',
          mode: 'required',
          regex: '^eu-',
          choices: ['eu-west'],
          default: 'eu-west',
        },
        'hidden',
      ),
    ).toEqual({
      name: 'region',
      type: 'string',
      mode: 'hidden',
      default: 'eu-west',
    });
    expect(
      changeResourceTemplateFieldMode(
        {
          name: 'count',
          type: 'number',
          mode: 'required',
          default: 10,
          min: 1,
          max: 20,
        },
        'hidden',
      ),
    ).toEqual({
      name: 'count',
      type: 'number',
      mode: 'hidden',
      default: 10,
    });
  });

  it('creates required strings and finds duplicate non-empty names', () => {
    expect(newResourceTemplateField()).toEqual({
      name: '',
      type: 'string',
      mode: 'required',
    });
    expect([
      ...duplicateFieldNames([
        newResourceTemplateField('string', { name: '' }),
        newResourceTemplateField('string', { name: 'region' }),
        newResourceTemplateField('number', { name: 'region' }),
      ]),
    ]).toEqual(['region']);
  });
});
