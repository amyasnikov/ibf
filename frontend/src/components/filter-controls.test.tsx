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

import { FilterDialog } from './filter-dialog';
import { SavedFilterTabs } from './saved-filter-tabs';

let container: HTMLDivElement;
let root: Root;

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
  container.remove();
});

it('shows edit and delete actions only on the active saved tab', () => {
  const select = vi.fn();
  const remove = vi.fn();
  const edit = vi.fn();
  const add = vi.fn();
  const save = vi.fn();
  const render = (active: number | 'custom') =>
    act(() =>
      root.render(
        <SavedFilterTabs
          active={active}
          label="Filters"
          items={[{ id: 7, name: 'Production', canDelete: true }]}
          onAdd={add}
          onSaveCustom={save}
          onDelete={remove}
          onEdit={edit}
          onSelect={select}
        />,
      ),
    );
  render('custom');
  expect(
    container.querySelector('[aria-label="Delete filter Production"]'),
  ).toBeNull();
  expect(
    container.querySelector('[aria-label="View or edit filter Production"]'),
  ).toBeNull();
  act(() =>
    [...container.querySelectorAll<HTMLButtonElement>('[role="tab"]')]
      .find((tab) => tab.textContent === 'Production')
      ?.click(),
  );
  act(() =>
    container
      .querySelector<HTMLButtonElement>('[aria-label="Save Custom filter"]')
      ?.click(),
  );
  render(7);
  expect(
    container.querySelector('[aria-label="Save Custom filter"]'),
  ).toBeNull();
  act(() =>
    container
      .querySelector<HTMLButtonElement>(
        '[aria-label="Delete filter Production"]',
      )
      ?.click(),
  );
  act(() =>
    container
      .querySelector<HTMLButtonElement>(
        '[aria-label="View or edit filter Production"]',
      )
      ?.click(),
  );
  act(() =>
    container
      .querySelector<HTMLButtonElement>('[aria-label="Add saved filter"]')
      ?.click(),
  );
  expect(remove).toHaveBeenCalledWith(7);
  expect(edit).toHaveBeenCalledWith(7);
  expect(add).toHaveBeenCalledTimes(1);
  expect(save).toHaveBeenCalledTimes(1);
});

it('applies and clears a draft without changing the initial value', () => {
  const apply = vi.fn();
  act(() =>
    root.render(
      <FilterDialog
        empty=""
        fields={(draft) => <span>{draft}</span>}
        initial="new"
        onApply={apply}
        onClose={vi.fn()}
        title="Filters"
      />,
    ),
  );
  const buttons = [
    ...document.querySelectorAll<HTMLButtonElement>('dialog button'),
  ];
  act(() => buttons.find((button) => button.textContent === 'Clear')?.click());
  expect(apply).toHaveBeenCalledWith('');
});
