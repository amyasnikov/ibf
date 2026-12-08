/** @vitest-environment jsdom */

import { act, type ReactNode } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { ApiRequestError } from '../../api/client';
import {
  ProviderValuesForm,
  localProviderValues,
  providerConfigSchema,
  type ProviderValueMeta,
  type ProviderValueSchema,
} from './provider-values-form';

vi.mock('../../components/modal', () => ({
  Modal: ({ children, open }: { children: ReactNode; open: boolean }) =>
    open ? <section>{children}</section> : null,
}));

let container: HTMLDivElement;
let root: Root;

beforeEach(() => {
  container = document.createElement('div');
  document.body.append(container);
  root = createRoot(container);
  (
    globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }
  ).IS_REACT_ACT_ENVIRONMENT = true;
});

afterEach(() => {
  act(() => root.unmount());
  container.remove();
});

function change(selector: string, value: string) {
  const control = container.querySelector(selector) as
    | HTMLInputElement
    | HTMLSelectElement
    | HTMLTextAreaElement;
  act(() => {
    Object.getOwnPropertyDescriptor(
      Object.getPrototypeOf(control),
      'value',
    )?.set?.call(control, value);
    control.dispatchEvent(new Event('change', { bubbles: true }));
  });
}

function clickButton(label: string) {
  act(() =>
    [...container.querySelectorAll('button')]
      .find((button) => button.textContent === label)
      ?.click(),
  );
}

function Harness({
  error,
  inheritedValues,
  inheritedValueMeta,
  initial = {},
  mode = 'create',
  onChange = vi.fn(),
  partial,
  schema,
  valueMeta,
}: {
  error?: unknown;
  inheritedValues?: Record<string, unknown>;
  inheritedValueMeta?: ProviderValueMeta;
  initial?: Record<string, unknown>;
  mode?: 'create' | 'edit' | 'read';
  onChange?: (value: Record<string, unknown>) => void;
  partial?: boolean;
  schema: ProviderValueSchema;
  valueMeta?: ProviderValueMeta;
}) {
  return (
    <ProviderValuesForm
      error={error}
      inheritedValues={inheritedValues}
      inheritedValueMeta={inheritedValueMeta}
      mode={mode}
      onChange={onChange}
      partial={partial}
      schema={schema}
      value={initial}
      valueMeta={valueMeta}
    />
  );
}

const secretSchema: ProviderValueSchema = {
  type: 'object',
  properties: { token: { type: 'string', 'x-secret': true } },
};

describe('ProviderValuesForm', () => {
  it('accepts only usable top-level provider schemas', () => {
    expect(providerConfigSchema({ provider: { type: 'object' } })).toEqual({
      type: 'object',
    });
    expect(providerConfigSchema({})).toBeUndefined();
    expect(
      providerConfigSchema({ provider: { type: 'array' } }),
    ).toBeUndefined();
  });

  it('orders fields and assembles scalar and YAML values', () => {
    const onChange = vi.fn();
    const schema: ProviderValueSchema = {
      type: 'object',
      required: ['region', 'enabled'],
      properties: {
        count: { type: 'number' },
        enabled: { type: 'boolean' },
        region: { type: 'string' },
        tags: { type: 'array' },
      },
    };
    act(() => root.render(<Harness onChange={onChange} schema={schema} />));

    expect(
      [...container.querySelectorAll('.icn-label')].map((label) =>
        label.textContent?.replace('*', '').trim(),
      ),
    ).toEqual(['Enabled', 'Region', 'Count']);

    change('select', 'false');
    change('input[type="text"]', 'eu-central-1');
    change('input[type="number"]', '3.5');
    expect(container.querySelector('textarea')?.value).toBe('[]');
    change('textarea', '- core');

    expect(onChange).toHaveBeenLastCalledWith({
      enabled: false,
      region: 'eu-central-1',
      count: 3.5,
      tags: ['core'],
    });
  });

  it('attaches backend schema errors to their fields', () => {
    const error = new ApiRequestError({
      status: 422,
      category: 'validation',
      detail: 'Provider validation failed.',
      extra: {
        field_errors: [
          {
            field_name: 'values',
            error_message: 'invalid schema',
            schema_errors: [
              { path: '$.hosturl', message: 'field is required' },
              { path: '$.username', message: 'field is required' },
            ],
          },
        ],
      },
    });
    act(() =>
      root.render(
        <Harness
          error={error}
          schema={{
            type: 'object',
            required: ['hosturl', 'username'],
            properties: {
              hosturl: { type: 'string' },
              username: { type: 'string' },
            },
          }}
        />,
      ),
    );

    for (const name of ['hosturl', 'username']) {
      const input = container.querySelector<HTMLInputElement>(
        `input[id$="-${name}"]`,
      )!;
      const errorId = input.getAttribute('aria-describedby');
      expect(input.getAttribute('aria-invalid')).toBe('true');
      expect(errorId).toBe(`${input.id}-error`);
      expect(document.getElementById(errorId!)?.textContent).toBe(
        'field is required',
      );
    }
    expect(container.textContent?.match(/field is required/g)).toHaveLength(2);
  });

  it('shows an inherited default after clearing an existing override', () => {
    const onChange = vi.fn();
    const schema: ProviderValueSchema = {
      type: 'object',
      required: ['region', 'token'],
      properties: {
        region: { type: 'string' },
        token: { type: 'string', 'x-secret': true },
      },
    };
    const valueMeta: ProviderValueMeta = {
      '/token': { secret: true, source: 'provider_type' },
    };
    act(() =>
      root.render(
        <Harness
          inheritedValues={{ region: 'eu-central-1' }}
          inheritedValueMeta={{ '/token': { secret: true } }}
          initial={{ region: 'us-west-2' }}
          mode="edit"
          onChange={onChange}
          schema={schema}
          valueMeta={valueMeta}
        />,
      ),
    );

    const region =
      container.querySelector<HTMLInputElement>('input[type="text"]')!;
    const token = container.querySelectorAll<HTMLInputElement>('input')[1]!;
    expect(region.value).toBe('us-west-2');
    expect(region.labels?.[0]?.textContent).not.toContain('Provider type');
    expect(token.required).toBe(false);
    expect(onChange).not.toHaveBeenCalled();

    change('input[type="text"]', 'us-east-1');
    expect(onChange).toHaveBeenLastCalledWith({ region: 'us-east-1' });
    change('input[type="text"]', '');
    expect(onChange).toHaveBeenLastCalledWith({});
    expect(region.value).toBe('eu-central-1');
    expect(region.labels?.[0]?.textContent).toContain('Provider type');
  });

  it('preserves, replaces, and clears a default secret for a required provider field', () => {
    const onChange = vi.fn();
    act(() =>
      root.render(
        <Harness
          mode="edit"
          onChange={onChange}
          partial
          schema={{ ...secretSchema, required: ['token'] }}
          valueMeta={{ '/token': { secret: true } }}
        />,
      ),
    );

    expect(container.querySelector('input')?.getAttribute('placeholder')).toBe(
      'Enter a new value to overwrite; leave blank to keep existing',
    );
    change('input', 'replacement');
    expect(onChange).toHaveBeenLastCalledWith({ token: 'replacement' });
    change('input', '');
    expect(onChange).toHaveBeenLastCalledWith({});
    clickButton('Clear value');
    expect(onChange).toHaveBeenLastCalledWith({ token: null });
    expect(container.textContent).toContain('Undo clear');
    change('input', 'replacement');
    change('input', '');
    expect(onChange).toHaveBeenLastCalledWith({});
    expect(container.textContent).not.toContain('Undo clear');
    expect(container.textContent).toContain('Clear value');
  });

  it('allows a required local secret to use its provider type default', () => {
    const onChange = vi.fn();
    act(() =>
      root.render(
        <Harness
          inheritedValueMeta={{ '/token': { secret: true } }}
          mode="edit"
          onChange={onChange}
          schema={{ ...secretSchema, required: ['token'] }}
          valueMeta={{ '/token': { secret: true } }}
        />,
      ),
    );

    clickButton('Use provider type default');
    expect(onChange).toHaveBeenLastCalledWith({ token: null });
    expect(container.textContent).toContain('Provider type');
  });

  it('shows whether secrets are defined without rendering their values', () => {
    const schema: ProviderValueSchema = {
      type: 'object',
      properties: {
        token: { type: 'string', 'x-secret': true },
        credentials: { type: 'object', 'x-secret': true },
        config: {
          type: 'object',
          properties: { password: { type: 'string', 'x-secret': true } },
        },
      },
    };
    act(() =>
      root.render(
        <Harness
          initial={{
            token: 'hidden-token',
            credentials: { key: 'hidden-key' },
          }}
          mode="read"
          schema={schema}
          valueMeta={{
            '/config/password': { secret: true, source: 'provider_type' },
            '/token': { secret: true },
          }}
        />,
      ),
    );

    expect(container.textContent).not.toContain('hidden-token');
    expect(container.textContent).not.toContain('hidden-key');
    expect(container.textContent).toContain('Defined');
    expect(container.textContent).toContain('Not set');
    expect(container.textContent).toContain('At least one is defined.');
  });

  it('deletes blank complex values but preserves explicit YAML values', () => {
    const onChange = vi.fn();
    const schema: ProviderValueSchema = {
      type: 'object',
      properties: { tags: { type: 'array' }, config: { type: 'object' } },
    };
    act(() =>
      root.render(
        <Harness
          initial={{ tags: ['core'], config: { enabled: true } }}
          onChange={onChange}
          schema={schema}
        />,
      ),
    );

    change('textarea[id$="-tags"]', '   ');
    expect(onChange).toHaveBeenLastCalledWith({ config: { enabled: true } });
    change('textarea[id$="-tags"]', '[]');
    expect(onChange).toHaveBeenLastCalledWith({
      config: { enabled: true },
      tags: [],
    });
    change('textarea[id$="-tags"]', 'null');
    expect(onChange).toHaveBeenLastCalledWith({
      config: { enabled: true },
      tags: null,
    });
    change('textarea[id$="-config"]', '{}');
    expect(onChange).toHaveBeenLastCalledWith({ config: {}, tags: null });
  });

  it('warns that a local YAML override replaces inherited nested secrets', () => {
    const onChange = vi.fn();
    const schema: ProviderValueSchema = {
      type: 'object',
      properties: {
        config: {
          type: 'object',
          properties: { password: { type: 'string', 'x-secret': true } },
        },
      },
    };
    const defaults = { config: { endpoint: 'shared' } };
    act(() =>
      root.render(
        <Harness
          inheritedValues={defaults}
          inheritedValueMeta={{ '/config/password': { secret: true } }}
          initial={defaults}
          mode="edit"
          onChange={onChange}
          schema={schema}
          valueMeta={{
            '/config': { source: 'provider_type' },
            '/config/password': { secret: true, source: 'provider_type' },
          }}
        />,
      ),
    );
    expect(container.textContent).toContain('At least one is defined.');
    expect(container.textContent).toContain(
      'A local override replaces this entire value',
    );
    change('textarea', 'endpoint: local');
    expect(onChange).toHaveBeenLastCalledWith({
      config: { endpoint: 'local' },
    });
    expect(container.textContent).toContain('None are defined.');
    expect(container.textContent).not.toContain('At least one is defined.');
    change('textarea', '');
    expect(onChange).toHaveBeenLastCalledWith({});
    expect(container.querySelector('textarea')?.value).toBe('endpoint: shared');
    expect(container.textContent).toContain('At least one is defined.');
  });

  it('derives local values from effective responses', () => {
    expect(
      localProviderValues(
        { region: 'default', endpoint: 'local' },
        { '/region': { source: 'provider_type' } },
      ),
    ).toEqual({ endpoint: 'local' });
  });
});
