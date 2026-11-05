/** @vitest-environment jsdom */
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { MemoryRouter, Route, Routes } from 'react-router-dom';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';

import { currentUserQueryKey } from '../../api/auth';
import {
  BlockTemplateChangelogPage,
  ProviderChangelogPage,
  ProviderTypeChangelogPage,
} from './changelog-pages';
import { BlockTemplateBlocksPage } from './template-blocks-page';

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
  client.setQueryData(currentUserQueryKey, {
    id: 1,
    is_superuser: false,
    teams: [{ id: 1 }],
  });
  fetchMock = vi.fn((path: string) => {
    if (path.includes('/auditentries')) {
      return Promise.resolve(Response.json({ items: [], total: 0 }));
    }
    if (path.startsWith('/api/infras/3/blocks')) {
      return Promise.resolve(
        Response.json({
          items: [{ id: 8, name: 'db-main', scope: { id: 2, name: 'prod' } }],
          total: 1,
          last_page: true,
        }),
      );
    }
    if (path === '/api/infras/3') {
      return Promise.resolve(Response.json({ id: 3, team: { id: 1 } }));
    }
    return Promise.resolve(
      Response.json({ id: 5, name: 'aws', infra: { id: 3, name: 'core' } }),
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
              element={<BlockTemplateBlocksPage />}
              path="/block-templates/:blockTemplateId/blocks"
            />
            <Route
              element={<BlockTemplateChangelogPage />}
              path="/block-templates/:blockTemplateId/changelog"
            />
            <Route
              element={<ProviderTypeChangelogPage />}
              path="/provider-types/:providerTypeId/changelog"
            />
            <Route
              element={<ProviderChangelogPage />}
              path="/providers/:providerId/changelog"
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

it.each([
  ['/block-templates/5/changelog', 'block_template', 'Block Template'],
  ['/provider-types/5/changelog', 'provider_type', 'Provider Type'],
  ['/providers/5/changelog', 'provider', 'Provider'],
])(
  'lists %s entries through the owner team route narrowed to the object',
  async (path, entityType, label) => {
    await render(path);
    await vi.waitFor(() =>
      expect(fetchMock).toHaveBeenCalledWith(
        `/api/teams/1/auditentries?page=1&size=50&sort=-created_at&object=${entityType}%3A5`,
        expect.anything(),
      ),
    );
    expect(container.querySelector('input[type="search"]')).toBeNull();
    expect(container.textContent).not.toContain('Filters');
    const tabs = Array.from(container.querySelectorAll('nav a'));
    expect(
      tabs
        .find((tab) => tab.textContent === 'Changelog')
        ?.getAttribute('aria-current'),
    ).toBe('page');
    expect(tabs.some((tab) => tab.textContent === label)).toBe(true);
  },
);

it('hides the changelog from users outside the owner team', async () => {
  client.setQueryData(currentUserQueryKey, {
    id: 2,
    is_superuser: false,
    teams: [{ id: 9 }],
  });
  await render('/providers/5/changelog');
  await vi.waitFor(() =>
    expect(container.textContent).toContain(
      'Only the infra owner team can read the changelog.',
    ),
  );
  expect(fetchMock).not.toHaveBeenCalledWith(
    expect.stringContaining('/auditentries'),
    expect.anything(),
  );
});

it('lists blocks using a block template in its Blocks tab', async () => {
  await render('/block-templates/5/blocks');
  await vi.waitFor(() => expect(container.textContent).toContain('db-main'));
  expect(fetchMock).toHaveBeenCalledWith(
    expect.stringMatching(/^\/api\/infras\/3\/blocks\?.*block_template=5/),
    expect.anything(),
  );
  const tabs = Array.from(
    container.querySelectorAll('nav[aria-label="Block Template sections"] a'),
  ).map((tab) => [tab.textContent, tab.getAttribute('aria-current')]);
  expect(tabs).toEqual([
    ['Block Template', null],
    ['Blocks', 'page'],
    ['Changelog', null],
  ]);
});
