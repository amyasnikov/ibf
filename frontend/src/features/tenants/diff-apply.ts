import type { Job } from '../../api/types';

export function jobDiffText(job: Job | undefined): string | undefined {
  return typeof job?.output?.text === 'string' ? job.output.text : undefined;
}

export function jobHasDiff(job: Job | undefined): boolean {
  return job?.output?.has_diff === true;
}

export function canApply(confirmation: string): boolean {
  return confirmation === 'apply';
}

export function isAppliedPlan(job: Job | undefined): boolean {
  return job?.workflow === 'apply_planned' && job.status === 'completed';
}

export function jobLastLog(job: Job | undefined) {
  return job?.logs?.at(-1);
}

export function diffScope(job: Job | undefined): string {
  const blockIds = job?.arguments?.block_ids;
  return Array.isArray(blockIds) && blockIds.length
    ? `${blockIds.length} selected Resource Blocks`
    : 'all Resource Blocks';
}
