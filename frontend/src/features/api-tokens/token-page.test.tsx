/** @vitest-environment jsdom */
import { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import {
  QueryClient,
  QueryClientProvider,
  notifyManager,
} from '@tanstack/react-query';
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
import { currentUserQueryKey } from '../../api/auth';
import { AppShell } from '../../app/app-shell';
import { ApiTokensPage } from './token-page';

// Picker mechanics have their own tests; exercise token owner selection with a native select.
vi.mock('../../components/entity-picker', () => ({
  ENTITY_PICKER_PAGE_SIZE: 10,
  toEntityPage: vi.fn(),
  EntityPicker: ({
    value,
    onValueChange,
  }: {
    value?: number;
    onValueChange: (value?: number) => void;
  }) => (
    <select
      aria-label="User"
      value={value ?? ''}
      onChange={(event) =>
        onValueChange(Number(event.target.value) || undefined)
      }
    >
      <option value="">None</option>
      <option value="1">alice</option>
      <option value="2">bob</option>
    </select>
  ),
}));
let root: Root;
let container: HTMLDivElement;
let client: QueryClient;
let fetchMock: ReturnType<typeof vi.fn>;
const id = '9223372036854775807';
const raw = `{"id":${id},"name":"integration","allow_write":true,"allow_workflows":false,"allow_apply":true,"user":{"id":1,"name":"alice"},"expires_at":null,"created_at":"2026-10-06T12:00:00Z"}`;
const secret = `ibf_${id}.secret`;
function Probe() {
  return <output>{useLocation().search}</output>;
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
  client = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
  fetchMock = vi.fn((path: string, init?: RequestInit) => {
    if (path.includes('delete-preview'))
      throw new Error('Unexpected preview request');
    if (init?.method === 'DELETE')
      return Promise.resolve(new Response(null, { status: 204 }));
    if (init?.method === 'POST')
      return Promise.resolve(
        new Response(raw.slice(0, -1) + `,"token":"${secret}"}`, {
          status: 201,
        }),
      );
    if (path.startsWith('/api/users/'))
      return Promise.resolve(new Response('{"id":1,"username":"alice"}'));
    return Promise.resolve(
      new Response(
        path.includes(`/apitokens/${id}`)
          ? raw
          : `{"items":[${raw}],"total":1,"last_page":true}`,
      ),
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
async function render(admin = false, superuser = false, search = '') {
  const user = { id: 1, username: 'alice', is_superuser: superuser };
  client.setQueryData(currentUserQueryKey, user);
  await act(async () =>
    root.render(
      <QueryClientProvider client={client}>
        <MemoryRouter
          initialEntries={[
            `${admin ? '/admin/api-tokens' : '/api-tokens'}${search}`,
          ]}
        >
          <AppShell user={user}>
            <ApiTokensPage admin={admin} />
            <Probe />
          </AppShell>
        </MemoryRouter>
      </QueryClientProvider>,
    ),
  );
  await settle();
}
async function settle() {
  await act(async () => {
    await new Promise((resolve) => setTimeout(resolve, 25));
  });
}
function button(label: string) {
  const found = Array.from(document.querySelectorAll('button')).find(
    (item) =>
      item.textContent?.trim() === label ||
      item.getAttribute('aria-label') === label,
  );
  expect(found, label).toBeTruthy();
  return found!;
}
async function click(label: string) {
  await act(async () => button(label).click());
  await settle();
}
function input(selector: string, value: string) {
  const element = document.querySelector<HTMLInputElement>(selector)!;
  Object.getOwnPropertyDescriptor(
    HTMLInputElement.prototype,
    'value',
  )!.set!.call(element, value);
  element.dispatchEvent(new Event('input', { bubbles: true }));
}
async function submit(selector: string) {
  await act(async () =>
    document
      .querySelector(selector)!
      .dispatchEvent(new Event('submit', { bubbles: true, cancelable: true })),
  );
  await settle();
}

it('enforces personal ownership for superusers and views/deletes exact IDs without previews', async () => {
  await render(false, true, '?mine=false&user=2');
  expect(fetchMock.mock.calls[0][0]).toContain('mine=true');
  expect(fetchMock.mock.calls[0][0]).not.toContain('user=2');
  expect(container.querySelector('th')?.textContent).toBe('Name');
  expect(container.querySelector('table')?.textContent).not.toContain(id);
  await click('integration');
  expect(document.body.textContent).toContain('API token details');
  const permissionsLabel = Array.from(document.querySelectorAll('dt')).find(
    (item) => item.textContent === 'Permissions',
  );
  expect(permissionsLabel?.nextElementSibling?.textContent).toBe('WriteApply');
  expect(document.body.textContent).not.toContain(secret);
  await click('Close');
  await click('Delete integration');
  expect(
    fetchMock.mock.calls.some(([, init]) => init?.method === 'DELETE'),
  ).toBe(false);
  await click('Delete');
  expect(
    fetchMock.mock.calls.some(
      ([path, init]) =>
        path === `/api/apitokens/${id}` && init?.method === 'DELETE',
    ),
  ).toBe(true);
  expect(
    fetchMock.mock.calls.some(([path]) => path.includes('delete-preview')),
  ).toBe(false);
});

it.each([
  [false, [false, false, false], 'Read only'],
  [true, [false, false, false], 'Read only'],
  [false, [true, false, true], 'WriteApply'],
  [true, [false, true, false], 'Workflows'],
  [true, [true, true, true], 'WriteWorkflowsApply'],
])(
  'shows permissions with admin=%s, grants=%j',
  async (admin, [write, workflows, apply], expected) => {
    const token = raw.replace(
      '"allow_write":true,"allow_workflows":false,"allow_apply":true',
      `"allow_write":${write},"allow_workflows":${workflows},"allow_apply":${apply}`,
    );
    fetchMock.mockImplementation(() =>
      Promise.resolve(
        new Response(`{"items":[${token}],"total":1,"last_page":true}`),
      ),
    );
    await render(admin, admin);
    const headers = Array.from(container.querySelectorAll('th'));
    const index = headers.findIndex(
      (item) => item.textContent === 'Permissions',
    );
    expect(index).toBeGreaterThan(-1);
    expect(container.querySelectorAll('tbody tr td')[index]?.textContent).toBe(
      expected,
    );
  },
);

it('hides admin token navigation and blocks direct access for ordinary users', async () => {
  await render(true);
  expect(container.textContent).toContain('Only superusers');
  expect(container.querySelector('a[href="/admin/api-tokens"]')).toBeNull();
  expect(container.querySelector('a[href="/api-tokens"]')).not.toBeNull();
  expect(fetchMock).not.toHaveBeenCalled();
});

it('keeps search, exact-name filters, sort, and page size in the URL', async () => {
  await render(true, true, '?page=3&user=2');
  expect(
    container.querySelector('table a[href="/admin/users/1"]')?.textContent,
  ).toBe('alice');
  expect(fetchMock.mock.calls[0][0]).not.toContain('mine=');
  await act(async () => input('input[name="q"]', 'prod'));
  await submit('form');
  expect(container.querySelector('output')?.textContent).toContain('q=prod');
  expect(container.querySelector('output')?.textContent).toContain('page=1');
  await click('Filters');
  await act(async () => input('dialog input', 'exact'));
  await click('Apply');
  expect(container.querySelector('output')?.textContent).toContain(
    'name=exact',
  );
  await click('Name');
  expect(container.querySelector('output')?.textContent).toContain('sort=name');
  await act(async () => {
    const select = document.querySelector<HTMLSelectElement>(
      '[aria-label="Page size"]',
    )!;
    select.value = '25';
    select.dispatchEvent(new Event('change', { bubbles: true }));
  });
  await settle();
  expect(container.querySelector('output')?.textContent).toContain('size=25');
});

const grantNames = ['allow_write', 'allow_workflows', 'allow_apply'] as const;

it.each([
  [false, [] as string[]],
  [false, ['allow_workflows']],
  [true, ['allow_write', 'allow_apply']],
  [true, [...grantNames]],
])(
  'creates with admin=%s, grants=%j and clears the one-time credential',
  async (admin, granted) => {
    const copy = vi.fn().mockResolvedValue(undefined);
    Object.defineProperty(navigator, 'clipboard', {
      configurable: true,
      value: { writeText: copy },
    });
    await render(admin, admin);
    await click('Create API token');
    await act(async () => {
      input('input[name="name"]', 'new token');
      for (const grant of grantNames) {
        const checkbox = document.querySelector<HTMLInputElement>(
          `input[name="${grant}"]`,
        )!;
        expect(checkbox.checked).toBe(false);
        if (granted.includes(grant)) checkbox.click();
      }
      if (admin) {
        const picker = document.querySelector<HTMLSelectElement>(
          '[aria-label="User"]',
        )!;
        picker.value = '2';
        picker.dispatchEvent(new Event('change', { bubbles: true }));
      }
    });
    await submit('dialog form');
    const [, request] = fetchMock.mock.calls.find(
      ([, init]) => init?.method === 'POST',
    )!;
    expect(JSON.parse(request.body)).toEqual({
      name: 'new token',
      expires_at: null,
      allow_write: granted.includes('allow_write'),
      allow_workflows: granted.includes('allow_workflows'),
      allow_apply: granted.includes('allow_apply'),
      ...(admin ? { user_id: 2 } : {}),
    });
    expect(
      document.querySelector<HTMLInputElement>('dialog input')?.value,
    ).toBe(secret);
    expect(
      JSON.stringify(
        client
          .getMutationCache()
          .getAll()
          .map((item) => item.state.data),
      ),
    ).not.toContain(secret);
    expect(
      JSON.stringify(
        client
          .getQueryCache()
          .getAll()
          .map((item) => item.state.data),
      ),
    ).not.toContain(secret);
    await click('Copy');
    expect(copy).toHaveBeenCalledWith(secret);
    await click('Done');
    await click('Create API token');
    expect(document.body.textContent).not.toContain('Save this token now');
    for (const grant of grantNames) {
      expect(
        document.querySelector<HTMLInputElement>(`input[name="${grant}"]`)
          ?.checked,
      ).toBe(false);
    }
    expect(
      document.querySelector<HTMLInputElement>('input[name="name"]')?.value,
    ).toBe('');
  },
);

it.each([false, true])(
  'filters tokens by permissions with admin=%s',
  async (admin) => {
    await render(admin, admin, '?page=3&allow_apply=true');
    expect(fetchMock.mock.calls[0][0]).toContain('allow_apply=true');
    expect(fetchMock.mock.calls[0][0]).not.toContain('allow_write=');
    const select = (grant: string) =>
      document.querySelector<HTMLSelectElement>(
        `dialog select[name="${grant}"]`,
      )!;
    await click('Filters');
    expect(select('allow_apply').value).toBe('true');
    expect(select('allow_write').value).toBe('');
    await act(async () => {
      select('allow_write').value = 'false';
      select('allow_write').dispatchEvent(
        new Event('change', { bubbles: true }),
      );
    });
    await click('Apply');
    const search = container.querySelector('output')?.textContent;
    expect(search).toContain('allow_write=false');
    expect(search).toContain('allow_apply=true');
    expect(search).not.toContain('allow_workflows=');
    expect(search).toContain('page=1');
    expect(fetchMock.mock.calls.at(-1)?.[0]).toContain('allow_write=false');
    await click('Filters');
    expect(select('allow_write').value).toBe('false');
    await click('Clear');
    expect(container.querySelector('output')?.textContent).not.toContain(
      'allow_',
    );
    expect(fetchMock.mock.calls.at(-1)?.[0]).not.toContain('allow_');
  },
);

it('renders empty and API-error states and retries the list', async () => {
  fetchMock.mockImplementation(() =>
    Promise.resolve(new Response('{"items":[],"total":0,"last_page":true}')),
  );
  await render();
  expect(container.textContent).toContain('No API tokens');
  fetchMock.mockImplementation(() =>
    Promise.resolve(
      new Response('{"category":"authorization","detail":"Access denied"}', {
        status: 403,
      }),
    ),
  );
  await act(async () => {
    await client.invalidateQueries({ queryKey: ['api-tokens'] });
  });
  await settle();
  expect(container.textContent).toContain('Access denied');
});

it('expires after the selected local date and shows field validation errors', async () => {
  await render();
  await click('Create API token');
  fetchMock.mockImplementation((_path: string, init?: RequestInit) =>
    Promise.resolve(
      new Response(
        init?.method === 'POST'
          ? '{"category":"validation","detail":"Invalid token","extra":{"field_errors":[{"field_name":"name","error_message":"Name rejected"}]}}'
          : raw,
        { status: init?.method === 'POST' ? 400 : 200 },
      ),
    ),
  );
  await act(async () => {
    input('input[name="name"]', 'bad');
    button('Choose expiration date').click();
  });
  await click('Next month');
  const now = new Date();
  const selected = new Date(now.getFullYear(), now.getMonth() + 1, 2);
  await click(
    new Intl.DateTimeFormat('en-US', {
      year: 'numeric',
      month: 'long',
      day: 'numeric',
    }).format(selected),
  );
  await submit('dialog form');
  const [, request] = fetchMock.mock.calls.find(
    ([, init]) => init?.method === 'POST',
  )!;
  expect(JSON.parse(request.body).expires_at).toBe(
    new Date(selected.getFullYear(), selected.getMonth(), 3).toISOString(),
  );
  expect(document.body.textContent).toContain('Name rejected');
});
