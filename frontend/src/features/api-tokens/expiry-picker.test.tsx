/** @vitest-environment jsdom */
import { act } from 'react';
import { createRoot } from 'react-dom/client';
import { expect, it, vi } from 'vitest';
import { ExpiryPicker } from './expiry-picker';

it('supports editing, an English popup, leap days, Never, and popup dismissal', async () => {
  vi.useFakeTimers();
  vi.setSystemTime(new Date(2028, 0, 31, 12));
  const environment = globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean };
  const previous = environment.IS_REACT_ACT_ENVIRONMENT;
  environment.IS_REACT_ACT_ENVIRONMENT = true;
  const container = document.createElement('div');
  document.body.append(container);
  const root = createRoot(container);
  try {
    await act(async () => root.render(<ExpiryPicker />));
    const field =
      container.querySelector<HTMLInputElement>('input[type="text"]')!;
    const value = () =>
      container.querySelector<HTMLInputElement>('input[name="expires_at"]')!
        .value;
    const popup = () =>
      container.querySelector('[aria-label="Expiration date"]');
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
    expect(field.placeholder).toBe('Never expires');
    expect(value()).toBe('');
    expect(popup()).toBeNull();
    expect(container.querySelector('input[type="radio"]')).toBeNull();
    await act(async () => button('Choose expiration date').click());
    expect(container.textContent).toContain('January 2028');
    await act(async () => button('Next month').click());
    expect(container.textContent).toContain('February 2028');
    expect(container.textContent).toContain('SunMonTueWedThuFriSat');
    await act(async () => button('February 29, 2028').click());
    expect(field.value).toBe('2028-02-29');
    expect(value()).toBe(new Date(2028, 2, 1).toISOString());
    expect(popup()).toBeNull();
    await edit('2028-02-30');
    expect(field.checkValidity()).toBe(false);
    await edit('2028-03-15');
    expect(field.checkValidity()).toBe(true);
    expect(value()).toBe(new Date(2028, 2, 16).toISOString());
    await act(async () => button('Choose expiration date').click());
    await act(async () =>
      Array.from(container.querySelectorAll('button'))
        .find((item) => item.textContent === 'Never expires')!
        .click(),
    );
    expect(field.value).toBe('');
    expect(value()).toBe('');
    expect(popup()).toBeNull();
    await act(async () => button('Choose expiration date').click());
    await act(async () =>
      field.dispatchEvent(
        new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }),
      ),
    );
    expect(popup()).toBeNull();
    await act(async () => button('Choose expiration date').click());
    await act(async () =>
      document.body.dispatchEvent(new Event('pointerdown', { bubbles: true })),
    );
    expect(popup()).toBeNull();
  } finally {
    await act(async () => root.unmount());
    container.remove();
    environment.IS_REACT_ACT_ENVIRONMENT = previous;
    vi.useRealTimers();
  }
});
