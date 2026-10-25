import { describe, expect, it } from 'vitest';

import {
  scopeDeduplicatorHint,
  scopeDeduplicatorInputProps,
} from './deduplication-hint';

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

describe('scopeDeduplicatorInputProps', () => {
  it('returns empty constraints without infra length', () => {
    expect(scopeDeduplicatorInputProps()).toEqual({});
  });

  it('returns matching min and max length', () => {
    expect(scopeDeduplicatorInputProps({ dedup_length: 5 })).toEqual({
      minLength: 5,
      maxLength: 5,
    });
  });
});
