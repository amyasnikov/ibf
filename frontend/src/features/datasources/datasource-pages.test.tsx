/** @vitest-environment jsdom */

import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { MemoryRouter, Route, Routes } from 'react-router-dom';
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
import { DataSourceCreatePage } from './datasource-create-page';
import { DataSourceSettingsPage } from './datasource-settings-page';
import { DataSourceFilesPage, DataSourceListPage } from './datasource-pages';

const { trackMock } = vi.hoisted(() => ({ trackMock: vi.fn() }));

vi.mock('../jobs', () => ({
  JobProgress: () => null,
  useTrackedJob: () => ({
    cancel: vi.fn(),
    cancelPending: false,
    isActive: false,
    track: trackMock,
  }),
}));

vi.mock('../../components/entity-picker', async (importOriginal) => {
  const actual =
    await importOriginal<typeof import('../../components/entity-picker')>();
  return {
    ...actual,
    EntityPicker: ({
      id,
      name,
      onValueChange,
      options = [],
    }: {
      id?: string;
      name?: string;
      onValueChange?: (value: number | undefined) => void;
      options?: { value: number; label: string }[];
    }) => (
      <select
        id={id}
        name={name}
        onChange={(event) =>
          onValueChange?.(Number(event.target.value) || undefined)
        }
      >
        <option value="">Select a team</option>
        {options.map((option) => (
          <option key={option.value} value={option.value}>
            {option.label}
          </option>
        ))}
      </select>
    ),
  };
});

let root: Root;
let container: HTMLDivElement;
let client: QueryClient;
let fetchMock: ReturnType<typeof vi.fn>;
let sources: Record<string, unknown>[];
let sourceDetail: Record<string, unknown>;
let patchResponder: ((body: Record<string, unknown>) => Response) | undefined;

const restTypeValues = {
  base_url: 'https://api.example.com',
  max_parallel: 5,
  headers: [{ name: 'Authorization', secret: true }],
  endpoints: [
    { path: '/devices', file: 'devices.json', jq: '.results' },
    { path: '/sites', file: 'sites.json' },
  ],
};

beforeAll(() => {
  HTMLDialogElement.prototype.showModal = function () {
    this.setAttribute('open', '');
  };
  HTMLDialogElement.prototype.close = function () {
    this.removeAttribute('open');
  };
});

afterAll(() => {
  (
    globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }
  ).IS_REACT_ACT_ENVIRONMENT = false;
});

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
    teams: [{ id: 1, name: 'OPS' }],
  });
  sources = [];
  patchResponder = undefined;
  sourceDetail = {
    id: 7,
    name: 'netbox',
    type: 'rest',
    syncable: true,
    team: { id: 1, name: 'OPS' },
    type_values: restTypeValues,
  };
  trackMock.mockReset();
  fetchMock = vi.fn((input: RequestInfo | URL, init?: RequestInit) => {
    const path = String(input);
    const method = init?.method ?? 'GET';
    if (method === 'POST' && path === '/api/teams/1/datasources') {
      return Promise.resolve(
        Response.json({ id: 7, name: 'netbox' }, { status: 201 }),
      );
    }
    if (method === 'PATCH' && path === '/api/datasources/7') {
      const body = JSON.parse(String(init?.body));
      return Promise.resolve(
        patchResponder ? patchResponder(body) : Response.json({}),
      );
    }
    if (method === 'POST' && path === '/api/datasources/7/sync') {
      return Promise.resolve(
        Response.json({
          id: 10,
          status: 'pending',
          workflow: 'datasource_sync',
        }),
      );
    }
    if (path.startsWith('/api/teams/1/datasources')) {
      return Promise.resolve(
        Response.json({
          items: sources,
          total: sources.length,
          last_page: true,
        }),
      );
    }
    if (path.startsWith('/api/datasources/7/files')) {
      return Promise.resolve(
        Response.json({
          items: [{ id: 5, path: 'devices.json', checksum: 'abc' }],
          total: 1,
          last_page: true,
        }),
      );
    }
    if (path === '/api/datasources/7') {
      return Promise.resolve(Response.json(sourceDetail));
    }
    return Promise.resolve(
      Response.json({ detail: 'Not found' }, { status: 404 }),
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

async function render(path: string, state?: unknown) {
  await act(async () =>
    root.render(
      <QueryClientProvider client={client}>
        <MemoryRouter
          initialEntries={[{ pathname: path, state: state ?? null }]}
        >
          <Routes>
            <Route element={<DataSourceListPage />} path="/datasources" />
            <Route element={<DataSourceCreatePage />} path="/datasources/new" />
            <Route
              element={<DataSourceFilesPage />}
              path="/datasources/:dataSourceId/files"
            />
            <Route
              element={<DataSourceSettingsPage />}
              path="/datasources/:dataSourceId/settings"
            />
          </Routes>
        </MemoryRouter>
      </QueryClientProvider>,
    ),
  );
}

function button(label: string): HTMLButtonElement {
  const found = [...document.querySelectorAll('button')].find(
    (item) => item.textContent?.trim() === label,
  );
  if (!found) throw new Error(`Button not found: ${label}`);
  return found;
}

function optionalButton(label: string): HTMLButtonElement | undefined {
  return [...document.querySelectorAll('button')].find(
    (item) => item.textContent?.trim() === label,
  );
}

function input(selector: string): HTMLInputElement {
  const found = document.querySelector<HTMLInputElement>(selector);
  if (!found) throw new Error(`Input not found: ${selector}`);
  return found;
}

function tabLabels(): string[] {
  return Array.from(
    document.querySelectorAll('nav[aria-label="Data source sections"] > *'),
  ).map((item) => item.textContent ?? '');
}

function change(control: Element | null | undefined, value: string) {
  if (!control) throw new Error('Control not found.');
  act(() => {
    Object.getOwnPropertyDescriptor(
      Object.getPrototypeOf(control),
      'value',
    )?.set?.call(control, value);
    control.dispatchEvent(new Event('change', { bubbles: true }));
  });
}

function request(method: string, path: string) {
  return fetchMock.mock.calls.find(
    ([input, init]) =>
      String(input) === path && (init?.method ?? 'GET') === method,
  );
}

function requestBody(method: string, path: string) {
  const call = request(method, path);
  expect(call).toBeDefined();
  return JSON.parse(String(call?.[1]?.body));
}

it('creates a REST source on the inline create page without a modal', async () => {
  await render('/datasources');
  await vi.waitFor(() =>
    expect(document.body.textContent).toContain('No data sources'),
  );
  const createLink = document.querySelector<HTMLAnchorElement>(
    'a[href="/datasources/new"]',
  );
  expect(createLink).not.toBeNull();
  await act(async () => createLink!.click());
  await vi.waitFor(() =>
    expect(document.querySelector('h1')?.textContent).toBe(
      'Create data source',
    ),
  );
  expect(document.querySelector('dialog')).toBeNull();

  change(document.querySelector('select[name="team"]'), '1');
  change(document.querySelector('select[name="type"]'), 'rest');
  change(document.querySelector('input[name="name"]'), 'netbox');
  change(
    document.querySelector('input[type="url"]'),
    'https://api.example.com',
  );

  await act(async () => button('Add header').click());
  change(
    document.querySelector('input[placeholder="Authorization"]'),
    'Authorization',
  );
  const header = document
    .querySelector('input[placeholder="Authorization"]')
    ?.closest('fieldset');
  change(header?.querySelectorAll('input')[1], 'Token secret');
  await act(async () =>
    (
      header?.querySelector('input[type="checkbox"]') as HTMLInputElement
    ).click(),
  );

  await act(async () => button('Add endpoint').click());
  change(
    document.querySelector('input[placeholder="/api/devices?limit=100"]'),
    '/devices?limit=100',
  );
  change(
    document.querySelector('input[placeholder="netbox/devices.json"]'),
    'devices.json',
  );
  change(document.querySelector('input[placeholder=".results"]'), '.results');
  const pagination = [...document.querySelectorAll('label')]
    .find((label) => label.textContent === 'Paginate responses')
    ?.querySelector('input');
  await act(async () => (pagination as HTMLInputElement).click());
  change(document.querySelector('input[placeholder="page"]'), 'page');

  await act(async () => button('Create data source').click());
  await vi.waitFor(() =>
    expect(request('POST', '/api/teams/1/datasources')).toBeDefined(),
  );
  expect(requestBody('POST', '/api/teams/1/datasources')).toEqual({
    name: 'netbox',
    type: 'rest',
    type_values: {
      base_url: 'https://api.example.com',
      max_parallel: 5,
      headers: [{ name: 'Authorization', secret: true, value: 'Token secret' }],
      endpoints: [
        {
          path: '/devices?limit=100',
          file: 'devices.json',
          jq: '.results',
          pagination: { query_param: 'page', start_from: 1, increment_by: 1 },
        },
      ],
    },
  });
  await vi.waitFor(() =>
    expect(document.body.textContent).toContain(
      'Synchronized files are read-only here.',
    ),
  );
  expect(document.querySelector('dialog[open]')).toBeNull();
});

it('marks required create fields with stars and leaves optional ones unstarred', async () => {
  await render('/datasources/new');
  await vi.waitFor(() => expect(input('input[name="name"]')).toBeDefined());

  function labelBox(caption: string) {
    const found = [...document.querySelectorAll('form label')].find(
      (label) =>
        label
          .querySelector('.icn-label')
          ?.textContent?.replace(/\s+/g, ' ')
          .trim() === caption,
    );
    if (!found) throw new Error(`Label not found: ${caption}`);
    return found;
  }

  for (const caption of ['Name *', 'Owning team *', 'Type *']) {
    expect(
      labelBox(caption).querySelector('span[aria-hidden="true"]')?.textContent,
    ).toBe(' *');
  }

  change(document.querySelector('select[name="type"]'), 'git');
  for (const caption of [
    'Repository URL *',
    'Branch *',
    'Include patterns *',
  ]) {
    expect(
      labelBox(caption).querySelector('span[aria-hidden="true"]'),
    ).not.toBeNull();
  }
  for (const caption of ['Username', 'Password']) {
    expect(
      labelBox(caption).querySelector('span[aria-hidden="true"]'),
    ).toBeNull();
  }
});

it('displays current settings in read mode and edits endpoints without resending an untouched secret', async () => {
  await render('/datasources/7/settings');
  await vi.waitFor(() =>
    expect(document.querySelector('input[name="name"]')).not.toBeNull(),
  );

  expect(tabLabels()).toEqual(['Files', 'Settings', 'Changelog']);
  expect(
    document.querySelector(
      'nav[aria-label="Data source sections"] a[aria-current="page"]',
    )?.textContent,
  ).toBe('Settings');
  expect(document.querySelector('dialog')).toBeNull();
  expect(input('input[name="name"]').disabled).toBe(true);
  expect(input('input[name="name"]').value).toBe('netbox');
  expect(input('input[type="url"]').disabled).toBe(true);
  expect(input('input[type="url"]').value).toBe('https://api.example.com');
  expect(optionalButton('Add endpoint')).toBeUndefined();
  expect(optionalButton('Remove endpoint 2')).toBeUndefined();

  await act(async () => button('Edit').click());
  expect(input('input[name="name"]').disabled).toBe(false);
  expect(input('input[type="password"]').value).toBe('');
  expect(input('input[type="password"]').placeholder).toBe(
    'Leave blank to keep current value',
  );

  await act(async () =>
    document
      .querySelector<HTMLButtonElement>('[aria-label="Remove endpoint 2"]')
      ?.click(),
  );
  await act(async () => button('Save settings').click());

  await vi.waitFor(() =>
    expect(request('PATCH', '/api/datasources/7')).toBeDefined(),
  );
  const body = requestBody('PATCH', '/api/datasources/7');
  expect(body.name).toBeUndefined();
  expect(body.type_values.headers[0]).toEqual({
    name: 'Authorization',
    secret: true,
  });
  expect(body.type_values.endpoints).toEqual([
    { path: '/devices', file: 'devices.json', jq: '.results' },
  ]);
  await vi.waitFor(() =>
    expect(input('input[name="name"]').disabled).toBe(true),
  );
  expect(document.body.textContent).toContain('Settings saved.');
});

it('opens inline edit from the list row without a modal', async () => {
  sources = [
    {
      id: 7,
      name: 'netbox',
      type: 'rest',
      syncable: true,
      team: { id: 1, name: 'OPS' },
    },
  ];
  await render('/datasources');
  await vi.waitFor(() =>
    expect(document.querySelector('[aria-label="Edit netbox"]')).not.toBeNull(),
  );
  await act(async () =>
    document
      .querySelector<HTMLButtonElement>('[aria-label="Edit netbox"]')
      ?.click(),
  );
  await vi.waitFor(() =>
    expect(input('input[name="name"]').disabled).toBe(false),
  );
  expect(document.querySelector('dialog')).toBeNull();
});

it('exits edit mode without a PATCH when nothing changed and reverts on Cancel', async () => {
  await render('/datasources/7/settings');
  await vi.waitFor(() =>
    expect(document.querySelector('input[name="name"]')).not.toBeNull(),
  );
  await act(async () => button('Edit').click());
  change(input('input[name="name"]'), 'draft-name');
  await act(async () => button('Cancel').click());
  expect(input('input[name="name"]').value).toBe('netbox');
  expect(input('input[name="name"]').disabled).toBe(true);

  await act(async () => button('Edit').click());
  await act(async () => button('Save settings').click());
  await vi.waitFor(() => expect(optionalButton('Edit')).toBeDefined());
  expect(request('PATCH', '/api/datasources/7')).toBeUndefined();
});

it('attaches REST validation errors inline and resets values on Cancel', async () => {
  sourceDetail = {
    ...sourceDetail,
    type_values: {
      ...restTypeValues,
      endpoints: [
        {
          path: '/devices',
          file: 'devices.json',
          pagination: { query_param: 'page', start_from: 1, increment_by: 1 },
        },
      ],
    },
  };
  patchResponder = () =>
    Response.json(
      {
        code: 422,
        category: 'validation',
        detail: 'Data Source validation failed.',
        extra: {
          field_errors: [
            {
              field_name: 'type_values.endpoints[0].pagination.query_param',
              error_message: 'is required',
            },
          ],
        },
      },
      { status: 422 },
    );
  await render('/datasources/7/settings');
  await vi.waitFor(() =>
    expect(document.querySelector('input[placeholder="page"]')).not.toBeNull(),
  );
  await act(async () => button('Edit').click());
  change(input('input[placeholder="page"]'), '');
  await act(async () => button('Save settings').click());

  await vi.waitFor(() =>
    expect(
      input('input[placeholder="page"]').getAttribute('aria-invalid'),
    ).toBe('true'),
  );
  const queryParam = input('input[placeholder="page"]');
  const describedBy = queryParam.getAttribute('aria-describedby');
  expect(describedBy).toBeTruthy();
  expect(document.getElementById(describedBy!)?.textContent).toBe(
    'is required',
  );
  expect(queryParam.disabled).toBe(false);

  await act(async () => button('Cancel').click());
  expect(input('input[placeholder="page"]').value).toBe('page');
  expect(input('input[placeholder="page"]').disabled).toBe(true);
});

it('keeps local source tabs as Files and Changelog and edits local name on the settings route', async () => {
  sourceDetail = {
    id: 7,
    name: 'local-vars',
    type: 'local',
    syncable: false,
    team: { id: 1, name: 'OPS' },
    type_values: {},
  };
  await render('/datasources/7/settings');
  await vi.waitFor(() =>
    expect(document.querySelector('input[name="name"]')).not.toBeNull(),
  );
  expect(tabLabels()).toEqual(['Files', 'Changelog']);

  await act(async () => button('Edit').click());
  change(input('input[name="name"]'), 'renamed-vars');
  await act(async () => button('Save settings').click());
  await vi.waitFor(() =>
    expect(request('PATCH', '/api/datasources/7')).toBeDefined(),
  );
  expect(requestBody('PATCH', '/api/datasources/7')).toEqual({
    name: 'renamed-vars',
  });
});

it('shows settings read-only to users outside the owning team', async () => {
  client.setQueryData(currentUserQueryKey, {
    id: 2,
    is_superuser: false,
    teams: [{ id: 9, name: 'OTHER' }],
  });
  await render('/datasources/7/settings');
  await vi.waitFor(() =>
    expect(document.querySelector('input[name="name"]')).not.toBeNull(),
  );
  expect(tabLabels()).toEqual(['Files', 'Settings', 'Changelog']);
  expect(input('input[name="name"]').disabled).toBe(true);
  expect(button('Edit').disabled).toBe(true);
  expect(button('Edit').title).toBe(
    'Only the owning team can change this data source.',
  );
});

it('syncs REST sources and keeps fetched files read-only', async () => {
  await render('/datasources/7/files');
  await vi.waitFor(() =>
    expect(document.body.textContent).toContain(
      'Synchronized files are read-only here.',
    ),
  );
  expect(document.body.textContent).toContain('REST data source');
  expect(tabLabels()).toEqual(['Files', 'Settings', 'Changelog']);
  expect(button('Create file').disabled).toBe(true);
  expect(
    document.querySelector<HTMLButtonElement>(
      '[aria-label="Delete devices.json"]',
    )?.disabled,
  ).toBe(true);

  await act(async () => button('Sync').click());
  await vi.waitFor(() =>
    expect(request('POST', '/api/datasources/7/sync')).toBeDefined(),
  );
  expect(trackMock).toHaveBeenCalledWith({
    id: 10,
    status: 'pending',
    workflow: 'datasource_sync',
  });
});
