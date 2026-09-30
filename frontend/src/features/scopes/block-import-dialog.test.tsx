/** @vitest-environment jsdom */

import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { MemoryRouter } from 'react-router-dom';
import {
  afterAll,
  afterEach,
  beforeAll,
  beforeEach,
  expect,
  it,
  vi,
} from 'vitest';

import type { Job } from '../../api/types';
import { ImportBlocksButton } from './block-import-dialog';
import type { ScopeJobController } from './job-controller';

let container: HTMLDivElement;
let root: Root;
const queryClient = new QueryClient({
  defaultOptions: { queries: { retry: false } },
});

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
});

afterAll(() => {
  (
    globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }
  ).IS_REACT_ACT_ENVIRONMENT = false;
});

beforeEach(() => {
  container = document.createElement('div');
  document.body.append(container);
  root = createRoot(container);
});

afterEach(() => {
  act(() => root.unmount());
  queryClient.clear();
  container.remove();
});

it('discovers, imports, renders results, and starts the existing Plan flow', async () => {
  const startImportDiscovery = vi.fn().mockResolvedValue({});
  const startImport = vi.fn().mockResolvedValue({});
  const startDiff = vi.fn().mockResolvedValue({});
  const reset = vi.fn();
  const controller = (job?: Job): ScopeJobController =>
    ({
      cancel: vi.fn(),
      cancelPending: false,
      error: null,
      isActive: false,
      job,
      refetch: vi.fn(),
      reset,
      startApply: vi.fn(),
      startDiff,
      startImport,
      startImportDiscovery,
      track: vi.fn(),
    }) as unknown as ScopeJobController;
  const render = (job?: Job) =>
    act(() =>
      root.render(
        <QueryClientProvider client={queryClient}>
          <MemoryRouter>
            <ImportBlocksButton
              controller={controller(job)}
              selectedBlocks={[{ id: 3, name: 'app', status: 'new' }]}
            />
          </MemoryRouter>
        </QueryClientProvider>,
      ),
    );

  render();
  await act(async () =>
    container.querySelector<HTMLButtonElement>('button')?.click(),
  );
  expect(startImportDiscovery).toHaveBeenCalledWith([3]);

  const resources = [
    { block: 'app', resource: 'module.app.aws_instance.first' },
    { block: 'app', resource: 'module.app.aws_instance.second' },
  ];
  render({
    workflow: 'calc_import',
    status: 'completed',
    output: { resources },
  });
  await act(async () => undefined);
  expect(document.querySelector('dialog')?.textContent).toContain('app');
  const inputs = [
    ...document.querySelectorAll<HTMLInputElement>('dialog input'),
  ];
  expect(inputs).toHaveLength(2);
  await act(async () => {
    for (const [index, input] of inputs.entries()) {
      Object.getOwnPropertyDescriptor(
        HTMLInputElement.prototype,
        'value',
      )?.set?.call(input, `resource-${index + 1}`);
      input.dispatchEvent(new Event('input', { bubbles: true }));
    }
  });
  await act(async () =>
    document.querySelector<HTMLFormElement>('dialog form')?.requestSubmit(),
  );
  expect(startImport).toHaveBeenCalledWith([
    { name: resources[0].resource, id: 'resource-1' },
    { name: resources[1].resource, id: 'resource-2' },
  ]);

  render({
    workflow: 'do_import',
    status: 'partially_completed',
    output: {
      results: [
        {
          resource: resources[0].resource,
          status: 'completed',
          output: 'done',
        },
        {
          resource: resources[1].resource,
          status: 'failed',
          output: 'provider rejected the ID',
        },
      ],
    },
  });
  expect(document.querySelector('dialog')?.textContent).toContain('Imported');
  expect(document.querySelector('dialog')?.textContent).toContain('Error');
  expect(document.querySelector('dialog details')?.textContent).toContain(
    'provider rejected the ID',
  );

  await act(async () =>
    [...document.querySelectorAll<HTMLButtonElement>('dialog button')]
      .find((button) => button.textContent?.includes('Run plan'))
      ?.click(),
  );
  expect(startDiff).toHaveBeenCalledWith([3]);
  expect(document.querySelector('dialog')?.textContent).toContain(
    'Diff & apply',
  );
});
