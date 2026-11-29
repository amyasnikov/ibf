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

import { ApiRequestError } from '../../api/client';
import type { Scope } from '../../api/types';
import type { ScopeJobController } from './job-controller';
import type { ScopeRole } from './model';
import { ScopeBlocksPanel } from './blocks';

const apiMocks = vi.hoisted(() => ({
  createBlock: vi.fn(),
  findBlockOption: vi.fn(),
  findProviderOption: vi.fn(),
  getBlock: vi.fn(),
  getTemplate: vi.fn(),
  listBlocks: vi.fn(),
  listProviderOptions: vi.fn(),
  listSavedFilters: vi.fn(),
  updateBlock: vi.fn(),
}));

vi.mock('./api', async (importOriginal) => ({
  ...(await importOriginal<typeof import('./api')>()),
  ...apiMocks,
}));
const pickerLoaders = vi.hoisted(
  () =>
    new Map<
      string,
      (query: string, page: number, signal: AbortSignal) => Promise<unknown>
    >(),
);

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
    loadOptions,
    onValueChange,
    selectedOption,
    value,
  }: {
    disabled?: boolean;
    id?: string;
    loadOptions?: (
      query: string,
      page: number,
      signal: AbortSignal,
    ) => Promise<unknown>;
    onValueChange?: (value: number | undefined) => void;
    selectedOption?: { label: string; value: number };
    value?: number;
  }) => {
    if (id && loadOptions) pickerLoaders.set(id, loadOptions);
    return (
      <select
        disabled={disabled}
        id={id}
        onChange={(event) =>
          onValueChange?.(
            event.target.value === '' ? undefined : Number(event.target.value),
          )
        }
        value={value ?? ''}
      >
        <option value="">Select a template</option>
        {selectedOption ? (
          <option value={selectedOption.value}>{selectedOption.label}</option>
        ) : id === 'block-template-picker' ? (
          <option value={12}>Application</option>
        ) : null}
      </select>
    );
  },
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
      region: 'eu-central-1',
      config: { region: 'eu-west-1', enabled: true },
      enabled: false,
      tags: ['frontend'],
      nodes: [{ name: 'web', enabled: true }],
    },
  });
  apiMocks.getTemplate.mockResolvedValue({
    form_fields: [
      { name: 'region', type: 'string', mode: 'required' },
      {
        name: 'config',
        type: 'object',
        mode: 'required',
        schema: [
          { name: 'region', type: 'string', mode: 'required' },
          { name: 'enabled', type: 'boolean', mode: 'required' },
        ],
      },
      { name: 'enabled', type: 'boolean', mode: 'required' },
      {
        name: 'tags',
        type: 'array',
        mode: 'optional',
        item_schema: { type: 'string' },
      },
      {
        name: 'nodes',
        type: 'array',
        mode: 'optional',
        item_schema: {
          type: 'object',
          schema: [
            { name: 'name', type: 'string', mode: 'required' },
            { name: 'enabled', type: 'boolean', mode: 'required' },
          ],
        },
      },
    ],
  });
  apiMocks.findBlockOption.mockResolvedValue({ id: 7, name: 'network' });
  apiMocks.findProviderOption.mockResolvedValue({
    id: 4,
    name: 'AWS production',
  });
  apiMocks.updateBlock.mockResolvedValue({});
  apiMocks.createBlock.mockResolvedValue({});
});

afterEach(() => {
  act(() => root.unmount());
  container.remove();
  queryClient.clear();
  pickerLoaders.clear();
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

function setSelect(id: string, value: string) {
  const select = document.getElementById(id) as HTMLSelectElement;
  act(() => {
    Object.getOwnPropertyDescriptor(
      HTMLSelectElement.prototype,
      'value',
    )?.set?.call(select, value);
    select.dispatchEvent(new Event('change', { bubbles: true }));
  });
}

async function renderScopeBlocks(
  job: ScopeJobController,
  scope: Scope,
  role: ScopeRole = 'Owner',
) {
  await act(async () => {
    root.render(
      <QueryClientProvider client={queryClient}>
        <MemoryRouter
          future={{ v7_relativeSplatPath: true, v7_startTransition: true }}
          initialEntries={['/scopes/3/blocks']}
        >
          <ScopeBlocksPanel infraId={2} job={job} role={role} scope={scope} />
        </MemoryRouter>
      </QueryClientProvider>,
    );
  });
  await vi.waitFor(() =>
    expect(container.textContent).toContain('application'),
  );
}

describe('Block container fields', () => {
  it.each(['Owner', 'Superuser', 'Customer'] as const)(
    'creates a Block with the owner-managed flag for %s',
    async (role) => {
      await renderScopeBlocks(
        { isActive: false } as ScopeJobController,
        { id: 3 },
        role,
      );
      act(() => {
        [...container.querySelectorAll('button')]
          .find((button) => button.textContent?.includes('Add Block'))!
          .click();
      });
      const checkbox = document.querySelector<HTMLInputElement>(
        '[role="dialog"] input[type="checkbox"]',
      );
      if (role === 'Customer') {
        expect(checkbox).toBeNull();
      } else {
        expect(checkbox?.checked).toBe(false);
        act(() => checkbox!.click());
      }
      act(() => {
        [...document.querySelectorAll('button')]
          .find((button) => button.textContent?.includes('Save Block'))!
          .click();
      });
      await act(async () =>
        vi.waitFor(() =>
          expect(apiMocks.createBlock).toHaveBeenCalledWith({
            scope: 3,
            name: '',
            owner_managed: role !== 'Customer',
            values: {},
          }),
        ),
      );
    },
  );

  it.each(['Owner', 'Superuser', 'Customer', 'Read-only'] as const)(
    'shows owner-managed Blocks with the correct actions for %s',
    async (role) => {
      apiMocks.listBlocks.mockResolvedValue({
        items: [{ id: 9, name: 'application', owner_managed: true }],
        total: 1,
        last_page: true,
      });
      apiMocks.getBlock.mockResolvedValue({
        id: 9,
        name: 'application',
        owner_managed: true,
        block_template: { id: 12 },
        values: {},
      });
      apiMocks.getTemplate.mockResolvedValue({ form_fields: [] });
      await renderScopeBlocks(
        { isActive: false } as ScopeJobController,
        { id: 3 },
        role,
      );
      const editable = role === 'Owner' || role === 'Superuser';
      expect(
        container.querySelector<HTMLButtonElement>(
          '[aria-label="Edit application"]',
        )?.disabled,
      ).toBe(!editable);
      expect(
        container.querySelector<HTMLButtonElement>(
          '[aria-label="Delete application"]',
        )?.disabled,
      ).toBe(!editable);
      expect(container.querySelector('tbody')?.textContent).toContain('Yes');
      act(() =>
        container.querySelector<HTMLButtonElement>('tbody button')!.click(),
      );
      await vi.waitFor(() =>
        expect(
          document.querySelector('[role="dialog"] input[type="checkbox"]'),
        ).not.toBeNull(),
      );
      const checkbox = document.querySelector<HTMLInputElement>(
        '[role="dialog"] input[type="checkbox"]',
      )!;
      expect(checkbox.checked).toBe(true);
      expect(checkbox.disabled).toBe(true);
      const edit = [
        ...document.querySelectorAll<HTMLButtonElement>(
          '[role="dialog"] button',
        ),
      ].find((button) => button.textContent?.trim() === 'Edit');
      expect(Boolean(edit)).toBe(editable);
      if (editable) {
        act(() => edit!.click());
        expect(checkbox.disabled).toBe(true);
      } else {
        expect(
          document.querySelector('[role="dialog"] button[type="submit"]'),
        ).toBeNull();
      }
    },
  );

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
    const topLevelBoolean = document.getElementById(
      'block-field-enabled',
    ) as HTMLSelectElement;
    const nestedConfigBoolean = document.getElementById(
      'block-field-config-enabled',
    ) as HTMLSelectElement;
    const nestedBoolean = document.getElementById(
      'block-field-nodes-0--enabled',
    ) as HTMLSelectElement;
    expect(topLevelBoolean.tagName).toBe('SELECT');
    expect(nestedConfigBoolean.tagName).toBe('SELECT');
    expect(nestedBoolean.tagName).toBe('SELECT');
    expect(
      [...topLevelBoolean.options].map((option) => option.textContent),
    ).toEqual(['Select a value', 'True', 'False']);

    setInput('block-field-config-region', 'us-west-2');
    setSelect('block-field-config-enabled', 'false');
    setSelect('block-field-enabled', 'true');
    setInput('block-field-tags-0-', 'api');
    setInput('block-field-nodes-0--name', 'web');
    setSelect('block-field-nodes-0--enabled', 'false');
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
            region: 'eu-central-1',
            config: { region: 'us-west-2', enabled: false },
            enabled: true,
            tags: ['api'],
            nodes: [{ name: 'web', enabled: false }, { name: 'worker' }],
          },
        }),
      ),
    );
  });

  it('submits top-level and nested invalid values and maps backend JSONPath errors', async () => {
    const job = {
      isActive: false,
      startDiff: vi.fn(),
      startImportDiscovery: vi.fn(),
    } as unknown as ScopeJobController;
    const scope: Scope = { id: 3, name: 'development' };
    apiMocks.updateBlock.mockRejectedValueOnce(
      new ApiRequestError({
        status: 422,
        category: 'validation',
        detail: 'Block validation failed.',
        extra: {
          field_errors: [
            {
              field_name: 'values',
              error_message: 'invalid schema',
              schema_errors: [
                { path: '$.region', message: 'field is required' },
                { path: '$.config.region', message: 'field is required' },
              ],
            },
          ],
        },
      }),
    );
    await renderScopeBlocks(job, scope);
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

    setInput('block-field-region', '');
    setInput('block-field-config-region', '');
    act(() => {
      [...document.body.querySelectorAll('button')]
        .find((button) => button.textContent?.includes('Save Block'))
        ?.click();
    });
    await act(async () =>
      vi.waitFor(() =>
        expect(apiMocks.updateBlock).toHaveBeenCalledWith(9, {
          values: {
            config: { enabled: true },
            enabled: false,
            tags: ['frontend'],
            nodes: [{ name: 'web', enabled: true }],
          },
        }),
      ),
    );

    expect(
      document.getElementById('block-field-region-error')?.textContent,
    ).toBe('field is required');
    expect(
      document.getElementById('block-field-config-region-error')?.textContent,
    ).toBe('field is required');
  });

  it('limits relation options and maps relation type errors to their fields', async () => {
    const job = {
      isActive: false,
      startDiff: vi.fn(),
      startImportDiscovery: vi.fn(),
    } as unknown as ScopeJobController;
    apiMocks.getBlock.mockResolvedValue({
      id: 9,
      name: 'application',
      owner_managed: true,
      block_template: { id: 12, name: 'Application' },
      values: { parent: 7, cloud: 4 },
    });
    apiMocks.getTemplate.mockResolvedValue({
      form_fields: [
        {
          name: 'parent',
          type: 'block',
          mode: 'required',
          block_template: 15,
          block_accessor: 'id',
        },
        {
          name: 'cloud',
          type: 'provider',
          mode: 'required',
          provider_type: 5,
        },
      ],
    });
    apiMocks.listProviderOptions.mockResolvedValue({
      items: [],
      last_page: true,
    });
    apiMocks.updateBlock.mockRejectedValueOnce(
      new ApiRequestError({
        status: 422,
        category: 'validation',
        detail: 'Block validation failed.',
        extra: {
          field_errors: [
            {
              field_name: 'values',
              error_message: 'invalid schema',
              schema_errors: [
                {
                  path: '$.parent',
                  message: 'block must use block template 15',
                },
                {
                  path: '$.cloud',
                  message: 'provider must have provider type 5',
                },
              ],
            },
          ],
        },
      }),
    );
    await renderScopeBlocks(job, { id: 3, name: 'development' });
    act(() => {
      document.body
        .querySelector<HTMLButtonElement>(
          'button[aria-label="Edit application"]',
        )
        ?.click();
    });
    await vi.waitFor(() =>
      expect(pickerLoaders.has('block-field-cloud')).toBe(true),
    );
    await vi.waitFor(() => {
      expect(
        document.getElementById('block-field-cloud')?.textContent,
      ).toContain('AWS production');
      expect(
        document.getElementById('block-field-parent')?.textContent,
      ).toContain('network');
    });
    expect(
      document.getElementById('block-field-cloud')?.textContent,
    ).not.toContain('Provider #4');
    expect(
      document.getElementById('block-field-parent')?.textContent,
    ).not.toContain('Block #7');
    expect(apiMocks.findProviderOption).toHaveBeenCalledWith(
      2,
      4,
      5,
      expect.any(AbortSignal),
    );
    expect(apiMocks.findBlockOption).toHaveBeenCalledWith(
      2,
      7,
      {
        scope: 3,
        blockTemplate: 15,
        ownerManaged: true,
      },
      expect.any(AbortSignal),
    );

    apiMocks.listBlocks.mockClear();
    const signal = new AbortController().signal;
    await pickerLoaders.get('block-field-parent')!('net', 1, signal);
    await pickerLoaders.get('block-field-cloud')!('aws', 1, signal);
    expect(apiMocks.listBlocks).toHaveBeenCalledWith(
      2,
      expect.objectContaining({
        scope: 3,
        blockTemplate: 15,
        ownerManaged: true,
        q: 'net',
      }),
      signal,
    );
    expect(apiMocks.listProviderOptions).toHaveBeenCalledWith(
      2,
      expect.objectContaining({ providerType: 5, q: 'aws' }),
      signal,
    );

    setSelect('block-field-parent', '');
    act(() => {
      [...document.body.querySelectorAll('button')]
        .find((button) => button.textContent?.includes('Save Block'))
        ?.click();
    });
    await act(async () =>
      vi.waitFor(() => expect(apiMocks.updateBlock).toHaveBeenCalled()),
    );

    expect(
      document.getElementById('block-field-parent-error')?.textContent,
    ).toBe('block must use block template 15');
    expect(
      document.getElementById('block-field-cloud-error')?.textContent,
    ).toBe('provider must have provider type 5');
  });

  it('leaves top-level and nested boolean fields unselected on a new Block', async () => {
    const job = {
      isActive: false,
      startDiff: vi.fn(),
      startImportDiscovery: vi.fn(),
    } as unknown as ScopeJobController;
    const scope: Scope = { id: 3, name: 'development' };
    await renderScopeBlocks(job, scope);
    act(() => {
      [...container.querySelectorAll('button')]
        .find((button) => button.textContent?.includes('Add Block'))
        ?.click();
    });
    setSelect('block-template-picker', '12');
    await vi.waitFor(() =>
      expect(
        document.getElementById('block-field-config-enabled'),
      ).not.toBeNull(),
    );
    const addFirstItemButtons = [
      ...document.body.querySelectorAll('button'),
    ].filter((button) => button.textContent?.includes('Add first item'));
    expect(addFirstItemButtons).toHaveLength(2);
    act(() => addFirstItemButtons[1].click());
    await vi.waitFor(() =>
      expect(
        document.getElementById('block-field-nodes-0--enabled'),
      ).not.toBeNull(),
    );

    expect(
      (document.getElementById('block-field-enabled') as HTMLSelectElement)
        .value,
    ).toBe('');
    expect(
      (
        document.getElementById(
          'block-field-config-enabled',
        ) as HTMLSelectElement
      ).value,
    ).toBe('');
    expect(
      (
        document.getElementById(
          'block-field-nodes-0--enabled',
        ) as HTMLSelectElement
      ).value,
    ).toBe('');
  });

  it('submits missing name and template fields for backend validation', async () => {
    const job = {
      isActive: false,
      startDiff: vi.fn(),
      startImportDiscovery: vi.fn(),
    } as unknown as ScopeJobController;
    const scope: Scope = { id: 3, name: 'development' };
    apiMocks.createBlock.mockRejectedValueOnce(
      new ApiRequestError({
        status: 422,
        category: 'validation',
        detail: 'Request validation failed.',
        extra: {
          field_errors: [
            { field_name: 'name', error_message: 'field is required' },
            {
              field_name: 'block_template',
              error_message: 'field is required',
            },
          ],
        },
      }),
    );
    await renderScopeBlocks(job, scope);
    act(() => {
      [...container.querySelectorAll('button')]
        .find((button) => button.textContent?.includes('Add Block'))
        ?.click();
    });
    act(() => {
      [...document.body.querySelectorAll('button')]
        .find((button) => button.textContent?.includes('Save Block'))
        ?.click();
    });
    await act(async () =>
      vi.waitFor(() =>
        expect(apiMocks.createBlock).toHaveBeenCalledWith({
          scope: 3,
          name: '',
          owner_managed: false,
          values: {},
        }),
      ),
    );

    expect(document.getElementById('block-name-error')?.textContent).toBe(
      'field is required',
    );
    expect(document.getElementById('block-template-error')?.textContent).toBe(
      'field is required',
    );
  });

  it('hides internal fields when creating a Block', async () => {
    apiMocks.getTemplate.mockResolvedValue({
      form_fields: [
        { name: 'region', type: 'string', mode: 'required' },
        { name: 'revision', type: 'string', mode: 'internal' },
      ],
    });
    const job = {
      isActive: false,
      startDiff: vi.fn(),
      startImportDiscovery: vi.fn(),
    } as unknown as ScopeJobController;
    await renderScopeBlocks(job, { id: 3 });
    act(() => {
      [...container.querySelectorAll('button')]
        .find((button) => button.textContent?.includes('Add Block'))
        ?.click();
    });
    setSelect('block-template-picker', '12');
    await vi.waitFor(() =>
      expect(document.getElementById('block-field-region')).not.toBeNull(),
    );

    expect(document.getElementById('block-field-revision')).toBeNull();
    expect(document.getElementById('block-internal-fields')).toBeNull();
  });

  it('keeps internal fields collapsed when viewing and editing a Block', async () => {
    apiMocks.getBlock.mockResolvedValue({
      id: 9,
      name: 'application',
      block_template: { id: 12, name: 'Application' },
      values: { region: 'eu-central-1', revision: 'v1' },
    });
    apiMocks.getTemplate.mockResolvedValue({
      form_fields: [
        { name: 'region', type: 'string', mode: 'required' },
        { name: 'revision', type: 'string', mode: 'internal' },
      ],
    });
    const job = {
      isActive: false,
      startDiff: vi.fn(),
      startImportDiscovery: vi.fn(),
    } as unknown as ScopeJobController;
    await renderScopeBlocks(job, { id: 3 });
    act(() => {
      [...container.querySelectorAll<HTMLButtonElement>('tbody button')]
        .find((button) => button.textContent === 'application')
        ?.click();
    });
    await vi.waitFor(() =>
      expect(document.getElementById('block-internal-fields')).not.toBeNull(),
    );

    const details = document.getElementById(
      'block-internal-fields',
    ) as HTMLDetailsElement;
    const region = document.getElementById(
      'block-field-region',
    ) as HTMLInputElement;
    const revision = document.getElementById(
      'block-field-revision',
    ) as HTMLInputElement;
    expect(details.open).toBe(false);
    expect(details.contains(region)).toBe(false);
    expect(details.contains(revision)).toBe(true);
    expect(region.disabled).toBe(true);
    expect(revision.disabled).toBe(true);
    expect(container.textContent).not.toContain('(locked)');

    act(() => {
      [
        ...document.querySelectorAll<HTMLButtonElement>(
          '[role="dialog"] button',
        ),
      ]
        .find((button) => button.textContent?.trim() === 'Edit')
        ?.click();
    });
    expect(details.open).toBe(false);
    expect(region.disabled).toBe(false);
    expect(revision.disabled).toBe(true);

    act(() => details.querySelector<HTMLElement>('summary')!.click());
    expect(details.open).toBe(true);
    expect(revision.value).toBe('v1');
  });

  it('omits context fields from the generated form and the saved values', async () => {
    apiMocks.getTemplate.mockResolvedValue({
      form_fields: [
        { name: 'ctx', type: 'context', mode: 'internal' },
        { name: 'region', type: 'string', mode: 'required' },
      ],
    });
    const job = {
      isActive: false,
      startDiff: vi.fn(),
      startImportDiscovery: vi.fn(),
    } as unknown as ScopeJobController;
    const scope: Scope = { id: 3, name: 'development' };
    await renderScopeBlocks(job, scope);
    act(() => {
      [...container.querySelectorAll('button')]
        .find((button) => button.textContent?.includes('Add Block'))
        ?.click();
    });
    setSelect('block-template-picker', '12');
    await vi.waitFor(() =>
      expect(document.getElementById('block-field-region')).not.toBeNull(),
    );

    expect(document.getElementById('block-field-ctx')).toBeNull();
    setInput('block-field-region', 'eu');
    act(() => {
      [...document.body.querySelectorAll('button')]
        .find((button) => button.textContent?.includes('Save Block'))
        ?.click();
    });
    await act(async () =>
      vi.waitFor(() =>
        expect(apiMocks.createBlock).toHaveBeenCalledWith({
          scope: 3,
          name: '',
          owner_managed: false,
          block_template: 12,
          values: { region: 'eu' },
        }),
      ),
    );
  });
});
