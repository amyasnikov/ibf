/** @vitest-environment jsdom */

import { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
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
import { JobResultTabs } from './job-pages';

vi.mock('../../components/structured-editor', () => ({
  StructuredEditor: ({ label }: { label: string }) => <div>{label}</div>,
}));

let container: HTMLDivElement;
let root: Root;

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
  container = document.createElement('div');
  document.body.append(container);
  root = createRoot(container);
});

afterEach(() => {
  act(() => root.unmount());
  container.remove();
});

it('switches between job output and logs', () => {
  const job = {
    output: { result: 'done' },
    logs: [{ level: 'info', message: 'Job started' }],
  } as Job;

  act(() => root.render(<JobResultTabs job={job} />));

  expect(container.textContent).toContain('Job output');
  expect(container.textContent).not.toContain('Job started');

  act(() => {
    container
      .querySelector<HTMLButtonElement>('[role="tab"]:last-child')
      ?.click();
  });

  expect(container.textContent).not.toContain('Job output');
  expect(container.textContent).toContain('Job started');
});

it('shows logs by default when the job has no output', () => {
  const job = { logs: [{ level: 'info', message: 'Job started' }] } as Job;

  act(() => root.render(<JobResultTabs job={job} />));

  expect(container.textContent).toContain('Job started');
  expect(
    container.querySelector('[role="tab"][aria-selected="true"]')?.textContent,
  ).toBe('logs');
});
