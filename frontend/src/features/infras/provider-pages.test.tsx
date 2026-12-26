/** @vitest-environment jsdom */

import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { MemoryRouter, Route, Routes } from 'react-router-dom';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';

import { currentUserQueryKey } from '../../api/auth';
import {
  InfraProvidersPage,
  InfraProviderTypesPage,
  ProviderDetailPage,
  ProviderTypeDetailPage,
  ProviderTypeProvidersPage,
} from './provider-pages';

vi.mock('../../components/structured-editor', () => ({
  StructuredEditor: ({ value }: { value: unknown }) => (
    <pre>{JSON.stringify(value)}</pre>
  ),
}));

vi.mock('../../components/entity-picker', async (importOriginal) => {
  const actual =
    await importOriginal<typeof import('../../components/entity-picker')>();
  return {
    ...actual,
    EntityPicker: ({
      'aria-label': ariaLabel,
      disabled,
      name,
      onValueChange,
      selectedOption,
      value,
    }: {
      'aria-label'?: string;
      disabled?: boolean;
      name?: string;
      onValueChange: (value: number | undefined) => void;
      selectedOption?: { value: number; label: string };
      value?: number;
    }) => (
      <select
        aria-label={ariaLabel ?? 'Provider type'}
        disabled={disabled}
        name={name}
        onChange={(event) =>
          onValueChange(Number(event.target.value) || undefined)
        }
        value={value ?? selectedOption?.value ?? ''}
      >
        <option value="">Select provider type</option>
        <option value="5">aws</option>
      </select>
    ),
  };
});

const schema = {
  provider: {
    type: 'object',
    required: ['region', 'token'],
    properties: {
      region: { type: 'string' },
      token: { type: 'string', 'x-secret': true },
      endpoint: { type: 'string' },
    },
  },
};
const providerType = {
  id: 5,
  name: 'aws',
  link: 'hashicorp/aws',
  version: '1.2.3',
  provider_count: 2,
  infra: { id: 3, name: 'core' },
  schema,
  default_values: { region: 'eu-central-1' },
  default_value_meta: {
    '/token': { secret: true },
  },
  secret_overrides: [],
};
const provider = {
  id: 8,
  name: 'aws-main',
  infra: { id: 3, name: 'core' },
  provider_type: { id: 5, name: 'aws' },
  effective_values: { region: 'eu-central-1', endpoint: 'local' },
  value_meta: {
    '/region': { source: 'provider_type' },
    '/token': { secret: true, source: 'provider_type' },
  },
};

let root: Root;
let container: HTMLDivElement;
let client: QueryClient;
let fetchMock: ReturnType<typeof vi.fn>;
let providerResponse: Record<string, unknown>;
let providerTypesResponse: Record<string, unknown>;
let providersResponse: Record<string, unknown>;
let syncRules: { provider_type: { id: number; name: string } }[];

beforeEach(() => {
  (
    globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }
  ).IS_REACT_ACT_ENVIRONMENT = true;
  container = document.createElement('div');
  document.body.append(container);
  root = createRoot(container);
  client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  client.setQueryData(currentUserQueryKey, { id: 1, is_superuser: true });
  providerResponse = provider;
  providerTypesResponse = {
    items: [
      providerType,
      { ...providerType, id: 6, name: 'unused', provider_count: 0 },
    ],
    total: 2,
    last_page: true,
  };
  providersResponse = { items: [provider], total: 1, last_page: true };
  syncRules = [];
  fetchMock = vi.fn((input: RequestInfo | URL, init?: RequestInit) => {
    const path = String(input);
    const method = init?.method ?? 'GET';
    if (method === 'PATCH') return Promise.resolve(Response.json({}));
    if (method === 'POST' && path.endsWith('/providers')) {
      return Promise.resolve(
        Response.json(
          { id: 9, name: 'created', infra: { id: 3, name: 'core' } },
          { status: 201 },
        ),
      );
    }
    if (path === '/api/infras/3') {
      return Promise.resolve(
        Response.json({ id: 3, name: 'core', team: { id: 1 } }),
      );
    }
    if (path === '/api/providertypes/5') {
      return Promise.resolve(Response.json(providerType));
    }
    if (path === '/api/providers/8') {
      return Promise.resolve(Response.json(providerResponse));
    }
    if (path === '/api/infras/3/providersync') {
      return Promise.resolve(
        Response.json({ data_source: { id: 4 }, rules: syncRules }),
      );
    }
    if (path.includes('/providertypes')) {
      return Promise.resolve(Response.json(providerTypesResponse));
    }
    if (path.includes('/providers')) {
      return Promise.resolve(Response.json(providersResponse));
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

async function render(path: string) {
  await act(async () =>
    root.render(
      <QueryClientProvider client={client}>
        <MemoryRouter initialEntries={[path]}>
          <Routes>
            <Route
              element={<InfraProviderTypesPage />}
              path="/infras/:infraId/provider-types"
            />
            <Route
              element={<InfraProvidersPage />}
              path="/infras/:infraId/providers"
            />
            <Route
              element={<ProviderTypeDetailPage />}
              path="/provider-types/:providerTypeId"
            />
            <Route
              element={<ProviderTypeProvidersPage />}
              path="/provider-types/:providerTypeId/providers"
            />
            <Route
              element={<ProviderDetailPage />}
              path="/providers/:providerId"
            />
          </Routes>
        </MemoryRouter>
      </QueryClientProvider>,
    ),
  );
}

function button(label: string) {
  return [...container.querySelectorAll('button')].find(
    (item) => item.textContent === label,
  );
}

function syncCheckbox() {
  return container.querySelector<HTMLInputElement>(
    'input[name="managed_by_sync"]',
  )!;
}

function change(selector: string, value: string) {
  const control = container.querySelector<
    HTMLInputElement | HTMLSelectElement | HTMLTextAreaElement
  >(selector)!;
  act(() => {
    Object.getOwnPropertyDescriptor(
      Object.getPrototypeOf(control),
      'value',
    )?.set?.call(control, value);
    control.dispatchEvent(new Event('change', { bubbles: true }));
  });
}

function request(path: string, method: string) {
  return fetchMock.mock.calls.find(
    ([input, init]) =>
      String(input) === path && (init?.method ?? 'GET') === method,
  );
}

it.each(['/infras/3/providers', '/infras/3/provider-types'])(
  'groups %s under the Providers tab',
  async (path) => {
    await render(path);
    await vi.waitFor(() =>
      expect(
        container.querySelector('nav[aria-label="Provider sections"]'),
      ).not.toBeNull(),
    );

    const infraTabs = container.querySelector(
      'nav[aria-label="Infra sections"]',
    )!;
    const providerTabs = container.querySelector(
      'nav[aria-label="Provider sections"]',
    )!;
    expect(
      [...infraTabs.querySelectorAll('a')].map((tab) => tab.textContent),
    ).toEqual([
      'Overview',
      'Scopes',
      'Block Templates',
      'Providers',
      'Settings',
      'Changelog',
    ]);
    expect(
      [...providerTabs.querySelectorAll('a')].map((tab) => tab.textContent),
    ).toEqual(['Providers', 'Provider Types', 'Sync']);
    expect(
      infraTabs
        .querySelector('a[href="/infras/3/providers"]')
        ?.className.includes('border-blue-600'),
    ).toBe(true);
    expect(
      providerTabs
        .querySelector(`a[href="${path}"]`)
        ?.getAttribute('aria-current'),
    ).toBe('page');
  },
);

it('opens provider type creation from the prerequisite on an empty default providers list', async () => {
  providerTypesResponse = { items: [], total: 0, last_page: true };
  providersResponse = { items: [], total: 0, last_page: true };
  await render('/infras/3/providers');

  const action = () =>
    container.querySelector<HTMLAnchorElement>(
      'a[href="/infras/3/provider-types?create=true"]',
    );
  await vi.waitFor(() => expect(action()).not.toBeNull());
  expect(
    container.querySelector('section[aria-label="Prerequisites"]')?.textContent,
  ).toContain('Create a provider type before creating a provider.');
  expect(container.textContent).not.toContain('No providers found');

  await act(async () => action()?.click());
  await vi.waitFor(() =>
    expect(
      container.querySelector('#create-provider-type-form'),
    ).not.toBeNull(),
  );
});

it('does not show the provider type prerequisite when providers exist', async () => {
  providerTypesResponse = { items: [], total: 0, last_page: true };
  await render('/infras/3/providers');

  await vi.waitFor(() => expect(container.textContent).toContain('aws-main'));
  expect(
    container.querySelector('section[aria-label="Prerequisites"]'),
  ).toBeNull();
});

it.each([
  ['/infras/3/providers', false],
  ['/infras/3/providers?q=missing', true],
])(
  'shows the ordinary empty state at %s when provider types exist or filters apply',
  async (path, emptyTypes) => {
    providersResponse = { items: [], total: 0, last_page: true };
    if (emptyTypes) {
      providerTypesResponse = { items: [], total: 0, last_page: true };
    }
    await render(path);

    await vi.waitFor(() =>
      expect(container.textContent).toContain('No providers found'),
    );
    expect(
      container.querySelector('section[aria-label="Prerequisites"]'),
    ).toBeNull();
  },
);

it('disables the prerequisite action for users outside the infra owner team', async () => {
  client.setQueryData(currentUserQueryKey, {
    id: 1,
    is_superuser: false,
    teams: [{ id: 2 }],
  });
  providerTypesResponse = { items: [], total: 0, last_page: true };
  providersResponse = { items: [], total: 0, last_page: true };
  await render('/infras/3/providers');

  await vi.waitFor(() =>
    expect(
      container.querySelector('section[aria-label="Prerequisites"]'),
    ).not.toBeNull(),
  );
  const action = button('Create Provider Type');
  expect(action?.disabled).toBe(true);
  expect(action?.title).toBe('Only the infra owner can create provider types.');
});

it('keeps default values out of provider type creation', async () => {
  await render('/infras/3/provider-types');
  await vi.waitFor(() =>
    expect(button('Create Provider Type')?.disabled).toBe(false),
  );
  await act(async () => button('Create Provider Type')?.click());

  expect(container.textContent).toContain('Create provider type');
  expect(container.textContent).not.toContain('Default values');
});

it('replaces provider type detail cards with the edit form until canceled', async () => {
  await render('/provider-types/5');
  await vi.waitFor(() => expect(button('Edit')?.disabled).toBe(false));
  const panelTitles = () =>
    [...container.querySelectorAll('main h2')].map(
      (heading) => heading.textContent,
    );
  const detailTitles = ['Summary', 'Default values', 'Schema inspector'];
  expect(panelTitles()).toEqual(detailTitles);

  await act(async () => button('Edit')?.click());
  expect(panelTitles()).toEqual(['Edit provider type']);
  expect(container.querySelector('#default-values-heading')?.textContent).toBe(
    'Default values',
  );

  await act(async () => button('Cancel edit')?.click());
  expect(panelTitles()).toEqual(detailTitles);
});

it('lists the current provider type from a counted tab with no type filter', async () => {
  await render('/provider-types/5');
  await vi.waitFor(() => expect(button('Edit')?.disabled).toBe(false));
  expect(button('Create Provider')).toBeUndefined();

  const tabs = [
    ...container.querySelectorAll<HTMLAnchorElement>(
      'nav[aria-label="Provider Type sections"] a',
    ),
  ];
  expect(tabs.map((tab) => tab.getAttribute('aria-label'))).toEqual([
    'Provider Type',
    'Providers (2)',
    'Changelog',
  ]);
  const providersTab = tabs[1];
  expect(providersTab.getAttribute('href')).toBe('/provider-types/5/providers');
  expect(
    providersTab.querySelector('span[aria-hidden="true"]')?.textContent,
  ).toBe('2');

  await act(async () => providersTab.click());

  await vi.waitFor(() => expect(container.textContent).toContain('aws-main'));
  expect(
    request(
      '/api/infras/3/providers?page=1&size=50&sort=name&provider_type=5',
      'GET',
    ),
  ).toBeDefined();
  expect(
    container.querySelector('select[aria-label="Filter by provider type"]'),
  ).toBeNull();
  expect(
    container
      .querySelector('a[aria-label="Providers (2)"]')
      ?.getAttribute('aria-current'),
  ).toBe('page');
  const headers = [...container.querySelectorAll('th')].map(
    (heading) => heading.textContent,
  );
  expect(headers).toEqual(['Name', 'Provider type', 'Managed by', 'Updated']);

  change('input[name="q"]', 'main');
  await act(async () => button('Search')?.click());
  await vi.waitFor(() =>
    expect(
      request(
        '/api/infras/3/providers?page=1&size=50&q=main&sort=name&provider_type=5',
        'GET',
      ),
    ).toBeDefined(),
  );
});

it.each([
  ['/provider-types/5/providers', 'header button'],
  ['/infras/3/provider-types', 'row button'],
])(
  'creates a provider from %s with the %s and a fixed type',
  async (path, action) => {
    await render(path);
    const createButton = () =>
      action === 'row button'
        ? container.querySelector<HTMLButtonElement>(
            'button[aria-label="Create provider for aws"]',
          )
        : button('Create Provider');
    await vi.waitFor(() => expect(createButton()?.disabled).toBe(false));
    await act(async () => createButton()?.click());

    if (action === 'row button') {
      const headers = [...container.querySelectorAll('th')].map(
        (heading) => heading.textContent,
      );
      expect(headers).toContain('Actions');
      expect(headers).not.toContain('Active job');
      expect(document.activeElement).toBe(
        container.querySelector('#create-provider-form input[name="name"]'),
      );
    }

    const typePicker = container.querySelector<HTMLSelectElement>(
      'select[name="provider_type"]',
    );
    expect(typePicker?.value).toBe('5');
    expect(typePicker?.disabled).toBe(true);
    change('input[name="name"]', 'created-by-type');
    await vi.waitFor(() =>
      expect(container.querySelector('input[id$="-region"]')).not.toBeNull(),
    );
    change('input[id$="-region"]', 'eu-west-1');
    const submitLabel =
      action === 'row button' ? 'Create provider' : 'Create Provider';
    await vi.waitFor(() => expect(button(submitLabel)?.disabled).toBe(false));
    await act(async () => button(submitLabel)?.click());

    await vi.waitFor(() =>
      expect(request('/api/infras/3/providers', 'POST')).toBeDefined(),
    );
    const body = JSON.parse(
      String(request('/api/infras/3/providers', 'POST')?.[1]?.body),
    );
    expect(body).toEqual({
      name: 'created-by-type',
      provider_type: 5,
      values: { region: 'eu-west-1' },
    });
  },
);

it('shows only configured defaults on the provider type detail page', async () => {
  fetchMock.mockImplementationOnce(() =>
    Promise.resolve(
      Response.json({
        ...providerType,
        schema: {
          provider: {
            ...schema.provider,
            properties: {
              ...schema.provider.properties,
              enabled: { type: 'boolean' },
              retries: { type: 'integer' },
              alias: { type: 'string' },
              password: { type: 'string', 'x-secret': true },
            },
          },
        },
        default_values: {
          ...providerType.default_values,
          enabled: false,
          retries: 0,
          alias: '',
        },
      }),
    ),
  );
  await render('/provider-types/5');
  await vi.waitFor(() => expect(button('Edit')?.disabled).toBe(false));

  expect(container.querySelector('[title="endpoint"]')).toBeNull();
  expect(container.querySelector('[title="password"]')).toBeNull();
  expect(container.textContent).not.toContain('Not set');
  expect(container.querySelector('[title="token"] + p')?.textContent).toBe(
    'Defined',
  );
  expect(container.querySelector('[title="enabled"] + p')?.textContent).toBe(
    'False',
  );
  expect(container.querySelector('[title="retries"] + p')?.textContent).toBe(
    '0',
  );
  expect(container.querySelector('[title="alias"] + p')?.textContent).toBe(
    '""',
  );
});

it.each(['Save', 'Save changes'])(
  'saves provider type defaults via %s without starting schema sync',
  async (label) => {
    await render('/provider-types/5');
    await vi.waitFor(() => expect(button('Edit')?.disabled).toBe(false));
    expect(button(label)).toBeUndefined();
    await act(async () => button('Edit')?.click());
    await vi.waitFor(() =>
      expect(container.querySelector('input[id$="-region"]')).not.toBeNull(),
    );
    change('input[id$="-region"]', 'us-east-1');
    expect(button(label)?.disabled).toBe(false);
    await act(async () => button(label)?.click());

    await vi.waitFor(() =>
      expect(request('/api/providertypes/5', 'PATCH')).toBeDefined(),
    );
    const body = JSON.parse(
      String(request('/api/providertypes/5', 'PATCH')?.[1]?.body),
    );
    expect(body.default_values).toEqual({ region: 'us-east-1' });
    expect(
      fetchMock.mock.calls.some(([path]) =>
        String(path).includes('schemasync'),
      ),
    ).toBe(false);
  },
);

it('allows correcting the version when no schema has synchronized', async () => {
  fetchMock.mockImplementationOnce(() =>
    Promise.resolve(Response.json({ ...providerType, schema: undefined })),
  );
  await render('/provider-types/5');
  await vi.waitFor(() => expect(button('Edit')?.disabled).toBe(false));
  await act(async () => button('Edit')?.click());
  expect(container.textContent).toContain(
    'Synchronize the provider schema before editing default values.',
  );
  expect(button('Save changes')?.disabled).toBe(false);
  change('input[name="version"]', '1.2.4');
  await act(async () => button('Save changes')?.click());
  await vi.waitFor(() =>
    expect(request('/api/providertypes/5', 'PATCH')).toBeDefined(),
  );
  const body = JSON.parse(
    String(request('/api/providertypes/5', 'PATCH')?.[1]?.body),
  );
  expect(body).toEqual({ version: '1.2.4', secret_overrides: [] });
});

it.each(['Save', 'Save provider'])(
  'shows effective provider values and submits only local overrides via %s',
  async (label) => {
    await render('/providers/8');
    await vi.waitFor(() => expect(container.textContent).toContain('local'));
    expect(container.textContent).toContain('Provider type');
    expect(container.textContent).toContain('Defined');
    await vi.waitFor(() => expect(button('Edit')?.disabled).toBe(false));
    expect(button(label)).toBeUndefined();

    await act(async () => button('Edit')?.click());
    await vi.waitFor(() => expect(button(label)?.disabled).toBe(false));
    await act(async () => button(label)?.click());

    await vi.waitFor(() =>
      expect(request('/api/providers/8', 'PATCH')).toBeDefined(),
    );
    const body = JSON.parse(
      String(request('/api/providers/8', 'PATCH')?.[1]?.body),
    );
    expect(body).toEqual({ values: { endpoint: 'local' } });
  },
);

it('links positive provider counts to filtered providers and leaves zero unlinked', async () => {
  await render('/infras/3/provider-types');
  await vi.waitFor(() =>
    expect(
      container.querySelector('a[href="/infras/3/providers?provider_type=5"]'),
    ).not.toBeNull(),
  );
  const countLink = container.querySelector<HTMLAnchorElement>(
    'a[href="/infras/3/providers?provider_type=5"]',
  );
  expect(countLink?.textContent).toBe('2');
  const unusedRow = [...container.querySelectorAll('tr')].find((row) =>
    row.textContent?.includes('unused'),
  );
  expect(unusedRow?.textContent).toContain('0');
  expect(unusedRow?.querySelector('a[href*="provider_type=6"]')).toBeNull();

  await act(async () => countLink?.click());
  await vi.waitFor(() =>
    expect(
      request(
        '/api/infras/3/providers?page=1&size=50&sort=name&provider_type=5',
        'GET',
      ),
    ).toBeDefined(),
  );
  expect(
    container.querySelector<HTMLSelectElement>(
      'select[aria-label="Filter by provider type"]',
    )?.value,
  ).toBe('5');
});

it('filters providers by provider type and resets pagination', async () => {
  await render('/infras/3/providers?page=2');
  await vi.waitFor(() =>
    expect(
      container.querySelector('select[aria-label="Filter by provider type"]'),
    ).not.toBeNull(),
  );

  change('select[aria-label="Filter by provider type"]', '5');
  await vi.waitFor(() =>
    expect(
      request(
        '/api/infras/3/providers?page=1&size=50&sort=name&provider_type=5',
        'GET',
      ),
    ).toBeDefined(),
  );

  change('select[aria-label="Filter by provider type"]', '');
  await vi.waitFor(() =>
    expect(
      request('/api/infras/3/providers?page=1&size=50&sort=name', 'GET'),
    ).toBeDefined(),
  );
});

it('creates a provider with explicit overrides but no inherited values', async () => {
  await render('/infras/3/providers');
  await vi.waitFor(() =>
    expect(button('Create Provider')?.disabled).toBe(false),
  );
  await act(async () => button('Create Provider')?.click());
  change('input[name="name"]', 'created');
  change('select[name="provider_type"]', '5');
  await vi.waitFor(() =>
    expect(container.querySelector('input[id$="-region"]')).not.toBeNull(),
  );
  change('input[id$="-region"]', 'us-west-2');
  await act(async () => button('Create Provider')?.click());

  await vi.waitFor(() =>
    expect(request('/api/infras/3/providers', 'POST')).toBeDefined(),
  );
  const body = JSON.parse(
    String(request('/api/infras/3/providers', 'POST')?.[1]?.body),
  );
  expect(body.values).toEqual({ region: 'us-west-2' });
});

it('keeps a managed provider under sync when its values are edited', async () => {
  providerResponse = { ...provider, managed_by_sync: true };
  await render('/providers/8');
  await vi.waitFor(() => expect(button('Edit')?.disabled).toBe(false));
  expect(container.textContent).toContain('Provider sync');
  expect(button('Release from sync')).toBeUndefined();

  await act(async () => button('Edit')?.click());
  expect(syncCheckbox().checked).toBe(true);
  expect(container.textContent).toContain(
    'Keep this provider synced with an external source (see rules).',
  );
  const rulesLink = container.querySelector<HTMLAnchorElement>(
    'a[href="/infras/3/provider-sync"]',
  );
  expect(rulesLink?.textContent).toBe('rules');
  expect(rulesLink?.target).toBe('_blank');
  await vi.waitFor(() => expect(button('Save provider')?.disabled).toBe(false));
  await act(async () => button('Save provider')?.click());

  await vi.waitFor(() =>
    expect(request('/api/providers/8', 'PATCH')).toBeDefined(),
  );
  expect(
    JSON.parse(String(request('/api/providers/8', 'PATCH')?.[1]?.body)),
  ).toEqual({ values: { endpoint: 'local' } });
});

it('releases a managed provider from sync by clearing the checkbox', async () => {
  providerResponse = { ...provider, managed_by_sync: true };
  await render('/providers/8');
  await vi.waitFor(() => expect(button('Edit')?.disabled).toBe(false));
  await act(async () => button('Edit')?.click());
  await act(async () => syncCheckbox().click());
  await vi.waitFor(() => expect(button('Save provider')?.disabled).toBe(false));
  await act(async () => button('Save provider')?.click());

  await vi.waitFor(() =>
    expect(request('/api/providers/8', 'PATCH')).toBeDefined(),
  );
  expect(
    JSON.parse(String(request('/api/providers/8', 'PATCH')?.[1]?.body)),
  ).toEqual({ values: { endpoint: 'local' }, managed_by_sync: false });
  expect(request('/api/infras/3/providersync', 'GET')).toBeUndefined();
});

it('hands a manual provider to sync only when its type has a rule', async () => {
  await render('/providers/8');
  await vi.waitFor(() => expect(button('Edit')?.disabled).toBe(false));
  expect(button('Manage by sync')).toBeUndefined();
  expect(request('/api/infras/3/providersync', 'GET')).toBeUndefined();

  await act(async () => button('Edit')?.click());
  expect(syncCheckbox().checked).toBe(false);
  await vi.waitFor(() =>
    expect(request('/api/infras/3/providersync', 'GET')).toBeDefined(),
  );
  await vi.waitFor(() =>
    expect(syncCheckbox().title).toBe('No sync rule for this provider type.'),
  );
  expect(syncCheckbox().disabled).toBe(true);

  syncRules = [{ provider_type: { id: 5, name: 'aws' } }];
  await act(async () => {
    await client.invalidateQueries({
      queryKey: ['infras', 3, 'provider-sync'],
    });
  });
  await vi.waitFor(() => expect(syncCheckbox().disabled).toBe(false));
  await act(async () => syncCheckbox().click());
  await vi.waitFor(() => expect(button('Save provider')?.disabled).toBe(false));
  await act(async () => button('Save provider')?.click());

  await vi.waitFor(() =>
    expect(request('/api/providers/8', 'PATCH')).toBeDefined(),
  );
  expect(
    JSON.parse(String(request('/api/providers/8', 'PATCH')?.[1]?.body)),
  ).toEqual({ values: { endpoint: 'local' }, managed_by_sync: true });
});
