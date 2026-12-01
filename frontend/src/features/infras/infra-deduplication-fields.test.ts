import { describe, expect, it } from 'vitest';

import { scopeDeduplicatorHint } from './deduplication-hint';

describe('scopeDeduplicatorHint', () => {
  it('asks to select infra when settings are missing', () => {
    expect(scopeDeduplicatorHint()).toBe(
      'Select an infra to see deduplication rules.',
    );
  });

  it('describes the exact length from infra settings', () => {
    expect(scopeDeduplicatorHint({ dedup_length: 4 })).toBe(
      'Must be exactly 4 characters.',
    );
  });
});
