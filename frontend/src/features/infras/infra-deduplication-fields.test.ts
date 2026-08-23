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

  it('describes prefix rules from infra settings', () => {
    expect(
      scopeDeduplicatorHint({ dedup_is_suffix: false, dedup_length: 3 }),
    ).toBe(
      'Added as a prefix to resource block names. Must be exactly 3 characters.',
    );
  });

  it('describes suffix rules from infra settings', () => {
    expect(
      scopeDeduplicatorHint({ dedup_is_suffix: true, dedup_length: 4 }),
    ).toBe(
      'Added as a suffix to resource block names. Must be exactly 4 characters.',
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
