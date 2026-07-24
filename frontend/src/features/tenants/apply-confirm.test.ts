import { describe, expect, it } from 'vitest';

import { applyConfirmScope } from './apply-confirm';

describe('applyConfirmScope', () => {
  it('treats an empty selection as a full apply', () => {
    expect(applyConfirmScope([], 42)).toEqual({
      kind: 'full',
      totalCount: 42,
    });
  });

  it('lists names for partial applies of at most 10 blocks', () => {
    const names = Array.from({ length: 10 }, (_, index) => `block-${index}`);
    expect(applyConfirmScope(names, 120)).toEqual({
      kind: 'partial',
      selectedCount: 10,
      totalCount: 120,
      names,
    });
  });

  it('omits names for partial applies above 10 blocks', () => {
    const names = Array.from({ length: 11 }, (_, index) => `block-${index}`);
    expect(applyConfirmScope(names, 120)).toEqual({
      kind: 'partial',
      selectedCount: 11,
      totalCount: 120,
    });
  });
});
