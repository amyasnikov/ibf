import { describe, expect, it } from 'vitest';

import {
  tenantDeduplicatorHint,
  tenantDeduplicatorInputProps,
} from './deduplication-hint';

describe('tenantDeduplicatorHint', () => {
  it('asks to select infra when settings are missing', () => {
    expect(tenantDeduplicatorHint()).toBe(
      'Select an infra to see deduplication rules.',
    );
  });

  it('describes prefix rules from infra settings', () => {
    expect(
      tenantDeduplicatorHint({ dedup_is_suffix: false, dedup_length: 3 }),
    ).toBe(
      'Added as a prefix to resource block names. Must be exactly 3 characters.',
    );
  });

  it('describes suffix rules from infra settings', () => {
    expect(
      tenantDeduplicatorHint({ dedup_is_suffix: true, dedup_length: 4 }),
    ).toBe(
      'Added as a suffix to resource block names. Must be exactly 4 characters.',
    );
  });
});

describe('tenantDeduplicatorInputProps', () => {
  it('returns empty constraints without infra length', () => {
    expect(tenantDeduplicatorInputProps()).toEqual({});
  });

  it('returns matching min and max length', () => {
    expect(tenantDeduplicatorInputProps({ dedup_length: 5 })).toEqual({
      minLength: 5,
      maxLength: 5,
    });
  });
});
