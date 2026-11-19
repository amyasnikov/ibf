/** @vitest-environment jsdom */

import { act, useState } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import {
  newBlockTemplateField,
  type BlockTemplateField,
} from '../../api/template-fields';
import {
  TemplateFieldEditor,
  TemplateFieldsView,
} from './template-field-editor';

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
        item_schema: {
          type: 'object',
          schema: [{ name: '', type: 'string', mode: 'required' }],
        },
      }),
    ]);
    expect(container.textContent).toContain('Add subfield');
  });

  it('shows nested schemas and field constraints in the read-only summary', () => {
    const fields: BlockTemplateField[] = [
      {
        ...newBlockTemplateField('object', { name: 'jopa' }),
        schema: [
          {
            name: 'param1',
            verbose_name: 'Parameter 1',
            description: 'The deployment region.',
            type: 'string',
            mode: 'required',
            default: 'eu-west-1',
            choices: ['eu-west-1', 'us-east-1'],
          },
        ],
      },
      {
        ...newBlockTemplateField('array', { name: 'jopa3' }),
        item_schema: {
          type: 'object',
          schema: [
            {
              name: 'param2',
              type: 'number',
              mode: 'optional',
              min: 2,
              max: 6,
            },
          ],
        },
      },
    ];
    act(() => root.render(<TemplateFieldsView fields={fields} />));

    expect(container.textContent).toContain('Object subfields');
    expect(container.textContent).toContain('Parameter 1');
    expect(container.textContent).toContain('param1');
    expect(container.textContent).toContain('The deployment region.');
    expect(container.textContent).toContain('Default: eu-west-1');
    expect(container.textContent).toContain('Choices: eu-west-1, us-east-1');
    expect(container.textContent).toContain('items: objects');
    expect(container.textContent).not.toContain('Item type');
    expect(container.textContent).toContain('Object item schema');
    expect(container.textContent).toContain('Minimum: 2');
    expect(container.textContent).toContain('Maximum: 6');
    expect(container.textContent).toContain('Values: Integers only');
  });
});

describe('TemplateFieldEditor number fields', () => {
  function numberInput(label: string) {
    return [...container.querySelectorAll('label')]
      .find((element) => element.textContent?.startsWith(label))
      ?.querySelector('input');
  }

  it('toggles floating-point values and the input step', () => {
    const onChange = vi.fn();
    act(() =>
      root.render(
        <Harness
          initial={[newBlockTemplateField('number', { name: 'ratio' })]}
          onChange={onChange}
        />,
      ),
    );
    openFirstField();

    expect(numberInput('Minimum')?.step).toBe('1');
    const toggle = numberInput('Allow floating-point values');
    expect(toggle?.checked).toBe(false);
    act(() => toggle?.click());

    expect(onChange).toHaveBeenLastCalledWith([
      expect.objectContaining({ name: 'ratio', type: 'number', float: true }),
    ]);
    expect(numberInput('Minimum')?.step).toBe('any');

    act(() => toggle?.click());
    expect(onChange).toHaveBeenLastCalledWith([
      expect.objectContaining({ float: undefined }),
    ]);
  });

  it('summarizes floating-point number fields', () => {
    act(() =>
      root.render(
        <TemplateFieldsView
          fields={[
            {
              ...newBlockTemplateField('number', { name: 'ratio' }),
              float: true,
            },
          ]}
        />,
      ),
    );

    expect(container.textContent).toContain('Floating-point');
  });
});

describe('TemplateFieldEditor context fields', () => {
  function selectLabelled(text: string) {
    return [...container.querySelectorAll('label')]
      .find((label) => label.textContent?.startsWith(text))
      ?.querySelector('select');
  }

  function inputLabelled(text: string) {
    return [...container.querySelectorAll('label')]
      .find((label) => label.textContent?.startsWith(text))
      ?.querySelector('input');
  }

  it('turns a field into an internal context field without metadata', () => {
    const onChange = vi.fn();
    act(() =>
      root.render(
        <Harness
          initial={[
            {
              name: 'region',
              type: 'string',
              mode: 'required',
              verbose_name: 'Context',
              description: 'Passed context',
            },
          ]}
          onChange={onChange}
        />,
      ),
    );
    openFirstField();
    const type = selectLabelled('Type');
    act(() => {
      if (!type) return;
      Object.getOwnPropertyDescriptor(
        HTMLSelectElement.prototype,
        'value',
      )?.set?.call(type, 'context');
      type.dispatchEvent(new Event('change', { bubbles: true }));
    });

    expect(onChange).toHaveBeenLastCalledWith([
      { name: 'ctx', type: 'context', mode: 'internal' },
    ]);
  });

  it('lets users alter the suggested context name', () => {
    const onChange = vi.fn();
    act(() =>
      root.render(
        <Harness
          initial={[newBlockTemplateField('string', { name: 'region' })]}
          onChange={onChange}
        />,
      ),
    );
    openFirstField();
    const type = selectLabelled('Type');
    act(() => {
      if (!type) return;
      Object.getOwnPropertyDescriptor(
        HTMLSelectElement.prototype,
        'value',
      )?.set?.call(type, 'context');
      type.dispatchEvent(new Event('change', { bubbles: true }));
    });
    expect(inputLabelled('Name')?.value).toBe('ctx');

    const name = inputLabelled('Name');
    act(() => {
      if (!name) return;
      Object.getOwnPropertyDescriptor(
        HTMLInputElement.prototype,
        'value',
      )?.set?.call(name, 'module_ctx');
      name.dispatchEvent(new Event('input', { bubbles: true }));
    });

    expect(onChange).toHaveBeenLastCalledWith([
      { name: 'module_ctx', type: 'context', mode: 'internal' },
    ]);
  });

  it('locks the mode and hides metadata for context fields', () => {
    act(() =>
      root.render(
        <Harness
          initial={[newBlockTemplateField('context', { name: 'ctx' })]}
          onChange={vi.fn()}
        />,
      ),
    );
    openFirstField();

    expect(container.textContent).not.toContain('Verbose name');
    expect(container.textContent).not.toContain('Description');
    expect(container.textContent).toContain('Users do not enter a value.');
    expect(selectLabelled('Mode')?.disabled).toBe(true);
    expect(selectLabelled('Mode')?.value).toBe('internal');
  });

  it('reports more than one context field in a template', () => {
    act(() =>
      root.render(
        <Harness
          initial={[
            newBlockTemplateField('context', { name: 'ctx' }),
            newBlockTemplateField('context', { name: 'module_ctx' }),
          ]}
          onChange={vi.fn()}
        />,
      ),
    );

    expect(container.textContent).toContain(
      'Only one context field is allowed per block template.',
    );
  });

  it('highlights the object attributes passed to the module', () => {
    act(() =>
      root.render(
        <Harness
          initial={[newBlockTemplateField('context', { name: 'ctx' })]}
          onChange={vi.fn()}
        />,
      ),
    );
    openFirstField();
    const options = [...container.querySelectorAll('p')].find((paragraph) =>
      paragraph.textContent?.includes('Users do not enter a value.'),
    );

    expect(options?.textContent).toContain('with block_name and deduplicator.');
    expect(
      [...(options?.querySelectorAll('code') ?? [])].map(
        (code) => code.textContent,
      ),
    ).toEqual(['block_name', 'deduplicator']);
  });

  it('summarizes context fields as values supplied by InfraBuffet', () => {
    act(() =>
      root.render(
        <TemplateFieldsView
          fields={[newBlockTemplateField('context', { name: 'ctx' })]}
        />,
      ),
    );

    expect(container.textContent).toContain('context');
    expect(container.textContent).toContain('internal');
    expect(container.textContent).toContain(
      'Block name and scope deduplicator',
    );
  });
});
