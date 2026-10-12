/** @vitest-environment jsdom */

import {
  notifyManager,
  QueryClient,
  QueryClientProvider,
} from '@tanstack/react-query';
import { act, type ReactNode } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { MemoryRouter } from 'react-router-dom';
import {
  afterAll,
  afterEach,
  beforeAll,
  beforeEach,
  describe,
  expect,
  it,
  vi,
} from 'vitest';

import type { Scope } from '../../api/types';
import type { ScopeJobController } from './job-controller';
import { ScopeBlocksPanel } from './blocks';

const apiMocks = vi.hoisted(() => ({
  getBlock: vi.fn(),
  getTemplate: vi.fn(),
  listBlocks: vi.fn(),
  listSavedFilters: vi.fn(),
  updateBlock: vi.fn(),
}));

vi.mock('./api', async (importOriginal) => ({
  ...(await importOriginal<typeof import('./api')>()),
  ...apiMocks,
}));

vi.mock('./diff-apply-dialog', () => ({ DiffApplyButton: () => null }));
vi.mock('./block-import-dialog', () => ({ ImportBlocksButton: () => null }));
vi.mock('../../components/modal', () => ({
  Modal: ({ children, open }: { children: ReactNode; open: boolean }) =>
    open ? <section role="dialog">{children}</section> : null,
}));
vi.mock('../../components/entity-picker', () => ({
  ENTITY_PICKER_PAGE_SIZE: 10,
  EntityPicker: ({
    disabled,
    id,
    selectedOption,
    value,
  }: {
    disabled?: boolean;
    id?: string;
    selectedOption?: { label: string; value: number };
    value?: number;
  }) => (
    <select disabled={disabled} id={id} value={value ?? ''}>
      {selectedOption ? (
        <option value={selectedOption.value}>{selectedOption.label}</option>
      ) : null}
    </select>
  ),
  toEntityPage: (result: unknown) => result,
}));

let container: HTMLDivElement;
let root: Root;
let queryClient: QueryClient;

beforeAll(() => {
  (
    globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }
  ).IS_REACT_ACT_ENVIRONMENT = true;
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
  queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  apiMocks.listSavedFilters.mockResolvedValue([]);
  apiMocks.listBlocks.mockResolvedValue({
    items: [
      {
        id: 9,
        name: 'application',
        block_template: { id: 12, name: 'Application' },
      },
    ],
    last_page: true,
    total: 1,
  });
  apiMocks.getBlock.mockResolvedValue({
    id: 9,
    name: 'application',
    block_template: { id: 12, name: 'Application' },
    values: {
      config: { region: 'eu-west-1' },
      tags: ['frontend'],
      nodes: [{ name: 'web', enabled: true }],
    },
  });
  apiMocks.getTemplate.mockResolvedValue({
    form_fields: [
      {
        name: 'config',
        type: 'object',
        mode: 'required',
        schema: [{ name: 'region', type: 'string', mode: 'required' }],
      },
      {
        name: 'tags',
        type: 'array',
        mode: 'optional',
        item_type: 'string',
      },
      {
        name: 'nodes',
        type: 'array',
        mode: 'optional',
        item_type: 'object',
        object_schema: [
          { name: 'name', type: 'string', mode: 'required' },
          { name: 'enabled', type: 'boolean', mode: 'required' },
        ],
      },
    ],
  });
  apiMocks.updateBlock.mockResolvedValue({});
});

afterEach(() => {
  act(() => root.unmount());
  container.remove();
  queryClient.clear();
  vi.clearAllMocks();
});

function setInput(selector: string, value: string) {
  const input = document.getElementById(selector) as HTMLInputElement;
  act(() => {
    Object.getOwnPropertyDescriptor(
      HTMLInputElement.prototype,
      'value',
    )?.set?.call(input, value);
    input.dispatchEvent(new Event('input', { bubbles: true }));
    input.dispatchEvent(new Event('change', { bubbles: true }));
  });
}

describe('Block container fields', () => {
  it('edits objects and repeatable scalar/object array items as JSON values', async () => {
    const job = {
      isActive: false,
      startDiff: vi.fn(),
      startImportDiscovery: vi.fn(),
    } as unknown as ScopeJobController;
    const scope: Scope = { id: 3, name: 'development' };
    await act(async () => {
      root.render(
        <QueryClientProvider client={queryClient}>
          <MemoryRouter
            future={{ v7_relativeSplatPath: true, v7_startTransition: true }}
            initialEntries={['/scopes/3/blocks']}
          >
            <ScopeBlocksPanel
              infraId={2}
              job={job}
              role="Owner"
              scope={scope}
            />
          </MemoryRouter>
        </QueryClientProvider>,
      );
    });
    await vi.waitFor(() =>
      expect(container.textContent).toContain('application'),
    );
    act(() => {
      document.body
        .querySelector<HTMLButtonElement>(
          'button[aria-label="Edit application"]',
        )
        ?.click();
    });
    await vi.waitFor(() =>
      expect(
        document.getElementById('block-field-config-region'),
      ).not.toBeNull(),
    );

    setInput('block-field-config-region', 'us-west-2');
    setInput('block-field-tags-0-', 'api');
    setInput('block-field-nodes-0--name', 'web');
    const addItemButtons = [...document.body.querySelectorAll('button')].filter(
      (button) => button.textContent?.includes('Add item'),
    );
    expect(addItemButtons).toHaveLength(2);
    act(() => addItemButtons[1].click());
    setInput('block-field-nodes-1--name', 'worker');

    act(() => {
      [...document.body.querySelectorAll('button')]
        .find((button) => button.textContent?.includes('Save Block'))
        ?.click();
    });
    await act(async () =>
      vi.waitFor(() =>
        expect(apiMocks.updateBlock).toHaveBeenCalledWith(9, {
          values: {
            config: { region: 'us-west-2' },
            tags: ['api'],
            nodes: [
              { name: 'web', enabled: true },
              { name: 'worker', enabled: false },
            ],
          },
        }),
      ),
    );
  });
});
