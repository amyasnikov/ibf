import { describe, expect, it } from 'vitest';

import {
  changeBlockTemplateFieldMode,
  changeBlockTemplateFieldType,
  contextFieldsValid,
  duplicateFieldNames,
  fieldSchemasValid,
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
    expect(
      blockTemplateFields([{ name: 'future', type: 'future' }]),
    ).toBeNull();
  });

  it('accepts top-level context fields and rejects nested ones', () => {
    expect(
      blockTemplateFields([{ name: 'ctx', type: 'context', mode: 'internal' }]),
    ).toEqual([{ name: 'ctx', type: 'context', mode: 'internal' }]);
    expect(
      blockTemplateFields([
        {
          name: 'settings',
          type: 'object',
          schema: [{ name: 'ctx', type: 'context', mode: 'internal' }],
        },
      ]),
    ).toBeNull();
  });

  it('parses object and array schemas with scalar subfields', () => {
    expect(
      blockTemplateFields([
        {
          name: 'settings',
          type: 'object',
          mode: 'required',
          schema: [{ name: 'region', type: 'string', mode: 'required' }],
        },
        {
          name: 'instances',
          type: 'array',
          item_schema: {
            type: 'object',
            schema: [
              { name: 'size', type: 'number' },
              { name: 'enabled', type: 'boolean', mode: 'required' },
            ],
          },
        },
      ]),
    ).toEqual([
      {
        name: 'settings',
        type: 'object',
        mode: 'required',
        schema: [{ name: 'region', type: 'string', mode: 'required' }],
      },
      {
        name: 'instances',
        type: 'array',
        mode: 'optional',
        item_schema: {
          type: 'object',
          schema: [
            { name: 'size', type: 'number', mode: 'optional' },
            { name: 'enabled', type: 'boolean', mode: 'required' },
          ],
        },
      },
    ]);
  });

  it('rejects invalid or unsupported nested schemas instead of dropping fields', () => {
    expect(
      blockTemplateFields([
        {
          name: 'settings',
          type: 'object',
          schema: [{ name: 'network', type: 'block', mode: 'required' }],
        },
      ]),
    ).toBeNull();
    expect(
      blockTemplateFields([
        {
          name: 'instances',
          type: 'array',
          item_schema: {
            type: 'object',
            schema: [{ name: 'nested', type: 'object', schema: [] }],
          },
        },
      ]),
    ).toBeNull();
    expect(
      blockTemplateFields([
        {
          name: 'items',
          type: 'array',
          item_item_schema: { type: 'array' },
        },
      ]),
    ).toBeNull();
    expect(
      blockTemplateFields([
        {
          name: 'items',
          type: 'array',
          item_schema: { type: 'string', secret: true },
        },
      ]),
    ).toBeNull();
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

  it('creates editable object and array field schemas', () => {
    expect(newBlockTemplateField('object')).toMatchObject({
      type: 'object',
      schema: [{ name: '', type: 'string', mode: 'required' }],
    });
    expect(newBlockTemplateField('array')).toMatchObject({
      type: 'array',
      item_schema: { type: 'string' },
    });
  });

  it('requires non-empty, unique nested schemas', () => {
    expect(
      fieldSchemasValid([
        {
          name: 'settings',
          type: 'object',
          mode: 'required',
          schema: [
            { name: 'region', type: 'string' },
            { name: 'region', type: 'boolean' },
          ],
        },
      ]),
    ).toBe(false);
    expect(
      fieldSchemasValid([
        {
          name: 'instances',
          type: 'array',
          mode: 'optional',
          item_schema: { type: 'object', schema: [] },
        },
      ]),
    ).toBe(false);
  });

  it('keeps array item constraints and drops name, mode, and default', () => {
    expect(
      blockTemplateFields([
        {
          name: 'tags',
          type: 'array',
          mode: 'required',
          item_schema: {
            type: 'string',
            name: 'x',
            mode: 'required',
            default: 'a',
            choices: ['a', 'b'],
          },
        },
      ]),
    ).toEqual([
      {
        name: 'tags',
        type: 'array',
        mode: 'required',
        item_schema: { type: 'string', choices: ['a', 'b'] },
      },
    ]);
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

  it('creates internal context fields without metadata', () => {
    expect(
      newBlockTemplateField('context', {
        name: 'ctx',
        verbose_name: 'Context',
        description: 'Passed context',
        mode: 'required',
        secret: true,
      }),
    ).toEqual({ name: 'ctx', type: 'context', mode: 'internal' });
  });

  it('returns a context field to required mode when it becomes another type', () => {
    expect(
      changeBlockTemplateFieldType(
        { name: 'ctx', type: 'context', mode: 'internal' },
        'string',
      ),
    ).toEqual({ name: 'ctx', type: 'string', mode: 'required' });
  });

  it('suggests the ctx name when a field becomes a context field', () => {
    expect(
      changeBlockTemplateFieldType(
        { name: 'region', type: 'string', mode: 'required' },
        'context',
      ),
    ).toEqual({ name: 'ctx', type: 'context', mode: 'internal' });
  });

  it('allows at most one context field per template', () => {
    expect(
      contextFieldsValid([
        newBlockTemplateField('context', { name: 'ctx' }),
        newBlockTemplateField('string', { name: 'region' }),
      ]),
    ).toBe(true);
    expect(
      contextFieldsValid([
        newBlockTemplateField('context', { name: 'ctx' }),
        newBlockTemplateField('context', { name: 'module_ctx' }),
      ]),
    ).toBe(false);
  });
});
