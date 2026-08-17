import { describe, expect, it } from 'vitest';

import {
  canApply,
  diffScope,
  isAppliedPlan,
  jobDiffText,
  jobHasDiff,
  jobLastLog,
} from './diff-apply';

describe('diff and apply workflow', () => {
  it('reads diff output without accepting another output shape', () => {
    expect(jobDiffText({ output: { text: 'plan' } })).toBe('plan');
    expect(jobDiffText({ output: { text: 42 } })).toBeUndefined();
    expect(jobHasDiff({ output: { has_diff: true } })).toBe(true);
    expect(jobHasDiff({ output: { has_diff: false } })).toBe(false);
    expect(jobHasDiff({ output: { has_diff: 'true' } })).toBe(false);
  });

  it('requires the exact confirmation and describes its scope', () => {
    expect(canApply('apply')).toBe(true);
    expect(canApply('Apply')).toBe(false);
    expect(diffScope({ arguments: { block_ids: [3, 7] } })).toBe(
      '2 selected Resource Blocks',
    );
    expect(diffScope({ arguments: {} })).toBe('all Resource Blocks');
  });

  it('marks only a completed apply as applied', () => {
    expect(
      isAppliedPlan({ workflow: 'apply_planned', status: 'completed' }),
    ).toBe(true);
    expect(isAppliedPlan({ workflow: 'apply_planned', status: 'failed' })).toBe(
      false,
    );
  });

  it('returns the last job log entry when one exists', () => {
    expect(
      jobLastLog({ logs: [{ message: 'first' }, { message: 'failure' }] }),
    ).toEqual({ message: 'failure' });
    expect(jobLastLog({})).toBeUndefined();
  });
});
