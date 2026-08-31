import { describe, expect, it } from 'vitest';

import { parseSecretOverrides } from './secret-overrides';

describe('parseSecretOverrides', () => {
  it('turns non-empty trimmed lines into override values', () => {
    expect(parseSecretOverrides(' /token\r\n\n/provider/*/password ')).toEqual([
      '/token',
      '/provider/*/password',
    ]);
  });
});
