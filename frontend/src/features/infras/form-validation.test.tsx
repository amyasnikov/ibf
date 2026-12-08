/** @vitest-environment jsdom */
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { MemoryRouter, Route, Routes } from 'react-router-dom';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';

import { currentUserQueryKey } from '../../api/auth';
import { InfraScopesPage, InfraSettingsPage } from './infra-pages';
import { InfraProviderTypesPage, ProviderDetailPage } from './provider-pages';
import { BlockTemplateDetailPage } from './template-pages';

const infra = {
  id: 3,
  name: 'core',
  executable: '/usr/bin/terraform',
  type: 'terraform',
  dedup_length: 3,
  team: { id: 1, name: 'ops' },
};
const teamUser = { id: 1, is_superuser: false, teams: [infra.team] };

let container: HTMLDivElement;
let root: Root;
let client: QueryClient;
let fetchMock: ReturnType<typeof vi.fn>;
let patch: (path: string, body: Record<string, unknown>) => Response;

function invalid(field: string, message: string, schemaPath?: string) {
  return Response.json(
    {
      code: 422,
      category: 'validation',
      detail: 'Validation failed',
      extra: {
        field_errors: [
          schemaPath
            ? {
                field_name: field,
                schema_errors: [{ path: schemaPath, message }],
              }
            : { field_name: field, error_message: message },
        ],
      },
    },
    { status: 422 },
  );
}

beforeEach(() => {
  vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true);
  HTMLElement.prototype.scrollIntoView = vi.fn();
  container = document.createElement('div');
  document.body.append(container);
  root = createRoot(container);
  client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  client.setQueryData(currentUserQueryKey, teamUser);
  patch = () => Response.json({ message: 'Saved' });
  fetchMock = vi.fn(async (path: string, init?: RequestInit) => {
    if (init?.method === 'PATCH') {
      return patch(path, JSON.parse(String(init.body)));
    }
    const records: Record<string, unknown> = {
      '/api/infras/3': infra,
      '/api/blocktemplates/5': {
        id: 5,
        name: 'listener',
        infra,
        iac: { data_source: { id: 4, name: 'modules' }, path: '.' },
        form_fields: [],
      },
      '/api/datasources/4': { id: 4, name: 'modules' },
      '/api/providers/5': {
        id: 5,
        name: 'cloud',
        infra,
        provider_type: { id: 2, name: 'cloud' },
        values: {},
      },
      '/api/providertypes/2': {
        id: 2,
        schema: {
          provider: {
            type: 'object',
            properties: { region: { type: 'string' } },
            required: ['region'],
          },
        },
      },
    };
    return Response.json(records[path] ?? { items: [], last_page: true });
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
              path="/infras/:infraId/settings"
              element={<InfraSettingsPage />}
            />
            <Route
              path="/infras/:infraId/scopes"
              element={<InfraScopesPage />}
            />
            <Route
              path="/infras/:infraId/provider-types"
              element={<InfraProviderTypesPage />}
            />
            <Route
              path="/block-templates/:blockTemplateId"
              element={<BlockTemplateDetailPage />}
            />
            <Route
              path="/providers/:providerId"
              element={<ProviderDetailPage />}
            />
          </Routes>
        </MemoryRouter>
      </QueryClientProvider>,
    ),
  );
}

async function click(label: string) {
  const button = () =>
    Array.from(container.querySelectorAll('button')).find(
      (item) => item.textContent?.trim() === label && !item.disabled,
    );
  await vi.waitFor(() => expect(button()).toBeDefined());
  await act(async () => button()!.click());
}

function submittedBody(path: string) {
  const request = fetchMock.mock.calls
    .filter(([url, init]) => url === path && init?.method === 'PATCH')
    .pop();
  expect(request).toBeDefined();
  return JSON.parse(String(request?.[1]?.body));
}

it('keeps an invalid deduplicator length in the form and accepts the corrected length', async () => {
  patch = (_, body) =>
    body.dedup_length === 6
      ? invalid('dedup_length', 'must be between 1 and 5 inclusive')
      : Response.json({ message: 'Saved' });
  await render('/infras/3/settings');
  await click('Edit');

  const length = container.querySelector<HTMLInputElement>(
    'input[name="dedup_length"]',
  )!;
  expect(length.labels?.item(0)?.textContent).toContain('Length');
  length.value = '6';
  await click('Save settings');
  await vi.waitFor(() =>
    expect(container.textContent).toContain(
      'must be between 1 and 5 inclusive',
    ),
  );
  expect(submittedBody('/api/infras/3')).toEqual({ dedup_length: 6 });
  expect(length.value).toBe('6');

  length.value = '5';
  await click('Save settings');
  await vi.waitFor(() =>
    expect(container.textContent).toContain('Settings saved.'),
  );
  expect(submittedBody('/api/infras/3')).toEqual({ dedup_length: 5 });
});

it.each([
  ['scopes', 'Create Scope', '/api/scopes'],
  ['provider-types', 'Create Provider Type', '/api/infras/3/providertypes'],
])('opens the %s form before submitting', async (section, label, endpoint) => {
  const posts = () =>
    fetchMock.mock.calls.filter(
      ([path, init]) => path === endpoint && init?.method === 'POST',
    );
  await render(`/infras/3/${section}`);
  const opening = new MouseEvent('click', { bubbles: true, cancelable: true });
  const action = () =>
    Array.from(container.querySelectorAll('button')).find(
      (item) => item.textContent?.trim() === label && !item.disabled,
    );
  await vi.waitFor(() => expect(action()).toBeDefined());
  await act(async () => {
    action()!.dispatchEvent(opening);
  });
  expect(opening.defaultPrevented).toBe(true);
  expect(posts()).toHaveLength(0);

  await click(label);
  await vi.waitFor(() => expect(posts()).toHaveLength(1));
});

it('submits an incomplete template field and shows the returned schema error', async () => {
  patch = () => invalid('form_fields', 'field name is required', '$[0].name');
  await render('/block-templates/5');
  await click('Edit');
  await click('Add field');
  await click('Save template');

  await vi.waitFor(() =>
    expect(container.textContent).toContain(
      'form_fields $[0].name: field name is required',
    ),
  );
  expect(submittedBody('/api/blocktemplates/5')).toMatchObject({
    form_fields: [{ name: '', mode: 'required', type: 'string' }],
  });
  expect(container.textContent).toContain('Edit block template');
});

it('lets the API report required provider values', async () => {
  patch = () => invalid('values', 'field is required', '$.region');
  await render('/providers/5');
  await click('Edit');
  await click('Save provider');

  await vi.waitFor(() =>
    expect(container.textContent).toContain('field is required'),
  );
  const region = container.querySelector<HTMLInputElement>(
    'input[id$="-region"]',
  )!;
  expect(region.getAttribute('aria-invalid')).toBe('true');
  expect(
    document.getElementById(region.getAttribute('aria-describedby')!)
      ?.textContent,
  ).toBe('field is required');
  expect(container.textContent).not.toContain(
    'Please correct the highlighted details',
  );
  expect(submittedBody('/api/providers/5')).toEqual({ values: {} });
  expect(container.textContent).toContain('Edit provider');
});
