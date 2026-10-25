/** @vitest-environment jsdom */

import {
  notifyManager,
  QueryClient,
  QueryClientProvider,
} from '@tanstack/react-query';
import { act, type ReactNode } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { MemoryRouter, Route, Routes, useLocation } from 'react-router-dom';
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
import { AuditEntryDetailPage } from './audit-detail-page';
import { AuditEntriesPanel, AuditPage } from './audit-list';
import { BlockChangelog } from './block-changelog';

vi.mock('../../components/structured-editor', () => ({
  StructuredEditor: ({ label, value }: { label: string; value: unknown }) => (
    <pre aria-label={label}>{JSON.stringify(value)}</pre>
  ),
}));

let container: HTMLDivElement;
let root: Root;
let fetchMock: ReturnType<typeof vi.fn>;
let details: Record<number, unknown>;

const listItem = {
  id: 41,
  created_at: '2026-10-01T10:00:00Z',
  action: 'update',
  actor: { id: 3, name: 'alice' },
  object: { entity_type: 'block', id: 9, name: 'vm' },
  context: { entity_type: 'infra_scope', id: 12, name: 'prod' },
};

function Probe() {
  return <output data-testid="location">{useLocation().search}</output>;
}

function response(data: unknown, status = 200) {
  return new Response(JSON.stringify(data), {
    status,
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
  details = {};
  fetchMock = vi.fn((path: string) => {
    const detail = /^\/api\/v1\/auditentries\/(\d+)$/.exec(path);
    if (detail) {
      const entry = details[Number(detail[1])];
      return Promise.resolve(
        entry
          ? response(entry)
          : response({ category: 'not_found', detail: 'missing' }, 404),
      );
    }
    if (
      path.startsWith('/api/v1/auditentries') ||
      path.startsWith('/api/v1/scopes/12/auditentries') ||
      path.startsWith('/api/v1/teams/1/auditentries')
    ) {
      return Promise.resolve(
        response({ items: [listItem], total: 1, last_page: true }),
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

async function render(entry: string, element: ReactNode, superuser = true) {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  client.setQueryData(currentUserQueryKey, {
    id: 1,
    username: 'root',
    is_superuser: superuser,
  });
  await act(async () => {
    root.render(
      <QueryClientProvider client={client}>
        <MemoryRouter initialEntries={[entry]}>
          <Probe />
          <Routes>
            <Route element={element} path="/audit" />
            <Route element={element} path="/scopes/12/changelog" />
            <Route element={<AuditEntryDetailPage />} path="/audit/:entryId" />
          </Routes>
        </MemoryRouter>
      </QueryClientProvider>,
    );
  });
  await act(async () => vi.waitFor(() => expect(client.isFetching()).toBe(0)));
}

function setInput(input: HTMLInputElement, value: string) {
  Object.getOwnPropertyDescriptor(
    HTMLInputElement.prototype,
    'value',
  )?.set?.call(input, value);
  input.dispatchEvent(new Event('input', { bubbles: true }));
}

it('lists entries with links for the superuser', async () => {
  await render('/audit', <AuditPage />);
  expect(fetchMock).toHaveBeenCalledWith(
    '/api/v1/auditentries?page=1&size=50&sort=-created_at',
    expect.anything(),
  );
  await vi.waitFor(() => {
    expect(container.querySelector('a[href="/audit/41"]')?.textContent).toBe(
      '#41',
    );
    expect(
      container.querySelector('a[href="/scopes/12/blocks?block=9"]')
        ?.textContent,
    ).toBe('vm');
    expect(
      container.querySelector('a[href="/admin/users/3"]')?.textContent,
    ).toBe('alice');
  });
});

it('applies popup filters as repeated URL and API params', async () => {
  await render('/audit?page=3&action=execute', <AuditPage />);
  await act(async () => {
    [...container.querySelectorAll<HTMLButtonElement>('button')]
      .find((button) => button.textContent?.includes('Filters'))
      ?.click();
  });
  const dialog = document.querySelector('dialog')!;
  const checkbox = (label: string) =>
    [
      ...dialog.querySelectorAll<HTMLInputElement>('input[type="checkbox"]'),
    ].find((input) => input.parentElement?.textContent === label)!;
  expect(checkbox('Execute').checked).toBe(true);
  await act(async () => checkbox('Create').click());
  await act(async () => checkbox('Delete').click());
  const jobs = [...dialog.querySelectorAll<HTMLInputElement>('input')].find(
    (input) => input.parentElement?.textContent?.startsWith('Job IDs'),
  )!;
  await act(async () => setInput(jobs, '10, 11'));
  await act(async () =>
    dialog.querySelector<HTMLFormElement>('form')?.requestSubmit(),
  );
  await vi.waitFor(() =>
    expect(fetchMock).toHaveBeenCalledWith(
      '/api/v1/auditentries?page=1&size=50&sort=-created_at' +
        '&action=execute&action=create&action=delete&job=10&job=11',
      expect.anything(),
    ),
  );
  const location =
    container.querySelector('[data-testid="location"]')?.textContent ?? '';
  expect(location).not.toContain('page=3');
});

it('clears applied filters from removable chips', async () => {
  await render(
    '/audit?page=3&q=vpc&action=create&action=delete&job=10',
    <AuditPage />,
  );
  const chips = () =>
    [...container.querySelectorAll('[aria-label="Applied filters"] li')].map(
      (item) => item.textContent?.trim(),
    );
  expect(chips()).toEqual([
    'Search: vpc',
    'Action: Create, Delete',
    'Job: #10',
    'Clear all',
  ]);
  await act(async () =>
    container
      .querySelector<HTMLButtonElement>('[aria-label="Remove Action filter"]')
      ?.click(),
  );
  const search = () =>
    container.querySelector('[data-testid="location"]')?.textContent;
  expect(search()).toBe('?q=vpc&job=10');
  await act(async () =>
    [...container.querySelectorAll<HTMLButtonElement>('button')]
      .find((button) => button.textContent?.trim() === 'Clear all')
      ?.click(),
  );
  expect(search()).toBe('');
  expect(container.querySelector('[aria-label="Applied filters"]')).toBeNull();
});

it('restricts the global list to superusers', async () => {
  await render('/audit', <AuditPage />, false);
  expect(container.textContent).toContain(
    'Only superusers can view the full audit log.',
  );
  expect(fetchMock).not.toHaveBeenCalledWith(
    expect.stringContaining('/auditentries'),
    expect.anything(),
  );
});

it('renders update hunks and secret changes', async () => {
  details[41] = {
    ...listItem,
    diff: {
      changes: [
        {
          op: 'replace',
          path: '/block/9/values/region',
          old: 'eu',
          value: 'us',
        },
      ],
      secret_changes: ['/block/9/values/token'],
    },
  };
  await render('/audit/41', <AuditEntryDetailPage />);
  await vi.waitFor(() =>
    expect(container.querySelector('h1')?.textContent).toBe('Updated block vm'),
  );
  expect(container.textContent).toContain('values/region');
  const rows = [...container.querySelectorAll('tr')].map(
    (row) => row.textContent,
  );
  expect(rows).toEqual(['-"eu"', '+"us"']);
  expect(container.textContent).toContain('values/token');
  expect(container.textContent).toContain('value changed (hidden)');
});

it('renders delete snapshots and cascaded deletions', async () => {
  details[42] = {
    ...listItem,
    id: 42,
    action: 'delete',
    object: { entity_type: 'infra_scope', id: 12, name: 'prod' },
    context: { entity_type: 'infra', id: 2, name: 'aws' },
    diff: {
      changes: [
        { op: 'remove', path: '/infra_scope/12', old: { name: 'prod' } },
        {
          op: 'remove',
          path: '/block/9',
          old: { entity_type: 'block', id: 9, name: 'vm' },
        },
      ],
      secret_changes: [],
    },
  };
  await render('/audit/42', <AuditEntryDetailPage />);
  await vi.waitFor(() =>
    expect(container.textContent).toContain('Deleted scope #12'),
  );
  expect(
    [...container.querySelectorAll('tr')].every((row) =>
      row.textContent?.startsWith('-'),
    ),
  ).toBe(true);
  expect(container.textContent).toContain('Also deleted');
  expect(container.textContent).toContain('vm');
  expect(container.querySelector('a[href="/scopes/12/blocks"]')).toBeNull();
  expect(container.textContent).toContain('prod#12');
});

it('lists infra entries through the owner team route narrowed to the infra', async () => {
  await render(
    '/audit?action=update&object_type=block&context_scope=5&context_team=2',
    <AuditEntriesPanel
      backLabel="core changelog"
      source={{ kind: 'infra', id: 3, teamId: 1 }}
    />,
  );
  expect(fetchMock).toHaveBeenCalledWith(
    '/api/v1/teams/1/auditentries?page=1&size=50&sort=-created_at' +
      '&action=update&object_type=block&context_infra=3',
    expect.anything(),
  );
  await vi.waitFor(() => expect(container.querySelector('th')).not.toBeNull());
  const headers = [...container.querySelectorAll('th')].map(
    (header) => header.textContent,
  );
  expect(headers).toContain('Context');
  expect(headers).toContain('Job');
});

it('renders execute arguments instead of a diff', async () => {
  details[43] = {
    ...listItem,
    id: 43,
    action: 'execute',
    object: { entity_type: 'infra_scope', id: 12, name: 'prod' },
    job: { id: 77, workflow: 'apply_planned', arguments: { blocks: [9] } },
  };
  await render('/audit/43', <AuditEntryDetailPage />);
  await vi.waitFor(() =>
    expect(
      container.querySelector('[aria-label="Arguments"]')?.textContent,
    ).toBe('{"blocks":[9]}'),
  );
  expect(container.querySelector('a[href="/jobs/77"]')).not.toBeNull();
  expect(container.textContent).not.toContain('Changes');
});

it('shows API errors on the detail page', async () => {
  await render('/audit/99', <AuditEntryDetailPage />);
  expect(container.textContent).toContain('Audit entry #99');
  await vi.waitFor(() =>
    expect(container.querySelector('[role="alert"]')).not.toBeNull(),
  );
});

it('lists scope entries without context fields and links back from the detail', async () => {
  details[41] = { ...listItem, diff: { changes: [], secret_changes: [] } };
  await render(
    '/scopes/12/changelog?action=update&object_type=block&context_team=2',
    <AuditEntriesPanel
      backLabel="prod changelog"
      source={{ kind: 'scope', id: 12 }}
    />,
  );
  expect(fetchMock).toHaveBeenCalledWith(
    '/api/v1/scopes/12/auditentries?page=1&size=50&sort=-created_at&action=update',
    expect.anything(),
  );
  await vi.waitFor(() =>
    expect(container.querySelector('a[href="/audit/41"]')).not.toBeNull(),
  );
  const headers = [...container.querySelectorAll('th')].map(
    (header) => header.textContent,
  );
  expect(headers).not.toContain('Context');
  expect(headers).toContain('Object');

  await act(async () => {
    [...container.querySelectorAll<HTMLButtonElement>('button')]
      .find((button) => button.textContent?.includes('Filters'))
      ?.click();
  });
  const dialog = document.querySelector('dialog')!;
  expect(dialog.textContent).not.toContain('Object types');
  expect(dialog.textContent).not.toContain('Context');
  expect(dialog.querySelector('#audit-filter-workflows')).not.toBeNull();
  await act(async () =>
    dialog.querySelector<HTMLButtonElement>('.icn-button-secondary')?.click(),
  );

  await act(async () =>
    container.querySelector<HTMLAnchorElement>('a[href="/audit/41"]')!.click(),
  );
  await vi.waitFor(() =>
    expect(
      container.querySelector('nav[aria-label="Breadcrumb"] a')?.textContent,
    ).toBe('prod changelog'),
  );
  expect(
    container
      .querySelector('nav[aria-label="Breadcrumb"] a')
      ?.getAttribute('href'),
  ).toBe('/scopes/12/changelog?action=update&object_type=block&context_team=2');
});

it('shows a block changelog without search or filters, in local state, with inline entry details', async () => {
  details[41] = {
    ...listItem,
    diff: {
      changes: [
        {
          op: 'replace',
          path: '/block/9/values/region',
          old: 'eu',
          value: 'us',
        },
      ],
      secret_changes: [],
    },
  };
  await render(
    '/scopes/12/changelog?page=2',
    <BlockChangelog blockId={9} scopeId={12} />,
  );
  expect(fetchMock).toHaveBeenCalledWith(
    '/api/v1/scopes/12/auditentries?page=1&size=25&sort=-created_at&object=block%3A9',
    expect.anything(),
  );
  await vi.waitFor(() =>
    expect(
      container.querySelector('button[aria-label="Show audit entry #41"]'),
    ).not.toBeNull(),
  );
  expect(
    [...container.querySelectorAll('th')].map((header) => header.textContent),
  ).toEqual(['ID', 'Time', 'Action', 'Actor']);
  expect(container.querySelector('select[aria-label="Page size"]')).toBeNull();

  expect(container.querySelector('input[name="q"]')).toBeNull();
  expect(
    [...container.querySelectorAll('button')].some((button) =>
      button.textContent?.includes('Filters'),
    ),
  ).toBe(false);

  await act(async () =>
    [...container.querySelectorAll<HTMLButtonElement>('th button')]
      .find((button) => button.textContent === 'Time')!
      .click(),
  );
  await vi.waitFor(() =>
    expect(fetchMock).toHaveBeenCalledWith(
      '/api/v1/scopes/12/auditentries?page=1&size=25&sort=created_at&object=block%3A9',
      expect.anything(),
    ),
  );
  expect(container.querySelector('[data-testid="location"]')?.textContent).toBe(
    '?page=2',
  );
  await vi.waitFor(() =>
    expect(
      container.querySelector('button[aria-label="Show audit entry #41"]'),
    ).not.toBeNull(),
  );

  await act(async () =>
    container
      .querySelector<HTMLButtonElement>(
        'button[aria-label="Show audit entry #41"]',
      )!
      .click(),
  );
  await vi.waitFor(() =>
    expect(container.textContent).toContain('values/region'),
  );
  expect(container.querySelector('a[href="/audit/41"]')).toBeNull();
  await act(async () =>
    [...container.querySelectorAll<HTMLButtonElement>('button')]
      .find((button) => button.textContent?.includes('Back to changelog'))!
      .click(),
  );
  expect(container.querySelector('th')).not.toBeNull();
  expect(container.textContent).not.toContain('values/region');
});
