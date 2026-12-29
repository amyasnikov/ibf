/** @vitest-environment jsdom */

import {
  notifyManager,
  QueryClient,
  QueryClientProvider,
} from '@tanstack/react-query';
import { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { MemoryRouter, useLocation } from 'react-router-dom';
import {
  afterAll,
  afterEach,
  beforeAll,
  beforeEach,
  expect,
  it,
  vi,
} from 'vitest';

import type { Scope } from '../../api/types';
import { ScopeBlocksPanel } from './blocks';
import type { ScopeJobController } from './job-controller';
import type { ScopeRole } from './model';

let container: HTMLDivElement;
let root: Root;
let fetchMock: ReturnType<typeof vi.fn>;
let savedItems: Record<string, unknown>[];

function Probe() {
  const location = useLocation();
  return <output data-testid="location">{location.search}</output>;
}

function response(data: unknown) {
  return new Response(JSON.stringify(data), {
    status: 200,
    headers: { 'Content-Type': 'application/json' },
  });
}

beforeAll(() => {
  (
    globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }
  ).IS_REACT_ACT_ENVIRONMENT = true;
  HTMLDialogElement.prototype.showModal = function () {
    this.setAttribute('open', '');
  };
  HTMLDialogElement.prototype.close = function () {
    this.removeAttribute('open');
  };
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
  savedItems = [
    {
      id: 7,
      name: 'New blocks',
      belongs_to_owner: false,
      weight: 1000,
      filters: { status: 'new', q: 'prod' },
    },
  ];
  fetchMock = vi.fn((path: string, init?: RequestInit) => {
    if (path.includes('/savedfilters/7') && init?.method === 'PATCH') {
      savedItems[0] = { ...savedItems[0], ...JSON.parse(String(init.body)) };
      return Promise.resolve(response({ message: 'updated' }));
    }
    if (path.includes('/savedfilters/7') && init?.method === 'DELETE') {
      savedItems = savedItems.filter((item) => item.id !== 7);
      return Promise.resolve(response(undefined));
    }
    if (path.includes('/savedfilters') && init?.method === 'POST') {
      savedItems.push({
        id: 9,
        name: 'My view',
        belongs_to_owner: false,
        weight: 1000,
        filters: { q: 'other' },
      });
      return Promise.resolve(response({ id: 9 }));
    }
    if (path.includes('/savedfilters')) {
      return Promise.resolve(
        response({
          items: savedItems,
          total: savedItems.length,
          last_page: true,
        }),
      );
    }
    if (path.includes('/blocktemplates')) {
      return Promise.resolve(
        response({ items: [{ id: 5, name: 'VM' }], total: 1, last_page: true }),
      );
    }
    return Promise.resolve(response({ items: [], total: 0, last_page: true }));
  });
  vi.stubGlobal('fetch', fetchMock);
});
afterEach(() => {
  act(() => root.unmount());
  container.remove();
  vi.unstubAllGlobals();
});

async function renderPanel(
  entry = '/scopes/12/blocks',
  role: ScopeRole = 'Owner',
) {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  await act(async () => {
    root.render(
      <QueryClientProvider client={client}>
        <MemoryRouter initialEntries={[entry]}>
          <Probe />
          <ScopeBlocksPanel
            infraId={4}
            job={{ isActive: false } as ScopeJobController}
            role={role}
            scope={{ id: 12 } as Scope}
          />
        </MemoryRouter>
      </QueryClientProvider>,
    );
  });
  await act(async () => vi.waitFor(() => expect(client.isFetching()).toBe(0)));
}

it('selects a saved tab, then moves search edits to a shareable Custom view', async () => {
  await renderPanel();
  const tab = await vi.waitFor(() => {
    const element = [
      ...container.querySelectorAll<HTMLButtonElement>('[role="tab"]'),
    ].find((item) => item.textContent === 'New blocks');
    expect(element).toBeDefined();
    return element!;
  });
  await act(async () => tab.click());
  await vi.waitFor(() =>
    expect(fetchMock).toHaveBeenCalledWith(
      '/api/infras/4/blocks?page=1&size=50&sort=name&scope=12&saved_filter=7',
      expect.anything(),
    ),
  );
  expect(
    container.querySelector('[data-testid="location"]')?.textContent,
  ).toContain('saved_filter=7');

  const search = container.querySelector<HTMLInputElement>('input[name="q"]')!;
  search.value = 'other';
  await act(async () => search.form?.requestSubmit());
  expect(container.querySelector('[aria-selected="true"]')?.textContent).toBe(
    'Custom',
  );
  const location =
    container.querySelector('[data-testid="location"]')?.textContent ?? '';
  expect(location).toContain('status=new');
  expect(location).toContain('q=other');
  expect(location).not.toContain('saved_filter');
});

it('edits and clears Search in the advanced filter popup', async () => {
  await renderPanel(
    '/scopes/12/blocks?q=prod&status=new&owner_managed=true&page=2',
  );
  await act(async () => {
    [...container.querySelectorAll<HTMLButtonElement>('button')]
      .find((button) => button.textContent?.includes('Filters'))
      ?.click();
  });
  const search = [
    ...document.querySelectorAll<HTMLInputElement>('dialog input'),
  ].find((input) => input.parentElement?.textContent?.includes('Search'))!;
  expect(search.value).toBe('prod');
  const ownerManaged = [
    ...document.querySelectorAll<HTMLSelectElement>('dialog select'),
  ].find((select) =>
    select.parentElement?.textContent?.includes('Owner managed'),
  )!;
  expect(ownerManaged.value).toBe('true');
  await act(async () => {
    Object.getOwnPropertyDescriptor(
      HTMLInputElement.prototype,
      'value',
    )?.set?.call(search, 'staging');
    search.dispatchEvent(new Event('input', { bubbles: true }));
    ownerManaged.value = 'false';
    ownerManaged.dispatchEvent(new Event('change', { bubbles: true }));
  });
  await act(async () =>
    document.querySelector<HTMLFormElement>('dialog form')?.requestSubmit(),
  );
  let location =
    container.querySelector('[data-testid="location"]')?.textContent ?? '';
  expect(location).toContain('q=staging');
  expect(location).toContain('status=new');
  expect(location).toContain('owner_managed=false');
  expect(location).not.toContain('page=2');

  await act(async () => {
    [...container.querySelectorAll<HTMLButtonElement>('button')]
      .find((button) => button.textContent?.includes('Filters'))
      ?.click();
  });
  await act(async () => {
    [...document.querySelectorAll<HTMLButtonElement>('dialog button')]
      .find((button) => button.textContent === 'Clear')
      ?.click();
  });
  location =
    container.querySelector('[data-testid="location"]')?.textContent ?? '';
  expect(location).not.toContain('q=');
  expect(location).not.toContain('status=');
  expect(location).not.toContain('owner_managed=');
  expect(container.querySelector('[aria-selected="true"]')?.textContent).toBe(
    'All',
  );
});

it('saves a Custom view from the icon beside its tab', async () => {
  await renderPanel('/scopes/12/blocks?q=other&owner_managed=false');
  await act(async () =>
    container
      .querySelector<HTMLButtonElement>('[aria-label="Save Custom filter"]')
      ?.click(),
  );
  await vi.waitFor(() =>
    expect(
      document.querySelector(
        'dialog input[aria-describedby="filter-name-error"]',
      ),
    ).not.toBeNull(),
  );
  const name = document.querySelector<HTMLInputElement>(
    'dialog input[aria-describedby="filter-name-error"]',
  )!;
  await act(async () => {
    Object.getOwnPropertyDescriptor(
      HTMLInputElement.prototype,
      'value',
    )?.set?.call(name, 'My view');
    name.dispatchEvent(new Event('input', { bubbles: true }));
  });
  await act(async () =>
    document.querySelector<HTMLFormElement>('dialog form')?.requestSubmit(),
  );
  await vi.waitFor(() =>
    expect(fetchMock).toHaveBeenCalledWith(
      '/api/savedfilters',
      expect.objectContaining({ method: 'POST' }),
    ),
  );
  const body = fetchMock.mock.calls.find(
    ([path]) => path === '/api/savedfilters',
  )?.[1]?.body;
  expect(JSON.parse(String(body))).toMatchObject({
    name: 'My view',
    belongs_to_owner: false,
    weight: 1000,
    filters: { q: 'other', owner_managed: 'false' },
  });
  await vi.waitFor(() =>
    expect(
      container.querySelector('[data-testid="location"]')?.textContent,
    ).toContain('saved_filter=9'),
  );
});

it('opens and updates the active saved filter', async () => {
  await renderPanel('/scopes/12/blocks?saved_filter=7');
  await vi.waitFor(() =>
    expect(
      container.querySelector('[aria-label="View or edit filter New blocks"]'),
    ).not.toBeNull(),
  );
  await act(async () =>
    container
      .querySelector<HTMLButtonElement>(
        '[aria-label="View or edit filter New blocks"]',
      )
      ?.click(),
  );
  expect(document.querySelector('dialog h2')?.textContent).toBe(
    'Edit saved filter',
  );
  const name = document.querySelector<HTMLInputElement>(
    'dialog input[aria-describedby="filter-name-error"]',
  )!;
  expect(name.value).toBe('New blocks');
  const search = [
    ...document.querySelectorAll<HTMLInputElement>('dialog input'),
  ].find((input) => input.parentElement?.textContent?.includes('Search'))!;
  expect(search.value).toBe('prod');
  await act(async () => {
    Object.getOwnPropertyDescriptor(
      HTMLInputElement.prototype,
      'value',
    )?.set?.call(name, 'Updated blocks');
    name.dispatchEvent(new Event('input', { bubbles: true }));
  });
  await act(async () =>
    document.querySelector<HTMLFormElement>('dialog form')?.requestSubmit(),
  );
  await vi.waitFor(() =>
    expect(fetchMock).toHaveBeenCalledWith(
      '/api/savedfilters/7',
      expect.objectContaining({ method: 'PATCH' }),
    ),
  );
  const body = fetchMock.mock.calls.find(
    ([path, init]) =>
      path === '/api/savedfilters/7' && init?.method === 'PATCH',
  )?.[1]?.body;
  expect(JSON.parse(String(body))).toMatchObject({
    name: 'Updated blocks',
    filters: { status: 'new', q: 'prod' },
  });
  await vi.waitFor(() => expect(document.querySelector('dialog')).toBeNull());
  expect(
    container.querySelector('[data-testid="location"]')?.textContent,
  ).toContain('saved_filter=7');
});

it('shows an owner filter without edit or delete access for a consumer', async () => {
  savedItems[0] = { ...savedItems[0], belongs_to_owner: true, weight: 0 };
  await renderPanel('/scopes/12/blocks?saved_filter=7', 'Customer');
  expect(
    container.querySelector('[aria-label="Delete filter New blocks"]'),
  ).toBeNull();
  await vi.waitFor(() =>
    expect(
      container.querySelector('[aria-label="View or edit filter New blocks"]'),
    ).not.toBeNull(),
  );
  await act(async () =>
    container
      .querySelector<HTMLButtonElement>(
        '[aria-label="View or edit filter New blocks"]',
      )
      ?.click(),
  );
  expect(document.querySelector('dialog h2')?.textContent).toBe(
    'View saved filter',
  );
  expect(
    [...document.querySelectorAll<HTMLSelectElement>('dialog select')].find(
      (select) => select.parentElement?.textContent?.includes('Ownership'),
    )?.value,
  ).toBe('owner');
  expect(document.querySelector('dialog button[type="submit"]')).toBeNull();
  expect(
    document.querySelector<HTMLInputElement>(
      'dialog input[aria-describedby="filter-name-error"]',
    )?.disabled,
  ).toBe(true);
});

it('disables resource import for a consumer', async () => {
  await renderPanel('/scopes/12/blocks', 'Customer');
  const button = [
    ...container.querySelectorAll<HTMLButtonElement>('button'),
  ].find((item) => item.textContent?.includes('Import selected'));
  expect(button?.disabled).toBe(true);
  expect(button?.title).toBe('Your role cannot import Blocks');
});

it('updates Diff & apply and Import selected after direct and cascade deletes', async () => {
  const network = { id: 1, name: 'network' };
  const app = { id: 2, name: 'app', status: 'new' };
  const database = { id: 3, name: 'database', status: 'new' };
  let items = [network, app, database];
  const base = fetchMock.getMockImplementation()!;
  fetchMock.mockImplementation(async (path: string, init?: RequestInit) => {
    if (path.startsWith('/api/infras/4/blocks?')) {
      return response({ items, total: items.length, last_page: true });
    }
    if (path === '/api/blocks/1/delete-preview') {
      return response({
        can_delete: true,
        target: { entity: 'block', ...network },
        cascade_deleted: {
          total: 1,
          entities: [{ entity: 'block', total: 1, items: [app] }],
        },
      });
    }
    if (path === '/api/blocks/3/delete-preview') {
      return response({
        can_delete: true,
        target: { entity: 'block', ...database },
      });
    }
    if (path === '/api/blocks/1' || path === '/api/blocks/3') {
      if (init?.method === 'DELETE') {
        items = path.endsWith('/1') ? [database] : [];
        return new Response(null, { status: 204 });
      }
      return response({ scope: { id: 12 } });
    }
    return base(path, init);
  });

  const diffButton = () => container.querySelector('button.icn-button-job');
  const importButton = () =>
    [...container.querySelectorAll('button')].find((item) =>
      item.textContent?.startsWith('Import selected'),
    );
  const selection = (name: string) =>
    container.querySelector<HTMLInputElement>(`[aria-label="Select ${name}"]`);
  async function deleteBlock(name: string) {
    await act(async () =>
      container
        .querySelector<HTMLButtonElement>(`[aria-label="Delete ${name}"]`)!
        .click(),
    );
    const confirm = await vi.waitFor(() => {
      const button = document.querySelector<HTMLButtonElement>(
        'dialog .icn-button-danger',
      );
      expect(button?.disabled).toBe(false);
      return button!;
    });
    await act(async () => confirm.click());
    await vi.waitFor(() => expect(document.querySelector('dialog')).toBeNull());
  }

  await renderPanel();
  await vi.waitFor(() => expect(selection('app')).not.toBeNull());
  await act(async () => {
    selection('app')!.click();
    selection('database')!.click();
  });
  expect(diffButton()?.textContent).toBe('Diff & apply selected (2)');
  expect(importButton()).toMatchObject({
    textContent: 'Import selected (2)',
    disabled: false,
  });

  await deleteBlock('network');
  expect(selection('app')).toBeNull();
  expect(selection('database')?.checked).toBe(true);
  expect(diffButton()?.textContent).toBe('Diff & apply selected (1)');
  expect(importButton()).toMatchObject({
    textContent: 'Import selected (1)',
    disabled: false,
  });

  await deleteBlock('database');
  expect(diffButton()?.textContent).toBe('Diff & apply');
  expect(importButton()).toMatchObject({
    textContent: 'Import selected (0)',
    disabled: true,
  });
});

it('confirms deletion from the active saved tab without fetching a preview', async () => {
  await renderPanel('/scopes/12/blocks?saved_filter=7');
  await vi.waitFor(() =>
    expect(
      container.querySelector('[aria-label="Delete filter New blocks"]'),
    ).not.toBeNull(),
  );
  await act(async () =>
    container
      .querySelector<HTMLButtonElement>(
        '[aria-label="Delete filter New blocks"]',
      )
      ?.click(),
  );
  expect(fetchMock).not.toHaveBeenCalledWith(
    '/api/savedfilters/7/delete-preview',
    expect.anything(),
  );
  expect(container.querySelector('[data-testid="location"]')?.textContent).toBe(
    '?saved_filter=7',
  );
  await vi.waitFor(() =>
    expect(
      document.querySelector<HTMLButtonElement>('dialog .icn-button-danger')
        ?.disabled,
    ).toBe(false),
  );
  expect(document.querySelector('dialog h2')?.textContent).toBe(
    'Confirm deleting saved filter',
  );
  expect(document.querySelector('dialog')?.textContent).toContain('New blocks');
  expect(document.querySelector('dialog')?.textContent).not.toContain('Review');
  await act(async () =>
    document
      .querySelector<HTMLButtonElement>('dialog .icn-button-danger')
      ?.click(),
  );
  await vi.waitFor(() =>
    expect(fetchMock).toHaveBeenCalledWith(
      '/api/savedfilters/7',
      expect.objectContaining({ method: 'DELETE' }),
    ),
  );
  await vi.waitFor(() =>
    expect(container.textContent).not.toContain('New blocks'),
  );
});

it('applies repeated URL criteria to the blocks API', async () => {
  await renderPanel(
    '/scopes/12/blocks?block_template__in=5&block_template__in=8&values__region=eu&values__region=us',
  );
  expect(fetchMock).toHaveBeenCalledWith(
    '/api/infras/4/blocks?page=1&size=50&sort=name&scope=12&block_template__in=5&block_template__in=8&values__region=eu&values__region=us',
    expect.anything(),
  );
});

it('switches the block detail dialog between the block, outputs, and changelog', async () => {
  const base = fetchMock.getMockImplementation()!;
  fetchMock.mockImplementation((path: string, init?: RequestInit) =>
    path === '/api/blocks/9'
      ? Promise.resolve(
          response({
            id: 9,
            name: 'vm',
            block_template: { id: 5 },
            outputs: { vm_id: 'i-123' },
          }),
        )
      : base(path, init),
  );
  await renderPanel('/scopes/12/blocks?block=9');
  const tab = (label: string) =>
    [
      ...document.querySelectorAll<HTMLButtonElement>('dialog [role="tab"]'),
    ].find((item) => item.textContent === label);
  await vi.waitFor(() => expect(tab('changelog')).toBeDefined());
  const form = document.querySelector<HTMLFormElement>('dialog form')!;
  expect(tab('block')?.getAttribute('aria-selected')).toBe('true');
  expect(form.hidden).toBe(false);
  expect(
    [...document.querySelectorAll('dialog [role="tab"]')].map(
      (item) => item.textContent,
    ),
  ).toEqual(['block', 'outputs', 'changelog']);

  await act(async () => tab('outputs')!.click());
  expect(form.hidden).toBe(true);
  expect(document.querySelector('#block-outputs-panel')?.textContent).toContain(
    'vm_id: i-123',
  );

  await act(async () => tab('changelog')!.click());
  expect(document.querySelector('#block-outputs-panel')).toBeNull();
  expect(form.hidden).toBe(true);
  await vi.waitFor(() =>
    expect(fetchMock).toHaveBeenCalledWith(
      '/api/scopes/12/auditentries?page=1&size=25&sort=-created_at&object=block%3A9',
      expect.anything(),
    ),
  );
  expect(container.querySelector('[data-testid="location"]')?.textContent).toBe(
    '?block=9',
  );

  await act(async () => tab('block')!.click());
  expect(form.hidden).toBe(false);
  expect(document.querySelector('#block-changelog-panel')).toBeNull();
});
