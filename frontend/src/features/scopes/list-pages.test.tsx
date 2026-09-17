/** @vitest-environment jsdom */

import {
  notifyManager,
  QueryClient,
  QueryClientProvider,
} from '@tanstack/react-query';
import { act, type ReactNode } from 'react';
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

import { InfraListPage } from '../infras/infra-pages';
import { HomePage, ScopeListPage } from './list-pages';

vi.mock('../auth/use-current-user', () => ({
  useCurrentUser: () => ({
    data: { is_superuser: false, teams: [] },
    error: null,
    isPending: false,
    refetch: vi.fn(),
  }),
}));

let container: HTMLDivElement;
let root: Root;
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
  fetchMock = vi.fn().mockImplementation(() =>
    Promise.resolve(
      new Response('{"items":[],"total":0,"last_page":true}', {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      }),
    ),
  );
  vi.stubGlobal('fetch', fetchMock);
});

afterEach(() => {
  act(() => root.unmount());
  container.remove();
  vi.unstubAllGlobals();
});

async function renderPage(entry: string, page: ReactNode) {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });

  await act(async () => {
    root.render(
      <QueryClientProvider client={client}>
        <MemoryRouter
          future={{ v7_relativeSplatPath: true, v7_startTransition: true }}
          initialEntries={[entry]}
        >
          {page}
        </MemoryRouter>
      </QueryClientProvider>,
    );
  });
  await act(async () => vi.waitFor(() => expect(client.isFetching()).toBe(0)));
  return client;
}

function renderHome(entry: string) {
  return renderPage(entry, <HomePage />);
}

it('loads only the selected home tab and resets state when switching tabs', async () => {
  await renderHome('/?tab=provide&q=cloud&page=2');

  await vi.waitFor(() =>
    expect(fetchMock).toHaveBeenCalledWith(
      '/api/v1/infras?page=2&size=20&q=cloud&sort=name&mine=true',
      expect.objectContaining({ credentials: 'include' }),
    ),
  );
  expect(container.textContent).toContain('Create Infra');

  const consume = [...container.querySelectorAll('a')].find(
    (link) => link.textContent === 'Consume',
  );
  act(() => consume?.click());

  await vi.waitFor(() =>
    expect(fetchMock).toHaveBeenCalledWith(
      '/api/v1/scopes?page=1&size=20&sort=name&mine=true',
      expect.objectContaining({ credentials: 'include' }),
    ),
  );
});

it('resets home pagination when searching', async () => {
  const client = await renderHome('/?page=3');

  await vi.waitFor(() =>
    expect(container.querySelector('input[name="q"]')).not.toBeNull(),
  );
  const input = container.querySelector<HTMLInputElement>('input[name="q"]')!;
  input.value = 'network';

  await act(async () => input.form?.requestSubmit());
  await act(async () => vi.waitFor(() => expect(client.isFetching()).toBe(0)));

  expect(fetchMock).toHaveBeenCalledWith(
    '/api/v1/scopes?page=1&size=20&q=network&sort=name&mine=true',
    expect.objectContaining({ credentials: 'include' }),
  );
});

it('defaults the infra index to owned infras and can show all infras', async () => {
  await renderPage('/infras', <InfraListPage />);

  await vi.waitFor(() =>
    expect(fetchMock).toHaveBeenCalledWith(
      '/api/v1/infras?page=1&size=50&sort=name&mine=true',
      expect.objectContaining({ credentials: 'include' }),
    ),
  );
  await vi.waitFor(() =>
    expect(container.querySelector('input[type="checkbox"]')).not.toBeNull(),
  );
  const checkbox = container.querySelector<HTMLInputElement>(
    'input[type="checkbox"]',
  )!;
  expect(checkbox.checked).toBe(true);

  act(() => checkbox.click());

  await vi.waitFor(() =>
    expect(fetchMock).toHaveBeenCalledWith(
      '/api/v1/infras?page=1&size=50&sort=name&mine=false',
      expect.objectContaining({ credentials: 'include' }),
    ),
  );
});

it('defaults the scope index to available scopes and can show all scopes', async () => {
  const client = await renderPage('/scopes', <ScopeListPage />);

  await vi.waitFor(() =>
    expect(fetchMock).toHaveBeenCalledWith(
      '/api/v1/scopes?page=1&size=50&sort=name&mine=true',
      expect.objectContaining({ credentials: 'include' }),
    ),
  );
  await vi.waitFor(() =>
    expect(container.querySelector('input[type="checkbox"]')).not.toBeNull(),
  );
  const checkbox = container.querySelector<HTMLInputElement>(
    'input[type="checkbox"]',
  )!;
  expect(checkbox.checked).toBe(true);

  await act(async () => checkbox.click());
  await act(async () => vi.waitFor(() => expect(client.isFetching()).toBe(0)));

  expect(fetchMock).toHaveBeenCalledWith(
    '/api/v1/scopes?page=1&size=50&sort=name&mine=false',
    expect.objectContaining({ credentials: 'include' }),
  );
});
