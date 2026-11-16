/** @vitest-environment jsdom */
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { MemoryRouter, Route, Routes } from 'react-router-dom';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';

import { currentUserQueryKey } from '../../api/auth';
import { ProfileChangelogPage, ProfilePage } from './profile-page';

let root: Root;
let container: HTMLDivElement;
let client: QueryClient;
let fetchMock: ReturnType<typeof vi.fn>;

const currentUser = {
  id: 8,
  username: 'alice',
  email: 'alice@example.test',
  is_superuser: false,
};

beforeEach(() => {
  (
    globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }
  ).IS_REACT_ACT_ENVIRONMENT = true;
  container = document.createElement('div');
  document.body.append(container);
  root = createRoot(container);
  client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  client.setQueryData(currentUserQueryKey, currentUser);
  fetchMock = vi.fn((path: string) => {
    if (path.includes('/auditentries')) {
      return Promise.resolve(Response.json({ items: [], total: 0 }));
    }
    return Promise.resolve(Response.json(currentUser));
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
            <Route path="/profile" element={<ProfilePage />} />
            <Route
              path="/profile/changelog"
              element={<ProfileChangelogPage />}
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

it('shows the changelog tab on the profile page', async () => {
  await render('/profile');
  expect(tab('Profile').getAttribute('aria-current')).toBe('page');
  expect(tab('Changelog').getAttribute('href')).toBe('/profile/changelog');
});

it('lists the current user audit entries on the profile changelog tab', async () => {
  await render('/profile/changelog?action=create&actor=2');
  expect(fetchMock).toHaveBeenCalledWith(
    '/api/users/8/auditentries?page=1&size=50&sort=-created_at&action=create',
    expect.anything(),
  );
  expect(tab('Changelog').getAttribute('aria-current')).toBe('page');
  expect(tab('Profile').getAttribute('aria-current')).toBeNull();
});
