import { describe, expect, it } from 'vitest';

import {
  canApply,
  diffTokens,
  diffScope,
  isAppliedPlan,
  jobDiffText,
  jobDiffFormat,
  jobHasDiff,
  jobLastLog,
} from './diff-apply';

describe('diff and apply workflow', () => {
  it('reads diff output without accepting another output shape', () => {
    expect(jobDiffText({ output: { text: 'plan' } })).toBe('plan');
    expect(jobDiffText({ output: { text: 42 } })).toBeUndefined();
    expect(jobDiffFormat({ output: { format: 'tf-plan' } })).toBe('tf-plan');
    expect(jobDiffFormat({ output: { format: 42 } })).toBeUndefined();
    expect(jobHasDiff({ output: { has_diff: true } })).toBe(true);
    expect(jobHasDiff({ output: { has_diff: false } })).toBe(false);
    expect(jobHasDiff({ output: { has_diff: 'true' } })).toBe(false);
  });

  it('highlights tf-plan actions while preserving the exact text', () => {
    const text = [
      'Terraform will perform the following actions:',
      '  + resource "test" "new" {',
      '      - obsolete = true',
      '      ~ size = "small" -> "large"',
      '  -/+ resource "test" "replacement" {',
      '  +/- resource "test" "other_replacement" {',
      '      value = "contains + and -> without being a change"',
      'Plan: 3 to add, 2 to change, 3 to destroy.',
      '',
    ].join('\n');
    const tokens = diffTokens('tf-plan', text);

    expect(tokens.map((token) => token.text).join('')).toBe(text);
    expect(tokens.filter((token) => token.tone === 'create')).toEqual([
      { text: '+ resource "test" "new" {', tone: 'create' },
      { text: '"large"', tone: 'create' },
      { text: '+', tone: 'create' },
      { text: '+', tone: 'create' },
      { text: '3 to add', tone: 'create' },
    ]);
    expect(tokens.filter((token) => token.tone === 'delete')).toEqual([
      { text: '- obsolete = true', tone: 'delete' },
      { text: '"small"', tone: 'delete' },
      { text: '-', tone: 'delete' },
      { text: '-', tone: 'delete' },
      { text: '3 to destroy', tone: 'delete' },
    ]);
    expect(tokens.filter((token) => token.tone === 'update')).toEqual([
      { text: '~', tone: 'update' },
      { text: ' -> ', tone: 'update' },
      { text: '/', tone: 'update' },
      { text: '/', tone: 'update' },
      { text: '2 to change', tone: 'update' },
    ]);
  });

  it('highlights OpenTofu plans while preserving the exact text', () => {
    const text = [
      'OpenTofu will perform the following actions:',
      '  + resource "test" "new" {',
      '      ~ size = "small" -> "large"',
      'Plan: 1 to add, 1 to change, 0 to destroy.',
      '',
    ].join('\n');
    const tokens = diffTokens('tf-plan', text);

    expect(tokens.map((token) => token.text).join('')).toBe(text);
    expect(tokens).toContainEqual({ text: '1 to add', tone: 'create' });
    expect(tokens).toContainEqual({ text: '1 to change', tone: 'update' });
    expect(tokens).toContainEqual({ text: '0 to destroy', tone: 'delete' });
    expect(tokens).toContainEqual({ text: '"large"', tone: 'create' });
    expect(tokens).toContainEqual({ text: '"small"', tone: 'delete' });
  });

  it('leaves missing and unsupported formats as raw text', () => {
    const text = '  + resource "test" "new" {}\n';

    expect(diffTokens(undefined, text)).toEqual([{ text }]);
    expect(diffTokens('pulumi-preview', text)).toEqual([{ text }]);
  });

  it('requires the exact confirmation and describes its scope', () => {
    expect(canApply('apply')).toBe(true);
    expect(canApply('Apply')).toBe(false);
    expect(diffScope({ arguments: { block_ids: [3, 7] } })).toBe(
      '2 selected Blocks',
    );
    expect(diffScope({ arguments: {} })).toBe('all Blocks');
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
