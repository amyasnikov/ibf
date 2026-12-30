/** @vitest-environment jsdom */
import { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';

import { JsonFileViewer } from './json-file-viewer';
import { formatYamlForView } from './json-file-view';

vi.mock('@codemirror/lang-json', () => ({
  json: () => 'json-language',
}));

vi.mock('@codemirror/lang-yaml', () => ({
  yaml: () => 'yaml-language',
}));

vi.mock('@uiw/react-codemirror', () => ({
  default: ({
    'aria-label': ariaLabel,
    basicSetup,
    editable,
    extensions,
    value,
  }: {
    'aria-label'?: string;
    basicSetup?: Record<string, unknown>;
    editable?: boolean;
    extensions?: unknown[];
    value?: string;
  }) => (
    <div
      aria-label={ariaLabel}
      data-basic={JSON.stringify(basicSetup)}
      data-editable={String(editable)}
      data-extensions={extensions?.join(',')}
      data-testid="codemirror"
      data-value={value}
    />
  ),
}));

vi.mock('./json-file-view', async (importOriginal) => {
  const actual = await importOriginal<typeof import('./json-file-view')>();
  return {
    ...actual,
    formatYamlForView: vi.fn(actual.formatYamlForView),
  };
});

let root: Root;
let container: HTMLDivElement;

beforeEach(() => {
  (
    globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }
  ).IS_REACT_ACT_ENVIRONMENT = true;
  vi.mocked(formatYamlForView).mockClear();
  container = document.createElement('div');
  document.body.append(container);
  root = createRoot(container);
});

afterEach(async () => {
  await act(async () => root.unmount());
  container.remove();
});

function button(name: string): HTMLButtonElement {
  const found = Array.from(container.querySelectorAll('button')).find(
    (item) => item.textContent?.toLowerCase() === name,
  );
  if (!found) throw new Error(`Button ${name} not found`);
  return found;
}

function editor(): HTMLElement {
  return container.querySelector('[data-testid="codemirror"]')!;
}

it('defaults to formatted JSON with read-only code editor settings', async () => {
  const value = { b: 1, a: [true, null] };
  await act(async () =>
    root.render(<JsonFileViewer label="File contents" value={value} />),
  );

  expect(button('json').getAttribute('aria-pressed')).toBe('true');
  expect(button('yaml').getAttribute('aria-pressed')).toBe('false');
  expect(button('json').type).toBe('button');
  expect(editor().getAttribute('aria-label')).toBe('File contents');
  expect(editor().getAttribute('data-value')).toBe(
    '{\n  "b": 1,\n  "a": [\n    true,\n    null\n  ]\n}',
  );
  expect(editor().getAttribute('data-editable')).toBe('false');
  expect(editor().getAttribute('data-extensions')).toBe('json-language');
  expect(JSON.parse(editor().getAttribute('data-basic')!)).toEqual({
    lineNumbers: true,
    foldGutter: true,
  });
  expect(formatYamlForView).not.toHaveBeenCalled();
});

it('converts to YAML only when selected and caches the result', async () => {
  const value = { id: 1, items: ['a', 'b'] };
  await act(async () =>
    root.render(<JsonFileViewer label="File contents" value={value} />),
  );

  await act(async () => button('yaml').click());
  expect(button('yaml').getAttribute('aria-pressed')).toBe('true');
  expect(button('json').getAttribute('aria-pressed')).toBe('false');
  expect(editor().getAttribute('data-extensions')).toBe('yaml-language');
  expect(editor().getAttribute('data-value')).toContain('id: 1');
  expect(formatYamlForView).toHaveBeenCalledTimes(1);

  await act(async () => button('json').click());
  expect(button('json').getAttribute('aria-pressed')).toBe('true');
  expect(editor().getAttribute('data-extensions')).toBe('json-language');
  expect(editor().getAttribute('data-value')).toBe(
    '{\n  "id": 1,\n  "items": [\n    "a",\n    "b"\n  ]\n}',
  );

  await act(async () => button('yaml').click());
  expect(editor().getAttribute('data-value')).toContain('id: 1');
  expect(formatYamlForView).toHaveBeenCalledTimes(1);
});
