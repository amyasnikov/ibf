/** @vitest-environment jsdom */

import { act, useState, type ReactNode } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import {
  ProviderValuesForm,
  providerConfigSchema,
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

function Harness({
  definedSecrets,
  initial = {},
  mode = 'create',
  onChange = vi.fn(),
  schema,
}: {
  definedSecrets?: string[];
  initial?: Record<string, unknown>;
  mode?: 'create' | 'edit' | 'read';
  onChange?: (value: Record<string, unknown>) => void;
  schema: ProviderValueSchema;
}) {
  const [value, setValue] = useState(initial);
  return (
    <ProviderValuesForm
      definedSecrets={definedSecrets}
      mode={mode}
      onChange={(next) => {
        setValue(next);
        onChange(next);
      }}
      schema={schema}
      value={value}
    />
  );
}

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

  it('preserves, replaces, and clears an optional secret on edit', () => {
    const onChange = vi.fn();
    const schema: ProviderValueSchema = {
      type: 'object',
      properties: { token: { type: 'string', 'x-secret': true } },
    };
    act(() =>
      root.render(<Harness mode="edit" onChange={onChange} schema={schema} />),
    );

    expect(container.querySelector('input')?.getAttribute('placeholder')).toBe(
      'Enter a value',
    );
    change('input', 'replacement');
    expect(onChange).toHaveBeenLastCalledWith({ token: 'replacement' });
    change('input', '');
    expect(onChange).toHaveBeenLastCalledWith({});
    act(() =>
      [...container.querySelectorAll('button')]
        .find((button) => button.textContent === 'Clear value')
        ?.click(),
    );
    expect(onChange).toHaveBeenLastCalledWith({ token: null });
  });

  it('explains how to replace a defined secret', () => {
    act(() =>
      root.render(
        <Harness
          definedSecrets={['/token']}
          mode="edit"
          schema={{
            type: 'object',
            properties: { token: { type: 'string', 'x-secret': true } },
          }}
        />,
      ),
    );

    expect(container.querySelector('input')?.getAttribute('placeholder')).toBe(
      'Enter a new value to overwrite; leave blank to keep existing',
    );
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
          definedSecrets={['/config/password', '/token']}
          initial={{
            token: 'hidden-token',
            credentials: { key: 'hidden-key' },
          }}
          mode="read"
          schema={schema}
        />,
      ),
    );

    expect(container.textContent).not.toContain('hidden-token');
    expect(container.textContent).not.toContain('hidden-key');
    expect(container.textContent).toContain('Defined');
    expect(container.textContent).toContain('Not set');
    expect(container.textContent).toContain('At least one is defined.');
  });
});
