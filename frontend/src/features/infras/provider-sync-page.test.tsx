/** @vitest-environment jsdom */

import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { MemoryRouter, Route, Routes } from 'react-router-dom';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';

import { currentUserQueryKey } from '../../api/auth';
import { InfraProviderSyncPage } from './provider-sync-page';

vi.mock('../../components/entity-picker', async (importOriginal) => {
  const actual =
    await importOriginal<typeof import('../../components/entity-picker')>();
  const React = await vi.importActual<typeof import('react')>('react');
  type Option = { value: number; label: string };
  return {
    ...actual,
    // Loads the first page of options, like the real picker does on open.
    EntityPicker: ({
      id,
      name,
      loadOptions,
      onValueChange,
      selectedOption,
      value,
    }: {
      id?: string;
      name?: string;
      loadOptions?: (
        query: string,
        page: number,
        signal: AbortSignal,
      ) => Promise<{ options: Option[] }>;
      onValueChange: (value: number | undefined) => void;
      selectedOption?: Option;
      value?: number;
    }) => {
      const [options, setOptions] = React.useState<Option[]>(
        selectedOption ? [selectedOption] : [],
      );
      React.useEffect(() => {
        void loadOptions?.('', 1, new AbortController().signal).then((page) =>
          setOptions((current) => [
            ...current.filter(
              (option) =>
                !page.options.some((item) => item.value === option.value),
            ),
            ...page.options,
          ]),
        );
      }, [loadOptions]);
      return (
        <select
          id={id}
          name={name}
          onChange={(event) =>
            onValueChange(Number(event.target.value) || undefined)
          }
          value={value ?? ''}
        >
          <option value="">None</option>
          {options.map((option) => (
            <option key={option.value} value={option.value}>
              {option.label}
            </option>
          ))}
        </select>
      );
    },
  };
});

const files = [
  { id: 1, path: 'inventory/k8s.json' },
  { id: 2, path: 'aws.json' },
];

const awsRule = {
  provider_type: { id: 5, name: 'aws' },
  enabled: true,
  file: 'aws.json',
  name_path: '/name',
  fields: [{ field_name: 'region', path: '/region' }],
};
const dnsRule = {
  provider_type: { id: 6, name: 'dns' },
  enabled: false,
  file: 'dns.json',
  name_path: '/id',
  fields: [],
};
const syncJob = {
  id: 50,
  workflow: 'provider_sync',
  status: 'partially_completed',
  output: {
    provider_types: [
      {
        provider_type: { id: 5, name: 'aws' },
        created: 2,
        updated: 1,
        unchanged: 4,
        deleted: 3,
        conflicts: ['hand-made'],
        retained: [
          {
            provider: { id: 9, name: 'aws-old' },
            blockers: [
              { entity: 'infra_scope', items: [{ id: 2, name: 'prod' }] },
            ],
          },
        ],
      },
    ],
  },
};

let root: Root;
let container: HTMLDivElement;
let client: QueryClient;
let fetchMock: ReturnType<typeof vi.fn>;
let patchResponse: () => Response;

beforeEach(() => {
  (
    globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }
  ).IS_REACT_ACT_ENVIRONMENT = true;
  container = document.createElement('div');
  document.body.append(container);
  root = createRoot(container);
  client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  client.setQueryData(currentUserQueryKey, { id: 1, is_superuser: true });
  patchResponse = () => Response.json({ message: 'updated' });
  fetchMock = vi.fn((input: RequestInfo | URL, init?: RequestInit) => {
    const path = String(input);
    const method = init?.method ?? 'GET';
    if (path === '/api/infras/3/providersync') {
      if (method === 'PATCH') return Promise.resolve(patchResponse());
      if (method === 'POST') return Promise.resolve(Response.json(syncJob));
      return Promise.resolve(
        Response.json({
          data_source: { id: 4, name: 'inventory' },
          rules: [awsRule, dnsRule],
          locked_by_job: null,
        }),
      );
    }
    if (path === '/api/jobs/50') {
      return Promise.resolve(Response.json(syncJob));
    }
    if (path === '/api/infras/3') {
      return Promise.resolve(
        Response.json({ id: 3, name: 'core', team: { id: 1 } }),
      );
    }
    if (path.startsWith('/api/infras/3/providertypes')) {
      return Promise.resolve(
        Response.json({
          items: [
            { id: 5, name: 'aws' },
            { id: 6, name: 'dns' },
            { id: 7, name: 'k8s' },
          ],
          total: 3,
          last_page: true,
        }),
      );
    }
    if (path === '/api/providertypes/7') {
      return Promise.resolve(
        Response.json({
          id: 7,
          name: 'k8s',
          schema: {
            provider: {
              type: 'object',
              required: ['host', 'token'],
              properties: { host: {}, token: {}, insecure: {} },
            },
          },
          default_values: { token: 'x' },
        }),
      );
    }
    if (path.startsWith('/api/datasources/4/files')) {
      const exact = new URL(path, 'http://ibf.test').searchParams.get('path');
      return Promise.resolve(
        Response.json({
          items: exact ? files.filter((file) => file.path === exact) : files,
          last_page: true,
        }),
      );
    }
    return Promise.resolve(Response.json({ items: [], total: 0 }));
  });
  vi.stubGlobal('fetch', fetchMock);
});

afterEach(async () => {
  await act(async () => root.unmount());
  client.clear();
  container.remove();
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

async function render() {
  await act(async () =>
    root.render(
      <QueryClientProvider client={client}>
        <MemoryRouter initialEntries={['/infras/3/provider-sync']}>
          <Routes>
            <Route
              element={<InfraProviderSyncPage />}
              path="/infras/:infraId/provider-sync"
            />
          </Routes>
        </MemoryRouter>
      </QueryClientProvider>,
    ),
  );
}

function button(label: string) {
  return [...container.querySelectorAll('button')].find(
    (item) =>
      item.textContent === label || item.getAttribute('aria-label') === label,
  );
}

function change(selector: string, value: string) {
  const control = container.querySelector<HTMLInputElement | HTMLSelectElement>(
    selector,
  )!;
  act(() => {
    Object.getOwnPropertyDescriptor(
      Object.getPrototypeOf(control),
      'value',
    )?.set?.call(control, value);
    control.dispatchEvent(new Event('change', { bubbles: true }));
  });
}

function requests(method: string) {
  return fetchMock.mock.calls.filter(
    ([input, init]) =>
      String(input) === '/api/infras/3/providersync' &&
      (init?.method ?? 'GET') === method,
  );
}

function body(method: string, index = 0) {
  return JSON.parse(String(requests(method)[index]?.[1]?.body));
}

async function loaded() {
  await render();
  await vi.waitFor(() => expect(container.textContent).toContain('k8s'));
}

it('restricts provider sync to the infra owner team', async () => {
  client.setQueryData(currentUserQueryKey, {
    id: 1,
    is_superuser: false,
    teams: [{ id: 2 }],
  });
  await render();
  await vi.waitFor(() =>
    expect(container.textContent).toContain('Provider sync is restricted'),
  );
  expect(requests('GET')).toHaveLength(0);
  const tab = container.querySelector(
    'nav[aria-label="Provider sections"] [aria-disabled="true"]',
  );
  expect(tab?.textContent).toBe('Sync');
});

it('lists every provider type with its rule state', async () => {
  await loaded();
  expect(
    container
      .querySelector(
        'nav[aria-label="Provider sections"] a[href="/infras/3/provider-sync"]',
      )
      ?.getAttribute('aria-current'),
  ).toBe('page');
  const rows = [...container.querySelectorAll('tbody tr')].map((row) =>
    [...row.querySelectorAll('td')].slice(0, 5).map((cell) => cell.textContent),
  );
  expect(rows).toEqual([
    ['aws', 'Enabled', 'aws.json', '/name', '1'],
    ['dns', 'Disabled', 'dns.json', '/id', '0'],
    ['k8s', 'Not configured', '—', '—', '—'],
  ]);
  expect(container.textContent).toContain('inventory');
  expect(button('Sync providers of dns')?.disabled).toBe(true);
  expect(button('Remove sync rule of k8s')?.disabled).toBe(true);
});

it('configures a new rule and resends the other rules unchanged', async () => {
  await loaded();
  await act(async () => button('Configure sync rule for k8s')?.click());
  await vi.waitFor(() =>
    expect(container.textContent).toContain('Configure sync rule for k8s'),
  );
  expect(container.textContent).not.toContain(
    'Required fields without a provider-type default',
  );
  expect(container.querySelector('input[name="file"]')).toBeNull();
  const fileOptions = () =>
    [
      ...container.querySelectorAll<HTMLOptionElement>(
        'select[name="file"] option',
      ),
    ].map((option) => option.textContent);
  await vi.waitFor(() =>
    expect(fileOptions()).toEqual(['None', 'inventory/k8s.json', 'aws.json']),
  );

  change('select[name="file"]', '1');
  await act(async () => button('Save rule')?.click());

  await vi.waitFor(() => expect(requests('PATCH')).toHaveLength(1));
  expect(body('PATCH')).toEqual({
    rules: [
      { ...awsRule, provider_type: 5 },
      { ...dnsRule, provider_type: 6 },
      {
        provider_type: 7,
        enabled: true,
        file: 'inventory/k8s.json',
        name_path: '/name',
        fields: [{ field_name: 'host', path: '/host' }],
      },
    ],
  });
  await vi.waitFor(() => expect(button('Save rule')).toBeUndefined());
});

it('selects the saved file of an existing rule in the picker', async () => {
  await loaded();
  await act(async () => button('Edit sync rule of aws')?.click());
  await vi.waitFor(() =>
    expect(
      container.querySelector<HTMLSelectElement>('select[name="file"]')?.value,
    ).toBe('2'),
  );
  expect(
    fetchMock.mock.calls.some(
      ([input]) =>
        String(input) ===
        '/api/datasources/4/files?page=1&size=1&sort=path&path=aws.json',
    ),
  ).toBe(true);
  expect(container.textContent).not.toContain('is not in the inventory source');

  change('select[name="file"]', '1');
  await act(async () => button('Save rule')?.click());
  await vi.waitFor(() => expect(requests('PATCH')).toHaveLength(1));
  expect(body('PATCH').rules[0].file).toBe('inventory/k8s.json');
});

it('keeps a saved file missing from the source until another is picked', async () => {
  await loaded();
  await act(async () => button('Edit sync rule of dns')?.click());
  await vi.waitFor(() =>
    expect(container.textContent).toContain(
      'The saved file dns.json is not in the inventory source.',
    ),
  );
  expect(
    container.querySelector<HTMLSelectElement>('select[name="file"]')?.value,
  ).toBe('');

  await act(async () => button('Save rule')?.click());
  await vi.waitFor(() => expect(requests('PATCH')).toHaveLength(1));
  expect(body('PATCH').rules[1].file).toBe('dns.json');
});

it('shows rule validation errors beside their fields', async () => {
  patchResponse = () =>
    Response.json(
      {
        category: 'validation',
        detail: 'Provider sync rule is invalid',
        extra: {
          field_errors: [
            {
              field_name: 'fields[0].path',
              error_message: 'must be a non-root JSON Pointer',
            },
          ],
          general_errors: [],
        },
      },
      { status: 400 },
    );
  await loaded();
  await act(async () => button('Edit sync rule of aws')?.click());
  await vi.waitFor(() =>
    expect(
      container.querySelector('input[id$="-field-0-path"]'),
    ).not.toBeNull(),
  );
  expect(container.textContent).toContain('Provider schema is unavailable');
  change('input[id$="-field-0-path"]', 'region');
  await act(async () => button('Save rule')?.click());

  await vi.waitFor(() =>
    expect(container.textContent).toContain('must be a non-root JSON Pointer'),
  );
  expect(
    container
      .querySelector('input[id$="-field-0-path"]')
      ?.getAttribute('aria-invalid'),
  ).toBe('true');
  expect(body('PATCH').rules[0].fields).toEqual([
    { field_name: 'region', path: 'region' },
  ]);
  expect(button('Save rule')).toBeDefined();
});

it('removes a rule after confirmation', async () => {
  vi.spyOn(window, 'confirm').mockReturnValue(true);
  await loaded();
  await act(async () => button('Remove sync rule of aws')?.click());

  await vi.waitFor(() => expect(requests('PATCH')).toHaveLength(1));
  expect(body('PATCH')).toEqual({ rules: [{ ...dnsRule, provider_type: 6 }] });
});

it('clears the inventory source', async () => {
  await loaded();
  await act(async () => button('Edit')?.click());
  change('#provider-sync-source', '');
  await act(async () => button('Save source')?.click());

  await vi.waitFor(() => expect(requests('PATCH')).toHaveLength(1));
  expect(body('PATCH')).toEqual({ data_source: null });
});

it('syncs all or one provider type and shows the results', async () => {
  await loaded();
  await act(async () => button('Sync providers')?.click());

  await vi.waitFor(() => expect(requests('POST')).toHaveLength(1));
  expect(body('POST')).toEqual({});
  await vi.waitFor(() =>
    expect(container.textContent).toContain('Sync results'),
  );
  expect(container.textContent).toContain('Needs attention');
  expect(
    container.querySelector('a[href="/infras/3/providers?q=hand-made"]')
      ?.textContent,
  ).toBe('hand-made');
  expect(container.querySelector('a[href="/providers/9"]')?.textContent).toBe(
    'aws-old',
  );
  expect(
    container.querySelector('a[href="/scopes/2/blocks"]')?.textContent,
  ).toBe('prod');

  await vi.waitFor(() =>
    expect(button('Sync providers of aws')?.disabled).toBe(false),
  );
  await act(async () => button('Sync providers of aws')?.click());
  await vi.waitFor(() => expect(requests('POST')).toHaveLength(2));
  expect(body('POST', 1)).toEqual({ provider_type_ids: [5] });
});
