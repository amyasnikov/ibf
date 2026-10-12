/** @vitest-environment jsdom */

import { act, useState } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import {
  newBlockTemplateField,
  type BlockTemplateField,
} from '../../api/template-fields';
import { TemplateFieldEditor } from './template-field-editor';

vi.mock('./api', () => ({}));

let container: HTMLDivElement;
let root: Root;

beforeEach(() => {
  container = document.createElement('div');
  document.body.append(container);
  root = createRoot(container);
  (
    globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }
  ).IS_REACT_ACT_ENVIRONMENT = true;
});

afterEach(() => {
  act(() => root.unmount());
  container.remove();
});

function Harness({
  initial,
  onChange,
}: {
  initial: BlockTemplateField[];
  onChange: (fields: BlockTemplateField[]) => void;
}) {
  const [fields, setFields] = useState(initial);
  return (
    <TemplateFieldEditor
      fields={fields}
      infraId={1}
      onChange={(next) => {
        setFields(next);
        onChange(next);
      }}
    />
  );
}

function openFirstField() {
  act(() => {
    container.querySelector<HTMLElement>('details summary')?.click();
  });
}

describe('TemplateFieldEditor container fields', () => {
  it('edits an object schema with ordered primitive subfields', () => {
    const onChange = vi.fn();
    act(() =>
      root.render(
        <Harness
          initial={[newBlockTemplateField('object', { name: 'settings' })]}
          onChange={onChange}
        />,
      ),
    );
    openFirstField();

    expect(container.textContent).toContain('Nested fields support strings');
    const add = [...container.querySelectorAll('button')].find((button) =>
      button.textContent?.includes('Add subfield'),
    );
    act(() => add?.click());

    expect(onChange).toHaveBeenLastCalledWith([
      expect.objectContaining({
        type: 'object',
        schema: [
          { name: '', type: 'string', mode: 'required' },
          { name: '', type: 'string', mode: 'required' },
        ],
      }),
    ]);
  });

  it('configures object items for an array', () => {
    const onChange = vi.fn();
    act(() =>
      root.render(
        <Harness
          initial={[newBlockTemplateField('array', { name: 'instances' })]}
          onChange={onChange}
        />,
      ),
    );
    openFirstField();
    const itemType = [...container.querySelectorAll('label')]
      .find((label) => label.textContent?.includes('Item type'))
      ?.querySelector('select');
    expect(itemType).toBeTruthy();
    act(() => {
      if (!itemType) return;
      Object.getOwnPropertyDescriptor(
        HTMLSelectElement.prototype,
        'value',
      )?.set?.call(itemType, 'object');
      itemType.dispatchEvent(new Event('change', { bubbles: true }));
    });

    expect(onChange).toHaveBeenLastCalledWith([
      expect.objectContaining({
        type: 'array',
        item_type: 'object',
        object_schema: [{ name: '', type: 'string', mode: 'required' }],
      }),
    ]);
    expect(container.textContent).toContain('Add subfield');
  });
});
