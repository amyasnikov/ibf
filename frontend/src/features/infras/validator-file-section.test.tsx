/** @vitest-environment jsdom */

import { act, type ComponentProps, type ReactNode } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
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

import {
  VALIDATOR_FILE_STUB,
  ValidatorFileSection,
} from './validator-file-section';

vi.mock('react-router-dom', () => ({
  Link: ({ children, to }: { children: ReactNode; to: string }) => (
    <a href={to}>{children}</a>
  ),
}));

vi.mock('../../components/entity-picker', () => ({
  ENTITY_PICKER_PAGE_SIZE: 10,
  EntityPicker: ({
    id,
    placeholder,
  }: {
    id?: string;
    placeholder?: string;
  }) => <select aria-label={placeholder} data-testid={id ?? 'entity-picker'} />,
  toEntityPage: vi.fn(),
}));

vi.mock('../../components/structured-editor', () => ({
  CodeEditor: ({
    value,
    hint,
    disabled,
    label,
  }: {
    value: string;
    hint?: ReactNode;
    disabled?: boolean;
    label: string;
  }) => (
    <div data-disabled={disabled ? 'true' : 'false'} data-testid="code-editor">
      <span>{label}</span>
      <pre>{value}</pre>
      {hint ? <div>{hint}</div> : null}
    </div>
  ),
}));

vi.mock('./api', () => ({
  listTeamDataSourceOptions: vi.fn(),
  listDataFiles: vi.fn(),
}));

const { getFile } = vi.hoisted(() => ({
  getFile: vi.fn(),
}));

vi.mock('../datasources/api', () => ({
  getFile,
}));

let container: HTMLDivElement;
let root: Root;

let testQueryClient: QueryClient;

function renderSection(
  props: Partial<ComponentProps<typeof ValidatorFileSection>> = {},
) {
  const onFileSelect = vi.fn();
  const onModeChange = vi.fn();
  const onDraftPathChange = vi.fn();
  const onDraftContentChange = vi.fn();
  const onSourceChange = vi.fn();

  act(() => {
    root.render(
      <QueryClientProvider client={testQueryClient}>
        <ValidatorFileSection
          draftContent={VALIDATOR_FILE_STUB}
          draftPath=""
          mode="existing"
          onDraftContentChange={onDraftContentChange}
          onDraftPathChange={onDraftPathChange}
          onFileSelect={onFileSelect}
          onModeChange={onModeChange}
          onSourceChange={onSourceChange}
          path=""
          teamId={1}
          validatorSourceId={2}
          {...props}
        />
      </QueryClientProvider>,
    );
  });

  return {
    onFileSelect,
    onModeChange,
    onDraftPathChange,
    onDraftContentChange,
    onSourceChange,
  };
}

beforeAll(() => {
  (
    globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }
  ).IS_REACT_ACT_ENVIRONMENT = true;
});

afterAll(() => {
  (
    globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }
  ).IS_REACT_ACT_ENVIRONMENT = false;
});

beforeEach(() => {
  testQueryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  getFile.mockReset();
  container = document.createElement('div');
  document.body.append(container);
  root = createRoot(container);
});

afterEach(() => {
  act(() => root.unmount());
  container.remove();
  testQueryClient.clear();
});

describe('ValidatorFileSection', () => {
  it('shows create mode controls with the validate stub', () => {
    renderSection({ mode: 'create', sourceType: 'local' });

    expect(
      container.querySelector(
        'input[placeholder="validators/new-validator.js"]',
      ),
    ).not.toBeNull();
    expect(container.textContent).toContain(
      'function validate(block, context)',
    );
    expect(container.textContent).toContain(
      'The file is created when you save this template.',
    );
  });

  it('hides create mode toggle for git data sources', () => {
    renderSection({ sourceType: 'git' });

    expect(container.textContent).not.toContain('Create new file');
    expect(container.textContent).toContain('Existing file');
  });

  it('shows existing file picker in existing mode', () => {
    renderSection({ mode: 'existing', sourceType: 'local' });

    expect(
      container.querySelector('[data-testid="validator-file-path"]'),
    ).not.toBeNull();
    expect(
      container.querySelector(
        'input[placeholder="validators/new-validator.js"]',
      ),
    ).toBeNull();
  });

  it('renders read-only preview when an existing file is selected', async () => {
    getFile.mockResolvedValue({
      id: 42,
      data: 'function validate(block, context) {\n  return "ok";\n}\n',
    });
    await testQueryClient.prefetchQuery({
      queryKey: ['files', 42, 'validator-preview'],
      queryFn: () => getFile(42),
    });

    renderSection({
      mode: 'existing',
      selectedFileId: 42,
      path: 'validators/check.js',
      sourceType: 'local',
    });

    await act(async () => {
      await Promise.resolve();
    });

    expect(getFile).toHaveBeenCalledWith(42);
    expect(container.textContent).toContain('Read-only preview');
    expect(container.textContent).toContain('return "ok"');
    expect(
      container.querySelector('a[href="/files/42?language=javascript"]'),
    ).not.toBeNull();
    expect(
      container
        .querySelector('[data-testid="code-editor"]')
        ?.getAttribute('data-disabled'),
    ).toBe('true');
  });

  it('switches modes and clears opposing state', () => {
    getFile.mockResolvedValue({ id: 7, data: VALIDATOR_FILE_STUB });
    const { onFileSelect, onModeChange } = renderSection({
      mode: 'existing',
      selectedFileId: 7,
      path: 'validators/old.js',
      sourceType: 'local',
    });

    const createButton = Array.from(container.querySelectorAll('button')).find(
      (button) => button.textContent === 'Create new file',
    );
    expect(createButton).not.toBeUndefined();

    act(() => {
      createButton!.click();
    });

    expect(onModeChange).toHaveBeenCalledWith('create');
    expect(onFileSelect).toHaveBeenCalledWith(undefined, '');
  });
});
