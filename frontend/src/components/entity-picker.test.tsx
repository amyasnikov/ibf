/** @vitest-environment jsdom */

import { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { StrictMode } from 'react';
import TomSelect from 'tom-select';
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

import { queryClient } from '../app/query-client';
import {
  ENTITY_PICKER_PAGE_SIZE,
  EntityPicker,
  type EntityPickerProps,
} from './entity-picker';

type SelectWithPicker = HTMLSelectElement & { tomselect: TomSelect };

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
  vi.useFakeTimers();
  queryClient.clear();
  container = document.createElement('div');
  document.body.append(container);
  root = createRoot(container);
});

afterEach(() => {
  act(() => root.unmount());
  container.remove();
  queryClient.clear();
  vi.useRealTimers();
});

function renderPicker(props: EntityPickerProps, strict = false) {
  const control = (
    <form>
      <EntityPicker {...props} />
    </form>
  );
  act(() => {
    root.render(strict ? <StrictMode>{control}</StrictMode> : control);
  });
  const select = container.querySelector('select') as SelectWithPicker;
  return { picker: select.tomselect, select };
}

async function finishDebounce() {
  await act(async () => {
    await vi.advanceTimersByTimeAsync(300);
  });
}

describe('EntityPicker', () => {
  it('loads ten-item pages, appends, de-duplicates, and resets search', async () => {
    const loadOptions = vi.fn(async (query: string, page: number) => ({
      options:
        page === 1
          ? Array.from({ length: ENTITY_PICKER_PAGE_SIZE }, (_, index) => ({
              value: index + 1,
              label: `${query || 'item'} ${index + 1}`,
            }))
          : page === 2
            ? [
                { value: 10, label: 'duplicate' },
                ...Array.from({ length: 9 }, (_, index) => ({
                  value: index + 11,
                  label: `item ${index + 11}`,
                })),
              ]
            : [{ value: 20, label: 'item 20' }],
      lastPage: page === 3,
    }));
    const { picker } = renderPicker({
      loadOptions,
      queryKey: ['test', 'pagination'],
      required: true,
      selectedOption: { value: 99, label: 'Existing selection' },
      value: 99,
    });

    picker.focus();
    await finishDebounce();
    expect(loadOptions).toHaveBeenLastCalledWith(
      '',
      1,
      expect.any(AbortSignal),
    );
    expect(picker.options['99'].label).toBe('Existing selection');
    expect(
      picker.dropdown_content.querySelector('.loading-more-results'),
    ).not.toBeNull();

    const options = picker.selectable();
    picker.setActiveOption(options[options.length - 2] as HTMLElement, false);
    picker.control_input.dispatchEvent(
      new KeyboardEvent('keydown', {
        bubbles: true,
        key: 'ArrowDown',
        keyCode: 40,
      }),
    );
    await act(async () => Promise.resolve());
    expect(picker.settings.shouldLoadMore()).toBe(true);
    await finishDebounce();

    expect(loadOptions).toHaveBeenLastCalledWith(
      '',
      2,
      expect.any(AbortSignal),
    );
    expect(
      Object.values(picker.options).filter((item) => item.value === 10),
    ).toHaveLength(1);
    expect(picker.options['11'].label).toBe('item 11');

    Object.defineProperties(picker.dropdown_content, {
      clientHeight: { configurable: true, value: 100 },
      scrollHeight: { configurable: true, value: 200 },
      scrollTop: { configurable: true, value: 100 },
    });
    picker.dropdown_content.dispatchEvent(new Event('scroll'));
    await finishDebounce();

    expect(loadOptions).toHaveBeenLastCalledWith(
      '',
      3,
      expect.any(AbortSignal),
    );
    expect(picker.options['20'].label).toBe('item 20');
    expect(
      picker.dropdown_content.querySelector('.no-more-results'),
    ).not.toBeNull();

    picker.control_input.value = 'beta';
    picker.control_input.dispatchEvent(new Event('input', { bubbles: true }));
    await finishDebounce();
    expect(loadOptions).toHaveBeenLastCalledWith(
      'beta',
      1,
      expect.any(AbortSignal),
    );
    expect(picker.options['99'].label).toBe('Existing selection');
  });

  it('keeps native form behavior and renders disabled, clear, and error states', async () => {
    const onValueChange = vi.fn();
    const { picker, select } = renderPicker({
      'aria-label': 'Owner',
      loadOptions: async () => {
        throw new Error('Picker unavailable');
      },
      name: 'owner',
      onValueChange,
      queryKey: ['test', 'states'],
      selectedOption: { value: 7, label: 'Owner seven' },
      value: 7,
    });

    expect(new FormData(select.form!).get('owner')).toBe('7');
    picker.focus();
    await finishDebounce();
    expect(picker.dropdown_content.textContent).toContain('Picker unavailable');

    picker.clear();
    expect(select.value).toBe('');
    expect(new FormData(select.form!).get('owner')).toBe('');
    expect(onValueChange).toHaveBeenLastCalledWith(undefined);

    act(() => {
      root.render(
        <EntityPicker
          aria-label="Owner"
          disabled
          name="owner"
          options={[{ value: 7, label: 'Owner seven' }]}
          required
        />,
      );
    });
    const disabled = container.querySelector('select') as SelectWithPicker;
    expect(disabled.required).toBe(true);
    expect(disabled.disabled).toBe(true);
    expect(disabled.tomselect.isDisabled).toBe(true);

    act(() => {
      root.render(
        <EntityPicker
          aria-label="Required owner"
          options={[{ value: 7, label: 'Owner seven' }]}
          required
        />,
      );
    });
    const required = container.querySelector('select') as SelectWithPicker;
    expect(required.value).toBe('');
    expect(required.checkValidity()).toBe(false);
  });

  it('clears a required selection with the clear button', () => {
    const onValueChange = vi.fn();
    const { picker, select } = renderPicker({
      name: 'owner',
      onValueChange,
      options: [{ value: 7, label: 'Owner seven' }],
      required: true,
      value: 7,
    });
    const clearButton = picker.control.querySelector(
      '.clear-button',
    ) as HTMLElement;

    expect(clearButton.title).toBe('Clear selection');
    act(() => clearButton.click());

    expect(select.value).toBe('');
    expect(select.checkValidity()).toBe(false);
    expect(new FormData(select.form!).get('owner')).toBe('');
    expect(onValueChange).toHaveBeenLastCalledWith(undefined);
  });

  it('initializes only one control in Strict Mode and cleans it up', () => {
    renderPicker(
      {
        options: [{ value: 1, label: 'One' }],
      },
      true,
    );
    expect(container.querySelectorAll('.ts-wrapper')).toHaveLength(1);
    act(() => root.unmount());
    expect(container.querySelectorAll('.ts-wrapper')).toHaveLength(0);
    root = createRoot(container);
  });

  it('renders an empty state when the API has no options', async () => {
    const { picker } = renderPicker({
      loadOptions: async () => ({ lastPage: true, options: [] }),
      queryKey: ['test', 'empty'],
    });
    picker.focus();
    await finishDebounce();
    expect(picker.dropdown_content.querySelector('.no-results')).not.toBeNull();
  });
});
