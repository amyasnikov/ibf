/** @vitest-environment jsdom */

import { act, useState } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';

import { ApiRequestError } from '../../api/client';
import { RESTDataSourceFields } from './rest-datasource-fields';
import { restDataSourceDraft, type RESTDataSourceDraft } from './rest';

let container: HTMLDivElement;
let root: Root;

beforeEach(() => {
  (
    globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }
  ).IS_REACT_ACT_ENVIRONMENT = true;
  container = document.createElement('div');
  document.body.append(container);
  root = createRoot(container);
});

afterEach(() => {
  act(() => root.unmount());
  container.remove();
});

function change(control: Element | null | undefined, value: string) {
  if (!control) throw new Error('Control not found.');
  act(() => {
    Object.getOwnPropertyDescriptor(
      Object.getPrototypeOf(control),
      'value',
    )?.set?.call(control, value);
    control.dispatchEvent(new Event('change', { bubbles: true }));
  });
}

function button(label: string): HTMLButtonElement {
  const found = [...container.querySelectorAll('button')].find(
    (item) => item.textContent?.trim() === label,
  );
  if (!found) throw new Error(`Button not found: ${label}`);
  return found;
}

function Harness({
  error,
  initial = restDataSourceDraft(),
  onChange = vi.fn(),
}: {
  error?: unknown;
  initial?: RESTDataSourceDraft;
  onChange?: (value: RESTDataSourceDraft) => void;
}) {
  const [value, setValue] = useState(initial);
  return (
    <RESTDataSourceFields
      error={error}
      onChange={(next) => {
        setValue(next);
        onChange(next);
      }}
      value={value}
    />
  );
}

it('adds and removes headers and endpoints and preserves values across secret toggles', () => {
  const onChange = vi.fn();
  act(() => root.render(<Harness onChange={onChange} />));

  act(() => button('Add header').click());
  change(
    container.querySelector('input[placeholder="Authorization"]'),
    'X-Token',
  );
  let valueInput = container
    .querySelector('input[placeholder="Authorization"]')
    ?.closest('fieldset')
    ?.querySelectorAll('input')[1];
  change(valueInput, 'secret-value');
  const secretToggle = () =>
    container
      .querySelector('input[placeholder="Authorization"]')
      ?.closest('fieldset')
      ?.querySelector<HTMLInputElement>('input[type="checkbox"]');
  act(() => secretToggle()?.click());
  act(() => secretToggle()?.click());
  act(() => secretToggle()?.click());
  valueInput = container
    .querySelector('input[placeholder="Authorization"]')
    ?.closest('fieldset')
    ?.querySelectorAll('input')[1];
  expect(valueInput).toHaveProperty('value', 'secret-value');
  expect(valueInput).toHaveProperty('type', 'password');

  act(() => button('Add endpoint').click());
  change(
    container.querySelector('input[placeholder="/api/devices?limit=100"]'),
    '/devices',
  );
  change(
    container.querySelector('input[placeholder="netbox/devices.json"]'),
    'devices.json',
  );
  const paginationToggle = [...container.querySelectorAll('label')]
    .find((label) => label.textContent === 'Paginate responses')
    ?.querySelector('input');
  act(() => paginationToggle?.click());
  expect(container.querySelector('input[placeholder="page"]')).not.toBeNull();
  expect(container.querySelector('select')?.value).toBe('1');

  act(() => button('Remove').click());
  act(() => button('Remove endpoint').click());
  expect(container.textContent).toContain('No custom headers.');
  expect(container.textContent).toContain('No endpoints.');
  expect(onChange).toHaveBeenCalled();
});

it('attaches nested backend validation errors to their controls', () => {
  const initial = restDataSourceDraft({
    headers: [{ name: 'Authorization', secret: true }],
    endpoints: [
      {
        path: '/devices',
        file: 'devices.json',
        pagination: { query_param: '', start_from: 1, increment_by: 1 },
      },
    ],
  });
  const error = new ApiRequestError({
    status: 422,
    category: 'validation',
    detail: 'Data Source validation failed.',
    extra: {
      field_errors: [
        {
          field_name: 'type_values.headers[0].value',
          error_message: 'is required',
        },
        {
          field_name: 'type_values.endpoints[0].pagination.query_param',
          error_message: 'is required',
        },
      ],
    },
  });
  act(() => root.render(<Harness error={error} initial={initial} />));

  const secret = container.querySelector('input[type="password"]');
  const queryParam = container.querySelector('input[placeholder="page"]');
  expect(secret?.getAttribute('aria-invalid')).toBe('true');
  expect(queryParam?.getAttribute('aria-invalid')).toBe('true');
  for (const control of [secret, queryParam]) {
    const errorId = control?.getAttribute('aria-describedby');
    expect(errorId).toBeTruthy();
    expect(document.getElementById(errorId!)?.textContent).toBe('is required');
  }
});

it('marks required labels with a decorative star and leaves optional labels unstarred', () => {
  const initial = restDataSourceDraft({
    base_url: 'https://netbox.example.com',
    headers: [{ name: 'Authorization', secret: true }],
    endpoints: [
      {
        path: '/devices',
        file: 'devices.json',
        pagination: { query_param: 'page', start_from: 1, increment_by: 1 },
      },
    ],
  });
  act(() => root.render(<Harness initial={initial} />));

  function labelBox(text: string) {
    const found = [...container.querySelectorAll('label')].find(
      (label) =>
        label.querySelector('.icn-label')?.textContent?.trim() === text,
    );
    if (!found) throw new Error(`Label not found: ${text}`);
    return found;
  }

  for (const text of [
    'Base URL *',
    'Parallel requests *',
    'Name *',
    'Relative path *',
    'Output file path *',
    'Query parameter *',
    'Increment by *',
  ]) {
    const label = labelBox(text);
    const star = label.querySelector('span[aria-hidden="true"]');
    expect(star?.textContent).toBe(' *');
    expect(star?.className).toContain('text-red-600');
    expect(label.querySelector('input')?.required).toBe(true);
  }

  for (const label of container.querySelectorAll('label')) {
    const caption = label.querySelector('.icn-label')?.textContent?.trim();
    if (!caption) continue;
    if (
      caption === 'Value' ||
      caption.startsWith('JQ filter') ||
      caption === 'Start from'
    ) {
      expect(label.querySelector('span[aria-hidden="true"]')).toBeNull();
    }
  }
});

it('displays current settings read-only without edit controls when disabled', () => {
  const value = restDataSourceDraft({
    base_url: 'https://netbox.example.com',
    max_parallel: 2,
    headers: [{ name: 'Authorization', secret: true }],
    endpoints: [
      {
        path: '/devices',
        file: 'devices.json',
        pagination: { query_param: 'page', start_from: 0, increment_by: 50 },
      },
    ],
  });
  act(() =>
    root.render(
      <RESTDataSourceFields disabled onChange={vi.fn()} value={value} />,
    ),
  );

  expect(
    [...container.querySelectorAll('input, select')].every(
      (control) => (control as HTMLInputElement | HTMLSelectElement).disabled,
    ),
  ).toBe(true);
  for (const label of ['Add header', 'Add endpoint']) {
    expect(
      [...container.querySelectorAll('button')].some(
        (item) => item.textContent?.trim() === label,
      ),
    ).toBe(false);
  }
  expect(container.querySelector('[aria-label^="Remove"]')).toBeNull();
  expect(container.querySelector('input[type="password"]')).toHaveProperty(
    'placeholder',
    'Secret value hidden',
  );
});
