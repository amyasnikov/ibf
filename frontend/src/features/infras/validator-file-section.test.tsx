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
  VALIDATOR_FILE_DISCLAIMER,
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

const {
  createValidatorDataFile,
  updateValidatorDataFile,
  listTeamDataSourceOptions,
  listDataFiles,
  getFile,
} = vi.hoisted(() => ({
  createValidatorDataFile: vi.fn(),
  updateValidatorDataFile: vi.fn(),
  listTeamDataSourceOptions: vi.fn(),
  listDataFiles: vi.fn(),
  getFile: vi.fn(),
}));

vi.mock('./api', () => ({
  createValidatorDataFile,
  updateValidatorDataFile,
  listTeamDataSourceOptions,
  listDataFiles,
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
  act(() => {
    root.render(
      <QueryClientProvider client={testQueryClient}>
        <ValidatorFileSection
          onFileSelect={vi.fn()}
          onSourceChange={vi.fn()}
          path=""
          teamId={1}
          validatorSourceId={2}
          {...props}
        />
      </QueryClientProvider>,
    );
  });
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
  createValidatorDataFile.mockReset();
  updateValidatorDataFile.mockReset();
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
  it('shows create file only when no file is selected', () => {
    renderSection({ sourceType: 'local' });

    expect(
      container.querySelector('[aria-label="Create validator file"]'),
    ).not.toBeNull();
    expect(
      container.querySelector('[aria-label="Edit validator file"]'),
    ).toBeNull();
  });

  it('hides create and shows edit when a file is selected', async () => {
    getFile.mockResolvedValue({
      id: 42,
      data: 'function validate(block, context) {\n  return null;\n}\n',
    });
    await testQueryClient.prefetchQuery({
      queryKey: ['files', 42, 'validator-preview'],
      queryFn: () => getFile(42),
    });

    renderSection({
      sourceType: 'local',
      selectedFileId: 42,
      path: 'validators/check.js',
    });

    await act(async () => {
      await Promise.resolve();
    });

    expect(
      container.querySelector('[aria-label="Create validator file"]'),
    ).toBeNull();
    expect(
      container.querySelector('[aria-label="Edit validator file"]'),
    ).not.toBeNull();
  });

  it.each(['git', 'rest'] as const)(
    'hides local file actions for %s data sources',
    (sourceType) => {
      renderSection({ sourceType });

      expect(
        container.querySelector('[aria-label="Create validator file"]'),
      ).toBeNull();
      expect(
        container.querySelector('[aria-label="Edit validator file"]'),
      ).toBeNull();
      expect(container.textContent).toContain(
        `${sourceType === 'rest' ? 'REST' : 'Git'} validator files come from sync.`,
      );
    },
  );

  it('shows inline create editor with save and cancel', () => {
    renderSection({ sourceType: 'local' });

    act(() => {
      container
        .querySelector('[aria-label="Create validator file"]')!
        .dispatchEvent(new MouseEvent('click', { bubbles: true }));
    });

    expect(container.textContent).toContain('Creating a new validator file');
    expect(container.textContent).toContain('Save file');
    expect(container.textContent).toContain('Cancel');
    expect(container.textContent).toContain(VALIDATOR_FILE_DISCLAIMER);
    expect(
      container
        .querySelector('[data-testid="code-editor"]')
        ?.getAttribute('data-disabled'),
    ).toBe('false');
  });

  it('shows locked preview until edit is clicked', async () => {
    getFile.mockResolvedValue({
      id: 42,
      data: 'function validate(block, context) {\n  return "ok";\n}\n',
    });
    await testQueryClient.prefetchQuery({
      queryKey: ['files', 42, 'validator-preview'],
      queryFn: () => getFile(42),
    });

    renderSection({
      sourceType: 'local',
      selectedFileId: 42,
      path: 'validators/check.js',
    });

    await act(async () => {
      await Promise.resolve();
    });

    expect(container.textContent).toContain('return "ok"');
    expect(
      container
        .querySelector('[data-testid="code-editor"]')
        ?.getAttribute('data-disabled'),
    ).toBe('true');
    expect(container.textContent).not.toContain('Locked preview');

    act(() => {
      container
        .querySelector('[aria-label="Edit validator file"]')!
        .dispatchEvent(new MouseEvent('click', { bubbles: true }));
    });

    expect(container.textContent).toContain('Editing validators/check.js');
    expect(container.textContent).toContain('Save file');
    expect(
      container
        .querySelector('[data-testid="code-editor"]')
        ?.getAttribute('data-disabled'),
    ).toBe('false');
  });
});
