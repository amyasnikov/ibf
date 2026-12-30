/** @vitest-environment jsdom */
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { MemoryRouter, Route, Routes } from 'react-router-dom';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';

import { currentUserQueryKey } from '../../api/auth';
import {
  DataFileChangelogPage,
  DataSourceChangelogPage,
} from './changelog-pages';

let root: Root;
let container: HTMLDivElement;
let client: QueryClient;
let fetchMock: ReturnType<typeof vi.fn>;
let sourceType: string;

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
  sourceType = 'local';
  fetchMock = vi.fn((path: string) => {
    if (path.includes('/auditentries')) {
      return Promise.resolve(Response.json({ items: [], total: 0 }));
    }
    if (path === '/api/files/5') {
      return Promise.resolve(
        Response.json({
          id: 5,
          path: 'vars.json',
          data_source: { id: 7, name: 'vars' },
        }),
      );
    }
    return Promise.resolve(
      Response.json({ id: 7, name: 'vars', type: sourceType, team: { id: 1 } }),
    );
  });
  vi.stubGlobal('fetch', fetchMock);
});

afterEach(async () => {
  await act(async () => root.unmount());
  client.clear();
  container.remove();
  vi.unstubAllGlobals();
});

async function render(path: string) {
  await act(async () =>
    root.render(
      <QueryClientProvider client={client}>
        <MemoryRouter initialEntries={[path]}>
          <Routes>
            <Route
              element={<DataSourceChangelogPage />}
              path="/datasources/:dataSourceId/changelog"
            />
            <Route
              element={<DataFileChangelogPage />}
              path="/files/:fileId/changelog"
            />
          </Routes>
        </MemoryRouter>
      </QueryClientProvider>,
    ),
  );
  await act(async () => {
    await new Promise((resolve) => setTimeout(resolve, 100));
  });
}

function activeTab(): string | null | undefined {
  return Array.from(container.querySelectorAll('nav a')).find(
    (tab) => tab.getAttribute('aria-current') === 'page',
  )?.textContent;
}

it('lists data source entries through the owner team route narrowed to the context', async () => {
  await render('/datasources/7/changelog');
  await vi.waitFor(() =>
    expect(fetchMock).toHaveBeenCalledWith(
      '/api/teams/1/auditentries?page=1&size=50&sort=-created_at&context_datasource=7',
      expect.anything(),
    ),
  );
  expect(container.querySelector('input[type="search"]')).not.toBeNull();
  expect(container.textContent).toContain('Filters');
  expect(activeTab()).toBe('Changelog');
});

it.each([
  ['local', ['Files', 'Changelog']],
  ['git', ['Files', 'Settings', 'Changelog']],
  ['rest', ['Files', 'Settings', 'Changelog']],
])(
  'renders the expected data source tabs for a %s source',
  async (type, expected) => {
    sourceType = type;
    await render('/datasources/7/changelog');
    await vi.waitFor(() =>
      expect(
        container.querySelectorAll('nav[aria-label="Data source sections"] > *')
          .length,
      ).toBe(expected.length),
    );
    expect(
      Array.from(
        container.querySelectorAll(
          'nav[aria-label="Data source sections"] > *',
        ),
      ).map((item) => item.textContent),
    ).toEqual(expected);
  },
);

it('lists data file entries through the owner team route narrowed to the object', async () => {
  await render('/files/5/changelog');
  await vi.waitFor(() =>
    expect(fetchMock).toHaveBeenCalledWith(
      '/api/teams/1/auditentries?page=1&size=50&sort=-created_at&object=data_file%3A5',
      expect.anything(),
    ),
  );
  expect(container.querySelector('input[type="search"]')).toBeNull();
  expect(container.textContent).not.toContain('Filters');
  expect(activeTab()).toBe('Changelog');
});

it.each(['/datasources/7/changelog', '/files/5/changelog'])(
  'hides %s from users outside the owning team',
  async (path) => {
    client.setQueryData(currentUserQueryKey, {
      id: 2,
      is_superuser: false,
      teams: [{ id: 9 }],
    });
    await render(path);
    await vi.waitFor(() =>
      expect(container.textContent).toContain(
        'Only the owning team can read the changelog.',
      ),
    );
    expect(fetchMock).not.toHaveBeenCalledWith(
      expect.stringContaining('/auditentries'),
      expect.anything(),
    );
  },
);

it.each(['git', 'rest'])(
  'shows no data file changelog for %s sources',
  async (type) => {
    sourceType = type;
    await render('/files/5/changelog');
    await vi.waitFor(() =>
      expect(container.textContent).toContain(
        'Synchronized files have no changelog.',
      ),
    );
    expect(
      container.querySelector('nav[aria-label="Data file sections"]'),
    ).toBeNull();
    expect(fetchMock).not.toHaveBeenCalledWith(
      expect.stringContaining('/auditentries'),
      expect.anything(),
    );
  },
);
