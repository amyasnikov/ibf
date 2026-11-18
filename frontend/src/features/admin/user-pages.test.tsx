/** @vitest-environment jsdom */
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { MemoryRouter, Route, Routes } from 'react-router-dom';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';

import { currentUserQueryKey } from '../../api/auth';
import { UserChangelogPage, UserDetailPage } from './user-pages';

let root: Root;
let container: HTMLDivElement;
let client: QueryClient;
let fetchMock: ReturnType<typeof vi.fn>;

beforeEach(() => {
  (
    globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }
  ).IS_REACT_ACT_ENVIRONMENT = true;
  container = document.createElement('div');
  document.body.append(container);
  root = createRoot(container);
  client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  client.setQueryData(currentUserQueryKey, { id: 1, is_superuser: true });
  fetchMock = vi.fn((path: string) => {
    if (path.includes('/auditentries')) {
      return Promise.resolve(Response.json({ items: [], total: 0 }));
    }
    return Promise.resolve(
      Response.json({
        id: 8,
        username: 'alice',
        email: 'alice@example.test',
        is_superuser: false,
      }),
    );
  });
  vi.stubGlobal('fetch', fetchMock);
});

afterEach(async () => {
  await act(async () => root.unmount());
  client.clear();
  container.remove();
  vi.unstubAllGlobals();
  (
    globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }
  ).IS_REACT_ACT_ENVIRONMENT = false;
});

async function render(path: string) {
  await act(async () =>
    root.render(
      <QueryClientProvider client={client}>
        <MemoryRouter initialEntries={[path]}>
          <Routes>
            <Route path="/admin/users/:userId" element={<UserDetailPage />} />
            <Route
              path="/admin/users/:userId/changelog"
              element={<UserChangelogPage />}
            />
          </Routes>
        </MemoryRouter>
      </QueryClientProvider>,
    ),
  );
  await act(async () => {
    await new Promise((resolve) => setTimeout(resolve, 25));
  });
}

function tab(label: string) {
  return Array.from(container.querySelectorAll('nav a')).find(
    (item) => item.textContent === label,
  )!;
}

it('shows the changelog tab on the user detail page', async () => {
  await render('/admin/users/8');
  expect(tab('User').getAttribute('aria-current')).toBe('page');
  expect(tab('Changelog').getAttribute('href')).toBe(
    '/admin/users/8/changelog',
  );
});

it('lists user audit entries on the changelog tab', async () => {
  await render('/admin/users/8/changelog?action=create');
  expect(fetchMock).toHaveBeenCalledWith(
    '/api/users/8/auditentries?page=1&size=50&sort=-created_at&action=create',
    expect.anything(),
  );
  expect(tab('Changelog').getAttribute('aria-current')).toBe('page');
  expect(tab('User').getAttribute('aria-current')).toBeNull();
});

it('lets users read their own changelog', async () => {
  client.setQueryData(currentUserQueryKey, { id: 8, is_superuser: false });
  await render('/admin/users/8/changelog');
  expect(fetchMock).toHaveBeenCalledWith(
    '/api/users/8/auditentries?page=1&size=50&sort=-created_at',
    expect.anything(),
  );
  expect(container.querySelector('[aria-disabled="true"]')).toBeNull();
});

it('hides the changelog from other users', async () => {
  client.setQueryData(currentUserQueryKey, {
    id: 2,
    username: 'bob',
    is_superuser: false,
  });
  await render('/admin/users/8/changelog');
  expect(container.textContent).toContain(
    'You are signed in as bob. Only alice and superusers can read this changelog.',
  );
  expect(container.querySelector('[aria-disabled="true"]')).not.toBeNull();
  expect(fetchMock).not.toHaveBeenCalledWith(
    expect.stringContaining('/auditentries'),
    expect.anything(),
  );
});
