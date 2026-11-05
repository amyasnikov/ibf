/** @vitest-environment jsdom */

import { act, useState } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import {
  afterAll,
  afterEach,
  beforeAll,
  beforeEach,
  describe,
  expect,
  it,
} from 'vitest';

import { SecretInput } from './secret-input';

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

function Controlled() {
  const [value, setValue] = useState('');
  return (
    <SecretInput
      onChange={(event) => setValue(event.target.value)}
      revealLabel="password"
      value={value}
    />
  );
}

function input() {
  return container.querySelector('input') as HTMLInputElement;
}

function button() {
  return container.querySelector('button');
}

function type(value: string) {
  const setter = Object.getOwnPropertyDescriptor(
    HTMLInputElement.prototype,
    'value',
  )?.set;
  act(() => {
    setter?.call(input(), value);
    input().dispatchEvent(new Event('input', { bubbles: true }));
  });
}

function pointer(name: 'pointerdown' | 'pointerup') {
  act(() => {
    button()?.dispatchEvent(new MouseEvent(name, { bubbles: true, button: 0 }));
  });
}

describe('SecretInput', () => {
  it('shows the reveal button only when a value is entered', () => {
    act(() => root.render(<Controlled />));
    expect(input().type).toBe('password');
    expect(button()).toBeNull();

    type('s3cret');
    expect(button()?.getAttribute('aria-label')).toBe(
      'Hold to reveal password',
    );

    type('');
    expect(button()).toBeNull();
  });

  it('reveals the value only while the button is held', () => {
    act(() => root.render(<Controlled />));
    type('s3cret');

    pointer('pointerdown');
    expect(input().type).toBe('text');
    pointer('pointerup');
    expect(input().type).toBe('password');

    act(() => {
      button()?.dispatchEvent(
        new KeyboardEvent('keydown', { bubbles: true, key: ' ' }),
      );
    });
    expect(input().type).toBe('text');
    act(() => {
      button()?.dispatchEvent(
        new KeyboardEvent('keyup', { bubbles: true, key: ' ' }),
      );
    });
    expect(input().type).toBe('password');
  });

  it('tracks uncontrolled values', () => {
    act(() => root.render(<SecretInput name="password" />));
    expect(button()).toBeNull();
    type('s3cret');
    expect(button()).not.toBeNull();
  });
});
