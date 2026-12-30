/** @vitest-environment jsdom */
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { MemoryRouter, Route, Routes } from 'react-router-dom';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';

import { currentUserQueryKey } from '../../api/auth';
import { DataFilePage } from './datafile-page';

vi.mock('../../components/structured-editor', () => ({
  CodeEditor: ({
    disabled,
    javascriptMode,
    label,
    value,
  }: {
    disabled?: boolean;
    javascriptMode?: boolean;
    label: string;
    value: string;
  }) => (
    <div
      data-disabled={String(Boolean(disabled))}
      data-js={String(Boolean(javascriptMode))}
      data-testid="code-editor"
    >
      <span>{label}</span>
      <pre>{value}</pre>
    </div>
  ),
}));

vi.mock('./json-file-viewer', () => ({
  JsonFileViewer: ({ label }: { label: string }) => (
    <div data-testid="json-file-viewer">{label}</div>
  ),
}));

let root: Root;
let container: HTMLDivElement;
let client: QueryClient;
let filePayload: Record<string, unknown>;
let sourcePayload: Record<string, unknown>;

beforeEach(() => {
  (
    globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }
  ).IS_REACT_ACT_ENVIRONMENT = true;
  container = document.createElement('div');
  document.body.append(container);
  root = createRoot(container);
  client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  client.setQueryData(currentUserQueryKey, {
    id: 1,
    is_superuser: false,
    teams: [{ id: 1 }],
  });
  filePayload = {
    id: 5,
    path: 'netbox/devices',
    data: '{"results":[{"id":9223372036854775807}]}',
    checksum: 'abc',
    data_source: { id: 7, name: 'netbox' },
    created_at: '2026-12-01T00:00:00Z',
    updated_at: '2026-12-01T00:00:00Z',
  };
  sourcePayload = {
    id: 7,
    name: 'netbox',
    type: 'rest',
    team: { id: 1 },
    created_at: '2026-12-01T00:00:00Z',
    updated_at: '2026-12-01T00:00:00Z',
  };
  vi.stubGlobal(
    'fetch',
    vi.fn((input: string | URL | Request) => {
      const url = String(input);
      if (url.startsWith('/api/files/5')) {
        return Promise.resolve(Response.json(filePayload));
      }
      if (url.startsWith('/api/datasources/7')) {
        return Promise.resolve(Response.json(sourcePayload));
      }
      return Promise.resolve(
        Response.json({ id: 1, is_superuser: false, teams: [{ id: 1 }] }),
      );
    }),
  );
});

afterEach(async () => {
  await act(async () => root.unmount());
  client.clear();
  container.remove();
  vi.unstubAllGlobals();
});

async function renderPage(
  path = '/files/5',
  expected: 'json-file-viewer' | 'code-editor' = 'json-file-viewer',
) {
  await act(async () => {
    root.render(
      <QueryClientProvider client={client}>
        <MemoryRouter initialEntries={[path]}>
          <Routes>
            <Route element={<DataFilePage />} path="/files/:fileId" />
          </Routes>
        </MemoryRouter>
      </QueryClientProvider>,
    );
  });
  for (
    let attempt = 0;
    attempt < 25 && !container.querySelector(`[data-testid="${expected}"]`);
    attempt++
  ) {
    await act(async () => {
      await new Promise((resolve) => setTimeout(resolve, 20));
    });
  }
  await act(async () => {
    await new Promise((resolve) => setTimeout(resolve, 20));
  });
}

function jsonViewer(): Element | null {
  return container.querySelector('[data-testid="json-file-viewer"]');
}

function codeEditor(): HTMLElement | null {
  return container.querySelector('[data-testid="code-editor"]');
}

it('shows JSON viewer for compact REST JSON regardless of file extension', async () => {
  await renderPage();
  expect(jsonViewer()).not.toBeNull();
  expect(codeEditor()).toBeNull();
});

it('shows JSON viewer for JSON files in git sources too', async () => {
  sourcePayload.type = 'git';
  filePayload.path = 'inventory/data.txt';
  await renderPage();
  expect(jsonViewer()).not.toBeNull();
});

it('keeps existing text editor for local files the user can edit', async () => {
  sourcePayload.type = 'local';
  filePayload.path = 'vars.json';
  filePayload.data = '{"a":1}';
  await renderPage('/files/5', 'code-editor');

  expect(jsonViewer()).toBeNull();
  const editor = codeEditor();
  expect(editor?.getAttribute('data-disabled')).toBe('false');
  expect(editor?.querySelector('pre')?.textContent).toBe('{"a":1}');
});

it('shows JSON viewer for local JSON files when user has read-only access', async () => {
  sourcePayload.type = 'local';
  sourcePayload.team = { id: 99 };
  filePayload.data = '{"a":1}';
  await renderPage();

  expect(jsonViewer()).not.toBeNull();
  expect(codeEditor()).toBeNull();
});

it('keeps plain code editor for non-JSON content in read-only sources', async () => {
  filePayload.data = 'a: 1\nb: 2\n';
  await renderPage('/files/5', 'code-editor');

  expect(jsonViewer()).toBeNull();
  const editor = codeEditor();
  expect(editor?.getAttribute('data-disabled')).toBe('true');
  expect(editor?.querySelector('pre')?.textContent).toBe('a: 1\nb: 2\n');
});

it('keeps JavaScript mode for validator paths even if contents are JSON', async () => {
  filePayload.path = 'validators/check.js';
  filePayload.data = '{"rule":1}';
  await renderPage('/files/5', 'code-editor');

  expect(jsonViewer()).toBeNull();
  expect(codeEditor()?.getAttribute('data-js')).toBe('true');
});
