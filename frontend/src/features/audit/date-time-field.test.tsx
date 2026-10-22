/** @vitest-environment jsdom */
import { act, useState } from 'react';
import { createRoot } from 'react-dom/client';
import { expect, it, vi } from 'vitest';

import { DateTimeField } from './date-time-field';

function Harness({ initial = '' }: { initial?: string }) {
  const [value, setValue] = useState(initial);
  return (
    <>
      <DateTimeField
        defaultTime="23:59"
        label="Created before"
        onChange={setValue}
        value={value}
      />
      <output>{value}</output>
    </>
  );
}

it('picks dates from an English calendar and accepts typed 24-hour times', async () => {
  vi.useFakeTimers();
  vi.setSystemTime(new Date(2028, 0, 31, 12));
  const environment = globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean };
  const previous = environment.IS_REACT_ACT_ENVIRONMENT;
  environment.IS_REACT_ACT_ENVIRONMENT = true;
  const container = document.createElement('div');
  document.body.append(container);
  const root = createRoot(container);
  try {
    await act(async () => root.render(<Harness />));
    const field = container.querySelector<HTMLInputElement>('input')!;
    const value = () => container.querySelector('output')!.textContent;
    const button = (label: string) =>
      container.querySelector<HTMLButtonElement>(
        `button[aria-label="${label}"]`,
      )!;
    const edit = async (text: string) => {
      await act(async () => {
        Object.getOwnPropertyDescriptor(
          HTMLInputElement.prototype,
          'value',
        )!.set!.call(field, text);
        field.dispatchEvent(new Event('input', { bubbles: true }));
      });
    };

    expect(field.type).toBe('text');
    await act(async () => button('Choose created before date').click());
    expect(container.textContent).toContain('January 2028');
    expect(container.textContent).toContain('SunMonTueWedThuFriSat');
    await act(async () => button('January 15, 2028').click());
    expect(field.value).toBe('2028-01-15 23:59');
    expect(value()).toBe('2028-01-15T23:59');

    await edit('2028-02-29 08:30');
    expect(field.checkValidity()).toBe(true);
    expect(value()).toBe('2028-02-29T08:30');
    await act(async () => button('Choose created before date').click());
    expect(container.textContent).toContain('February 2028');
    await act(async () => button('February 3, 2028').click());
    expect(value()).toBe('2028-02-03T08:30');

    await edit('2028-02-30');
    expect(field.checkValidity()).toBe(false);
    expect(value()).toBe('2028-02-03T08:30');
    await edit('');
    expect(field.checkValidity()).toBe(true);
    expect(value()).toBe('');
  } finally {
    await act(async () => root.unmount());
    container.remove();
    environment.IS_REACT_ACT_ENVIRONMENT = previous;
    vi.useRealTimers();
  }
});
