/** @vitest-environment jsdom */
import { act } from 'react';
import { createRoot } from 'react-dom/client';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { MemoryRouter, useLocation } from 'react-router-dom';
import { expect, it } from 'vitest';
import { AppShell } from './app-shell';

function Location() {
  return <output>{useLocation().pathname}</output>;
}

it('closes the user dropdown for Profile and API tokens, including the current page', async () => {
  const container = document.createElement('div');
  document.body.append(container);
  const root = createRoot(container);
  const client = new QueryClient();
  const environment = globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean };
  const previous = environment.IS_REACT_ACT_ENVIRONMENT;
  environment.IS_REACT_ACT_ENVIRONMENT = true;
  try {
    await act(async () =>
      root.render(
        <QueryClientProvider client={client}>
          <MemoryRouter initialEntries={['/profile']}>
            <AppShell user={{ id: 1, username: 'alice' }}>
              <Location />
            </AppShell>
          </MemoryRouter>
        </QueryClientProvider>,
      ),
    );
    const menu = container.querySelector('details')!;
    for (const path of ['/profile', '/api-tokens', '/api-tokens']) {
      menu.open = true;
      await act(async () =>
        menu.querySelector<HTMLAnchorElement>(`a[href="${path}"]`)!.click(),
      );
      expect(menu.open).toBe(false);
      expect(container.querySelector('output')?.textContent).toBe(path);
    }
  } finally {
    await act(async () => root.unmount());
    client.clear();
    container.remove();
    environment.IS_REACT_ACT_ENVIRONMENT = previous;
  }
});

it('shows the Audit Log navigation item only to superusers', async () => {
  const container = document.createElement('div');
  document.body.append(container);
  const root = createRoot(container);
  const client = new QueryClient();
  const environment = globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean };
  const previous = environment.IS_REACT_ACT_ENVIRONMENT;
  environment.IS_REACT_ACT_ENVIRONMENT = true;
  const renderShell = (superuser: boolean) =>
    act(async () =>
      root.render(
        <QueryClientProvider client={client}>
          <MemoryRouter>
            <AppShell
              user={{ id: 1, username: 'alice', is_superuser: superuser }}
            >
              <Location />
            </AppShell>
          </MemoryRouter>
        </QueryClientProvider>,
      ),
    );
  try {
    await renderShell(false);
    expect(container.querySelector('a[href="/audit"]')).toBeNull();
    await renderShell(true);
    expect(container.querySelector('a[href="/audit"]')?.textContent).toContain(
      'Audit Log',
    );
  } finally {
    await act(async () => root.unmount());
    client.clear();
    container.remove();
    environment.IS_REACT_ACT_ENVIRONMENT = previous;
  }
});
