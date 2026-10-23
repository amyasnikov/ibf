/** @vitest-environment jsdom */
import { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { MemoryRouter, Route, Routes } from 'react-router-dom';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';

import { currentUserQueryKey } from '../../api/auth';
import { TeamChangelogPage, TeamDetailPage, TeamsPage } from './team-pages';

let root: Root;
let container: HTMLDivElement;
let client: QueryClient;
let fetchMock: ReturnType<typeof vi.fn>;
let allowCreateInfra: boolean;

beforeEach(() => {
  (
    globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }
  ).IS_REACT_ACT_ENVIRONMENT = true;
  HTMLDialogElement.prototype.showModal = function () {
    this.setAttribute('open', '');
  };
  HTMLDialogElement.prototype.close = function () {
    this.removeAttribute('open');
  };
  container = document.createElement('div');
  document.body.append(container);
  root = createRoot(container);
  client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  client.setQueryData(currentUserQueryKey, { id: 1, is_superuser: true });
  allowCreateInfra = true;
  fetchMock = vi.fn((path: string, init?: RequestInit) => {
    const team = {
      id: 8,
      short_name: 'OPS',
      full_name: 'Operations',
      allow_create_infra: allowCreateInfra,
    };
    if (init?.method === 'PATCH') {
      allowCreateInfra = JSON.parse(String(init.body)).allow_create_infra;
      return Promise.resolve(Response.json({ message: 'Updated' }));
    }
    if (init?.method === 'POST') return Promise.resolve(Response.json({}));
    if (path.includes('/auditentries')) {
      return Promise.resolve(Response.json({ items: [], total: 0 }));
    }
    if (path.endsWith('/members')) return Promise.resolve(Response.json([]));
    return Promise.resolve(
      Response.json(path === '/api/v1/teams/8' ? team : { items: [team] }),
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
            <Route path="/admin/teams" element={<TeamsPage />} />
            <Route path="/admin/teams/:teamId" element={<TeamDetailPage />} />
            <Route
              path="/admin/teams/:teamId/changelog"
              element={<TeamChangelogPage />}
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

function button(text: string) {
  return Array.from(document.querySelectorAll('button')).find(
    (item) => item.textContent?.trim() === text,
  )!;
}

function checkbox() {
  const input = document.querySelector<HTMLInputElement>(
    'input[type="checkbox"]',
  )!;
  expect(input.closest('label')?.textContent).toContain('Allow creating infra');
  return input;
}

it('defaults new teams to disallowed and submits the checked permission', async () => {
  await render('/admin/teams');
  await act(async () => button('Create team').click());
  expect(checkbox().checked).toBe(false);
  await act(async () => checkbox().click());
  await act(async () =>
    document
      .querySelector('dialog form')!
      .dispatchEvent(new Event('submit', { bubbles: true, cancelable: true })),
  );
  const request = fetchMock.mock.calls.find(
    ([, init]) => init?.method === 'POST',
  )!;
  expect(JSON.parse(request[1].body).allow_create_infra).toBe(true);
});

it('loads the current permission and sends only the changed flag when unchecked', async () => {
  await render('/admin/teams/8');
  expect(container.textContent).toContain('Allow creating infraYes');
  await act(async () => button('Edit').click());
  expect(checkbox().checked).toBe(true);
  await act(async () => checkbox().click());
  await act(async () => button('Save').click());
  const request = fetchMock.mock.calls.find(
    ([, init]) => init?.method === 'PATCH',
  )!;
  expect(JSON.parse(request[1].body)).toEqual({ allow_create_infra: false });
});

it.each([
  ['/admin/teams', 'Create team', 'POST'],
  ['/admin/teams/8', 'Edit', 'PATCH'],
])(
  'leaves short-name validation to the API on %s',
  async (path, action, method) => {
    await render(path);
    await act(async () => button(action).click());
    const input = Array.from(document.querySelectorAll('input')).find(
      (item) => item.closest('label')?.textContent?.trim() === 'Short name',
    )!;
    expect(input.required).toBe(false);
    expect(input.hasAttribute('pattern')).toBe(false);
    expect(input.hasAttribute('maxlength')).toBe(false);
    const shortName = ' mixed-name_123 ';
    await act(async () => {
      Object.getOwnPropertyDescriptor(
        HTMLInputElement.prototype,
        'value',
      )!.set!.call(input, shortName);
      input.dispatchEvent(new Event('input', { bubbles: true }));
    });
    await act(async () =>
      input.form!.dispatchEvent(
        new Event('submit', { bubbles: true, cancelable: true }),
      ),
    );
    const request = fetchMock.mock.calls.find(
      ([, init]) => init?.method === method,
    )!;
    expect(JSON.parse(request[1].body).short_name).toBe(shortName);
  },
);

it.each([
  ['/admin/teams', 'Create team', 'POST'],
  ['/admin/teams/8', 'Edit', 'PATCH'],
])(
  'shows API errors beside the invalid team field on %s',
  async (path, action, method) => {
    await render(path);
    await act(async () => button(action).click());
    const inputs = Array.from(
      document.querySelectorAll<HTMLInputElement>('form input'),
    );
    const shortName = inputs.find(
      (input) => input.closest('label')?.textContent?.trim() === 'Short name',
    )!;
    const fullName = inputs.find(
      (input) => input.closest('label')?.textContent?.trim() === 'Full name',
    )!;
    await act(async () => {
      Object.getOwnPropertyDescriptor(
        HTMLInputElement.prototype,
        'value',
      )!.set!.call(shortName, ' invalid ');
      shortName.dispatchEvent(new Event('input', { bubbles: true }));
    });
    fetchMock.mockImplementation(() =>
      Promise.resolve(
        Response.json(
          {
            category: 'validation',
            detail: 'Team validation failed',
            extra: {
              field_errors: [
                {
                  field_name: 'short_name',
                  error_message: 'Must start with a letter',
                },
              ],
            },
          },
          { status: 400 },
        ),
      ),
    );
    await act(async () =>
      shortName.form!.dispatchEvent(
        new Event('submit', { bubbles: true, cancelable: true }),
      ),
    );
    await act(async () => {
      await new Promise((resolve) => setTimeout(resolve, 25));
    });
    expect(
      fetchMock.mock.calls.some(([, init]) => init?.method === method),
    ).toBe(true);
    expect(shortName.getAttribute('aria-invalid')).toBe('true');
    expect(fullName.getAttribute('aria-invalid')).toBe('false');
    const error = document.getElementById(
      shortName.getAttribute('aria-describedby')!,
    );
    expect(error?.textContent).toBe('Must start with a letter');
    expect(error?.parentElement).toBe(shortName.parentElement);
    expect(document.body.textContent).not.toContain('Team validation failed');
    expect(document.body.textContent).not.toContain(
      'Please correct the highlighted details',
    );
  },
);

it('lists team audit entries on the changelog tab', async () => {
  await render('/admin/teams/8/changelog?action=create');
  expect(fetchMock).toHaveBeenCalledWith(
    '/api/v1/teams/8/auditentries?page=1&size=50&sort=-created_at&action=create',
    expect.anything(),
  );
  const tab = (label: string) =>
    Array.from(container.querySelectorAll('nav a')).find(
      (item) => item.textContent === label,
    )!;
  expect(tab('Changelog').getAttribute('aria-current')).toBe('page');
  expect(tab('Team').getAttribute('aria-current')).toBeNull();
});

it('hides the changelog from non-members', async () => {
  client.setQueryData(currentUserQueryKey, {
    id: 2,
    is_superuser: false,
    teams: [{ id: 3 }],
  });
  await render('/admin/teams/8/changelog');
  expect(container.textContent).toContain(
    'Only team members can read the changelog.',
  );
  expect(container.querySelector('[aria-disabled="true"]')).not.toBeNull();
  expect(fetchMock).not.toHaveBeenCalledWith(
    expect.stringContaining('/auditentries'),
    expect.anything(),
  );
});
