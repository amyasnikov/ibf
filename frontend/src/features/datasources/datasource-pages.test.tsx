/** @vitest-environment jsdom */
import {
  notifyManager,
  QueryClient,
  QueryClientProvider,
} from '@tanstack/react-query';
import { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { MemoryRouter } from 'react-router-dom';
import {
  afterAll,
  afterEach,
  beforeAll,
  beforeEach,
  expect,
  it,
  vi,
} from 'vitest';

import { currentUserQueryKey } from '../../api/auth';
import { DataSourceListPage } from './datasource-pages';

let root: Root;
let container: HTMLDivElement;
let client: QueryClient;
let fetchMock: ReturnType<typeof vi.fn>;

beforeAll(() => {
  (
    globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }
  ).IS_REACT_ACT_ENVIRONMENT = true;
  notifyManager.setNotifyFunction((callback) => act(callback));
});

afterAll(() => {
  (
    globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }
  ).IS_REACT_ACT_ENVIRONMENT = false;
  notifyManager.setNotifyFunction((callback) => callback());
});

beforeEach(() => {
  container = document.createElement('div');
  document.body.append(container);
  root = createRoot(container);
  client = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
  client.setQueryData(currentUserQueryKey, {
    id: 1,
    username: 'alice',
    is_superuser: false,
    teams: [
      { id: 10, name: 'Alpha' },
      { id: 20, name: 'Beta' },
    ],
  });
  fetchMock = vi.fn((path: string) => {
    if (path.startsWith('/api/datasources')) {
      return Promise.resolve(
        Response.json({
          items: [
            {
              id: 101,
              name: 'own-ds',
              type: 'local',
              team: { id: 10, name: 'Alpha' },
            },
            {
              id: 202,
              name: 'shared-ds',
              type: 'local',
              team: { id: 99, name: 'Other' },
            },
          ],
          total: 2,
          last_page: true,
        }),
      );
    }
    return Promise.resolve(
      Response.json({ items: [], total: 0, last_page: true }),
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
          <DataSourceListPage />
        </MemoryRouter>
      </QueryClientProvider>,
    ),
  );
  await vi.waitFor(() => expect(listRequests().length).toBeGreaterThan(0));
}

function listRequests(): string[] {
  return fetchMock.mock.calls
    .map((call) => String(call[0]))
    .filter((path) => path.startsWith('/api/datasources?'));
}

function lastListQuery(): URLSearchParams {
  const requests = listRequests();
  return new URL(requests[requests.length - 1], 'http://localhost')
    .searchParams;
}

function mineCheckbox(): HTMLInputElement {
  const found = container.querySelector<HTMLInputElement>(
    'input[type="checkbox"]',
  );
  if (!found) throw new Error('mine checkbox not found');
  return found;
}

function teamSelect(): HTMLSelectElement {
  const found = container.querySelector<HTMLSelectElement>(
    'select[aria-label="Filter by team"]',
  );
  if (!found) throw new Error('team select not found');
  return found;
}

it('queries GET /api/datasources once with mine=true by default', async () => {
  await render('/datasources');

  await vi.waitFor(() => expect(container.textContent).toContain('own-ds'));
  expect(listRequests()).toHaveLength(1);
  expect(lastListQuery().get('mine')).toBe('true');
  expect(lastListQuery().has('team')).toBe(false);
  expect(mineCheckbox().checked).toBe(true);
  expect(
    fetchMock.mock.calls.every(
      (call) => !String(call[0]).startsWith('/api/teams'),
    ),
  ).toBe(true);

  expect(container.textContent).toContain('shared-ds');
  const editShared = container.querySelector<HTMLButtonElement>(
    'button[aria-label="Edit shared-ds"]',
  );
  const editOwn = container.querySelector<HTMLButtonElement>(
    'button[aria-label="Edit own-ds"]',
  );
  expect(editShared?.disabled).toBe(true);
  expect(editOwn?.disabled).toBe(false);
});

it('unchecks mine when picking a team and clears team when checking mine', async () => {
  await render('/datasources');

  await act(async () => {
    const select = teamSelect();
    select.value = '10';
    select.dispatchEvent(new Event('change', { bubbles: true }));
  });
  await vi.waitFor(() => expect(lastListQuery().get('team')).toBe('10'));
  expect(lastListQuery().get('mine')).toBe('false');
  expect(mineCheckbox().checked).toBe(false);

  await act(async () => {
    mineCheckbox().click();
  });
  await vi.waitFor(() => expect(lastListQuery().get('mine')).toBe('true'));
  expect(lastListQuery().has('team')).toBe(false);
  expect(mineCheckbox().checked).toBe(true);

  await act(async () => {
    mineCheckbox().click();
  });
  await vi.waitFor(() => expect(lastListQuery().get('mine')).toBe('false'));
});

it('keeps explicit mine=false and page params in a single paginated request', async () => {
  await render('/datasources?mine=false&page=2&size=25');

  await vi.waitFor(() => expect(container.textContent).toContain('own-ds'));
  expect(listRequests()).toHaveLength(1);
  expect(lastListQuery().get('mine')).toBe('false');
  expect(lastListQuery().get('page')).toBe('2');
  expect(lastListQuery().get('size')).toBe('25');
  expect(mineCheckbox().checked).toBe(false);
  expect(container.textContent).not.toContain('per team');
});
