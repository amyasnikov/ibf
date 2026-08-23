import type { Job } from '../../api/types';

export type DiffTone = 'create' | 'delete' | 'update';

export type DiffToken = {
  text: string;
  tone?: DiffTone;
};

export function jobDiffText(job: Job | undefined): string | undefined {
  return typeof job?.output?.text === 'string' ? job.output.text : undefined;
}

export function jobDiffFormat(job: Job | undefined): string | undefined {
  return typeof job?.output?.format === 'string'
    ? job.output.format
    : undefined;
}

function terraformLineTokens(line: string): DiffToken[] {
  const summary = line.match(
    /^(\s*Plan:\s*)(\d+ to add)(,\s*)(\d+ to change)(,\s*)(\d+ to destroy)(\.?)$/,
  );
  if (summary) {
    return [
      { text: summary[1] },
      { text: summary[2], tone: 'create' },
      { text: summary[3] },
      { text: summary[4], tone: 'update' },
      { text: summary[5] },
      { text: summary[6], tone: 'delete' },
      { text: summary[7] },
    ];
  }

  const replacement = line.match(/^(\s*)([-+])(\/)([-+])(?=\s)/);
  if (replacement && replacement[2] !== replacement[4]) {
    const prefixLength = replacement[1].length;
    const markerLength = replacement[0].length - prefixLength;
    return [
      { text: replacement[1] },
      {
        text: replacement[2],
        tone: replacement[2] === '+' ? 'create' : 'delete',
      },
      { text: replacement[3], tone: 'update' },
      {
        text: replacement[4],
        tone: replacement[4] === '+' ? 'create' : 'delete',
      },
      { text: line.slice(prefixLength + markerLength) },
    ];
  }

  const action = line.match(/^(\s*)([+~-])(?=\s)/);
  if (!action) return [{ text: line }];

  const prefixLength = action[1].length;
  const marker = action[2];
  if (marker !== '~') {
    return [
      { text: action[1] },
      {
        text: line.slice(prefixLength),
        tone: marker === '+' ? 'create' : 'delete',
      },
    ];
  }

  const rest = line.slice(prefixLength + 1);
  const equals = rest.indexOf(' = ');
  const arrow = rest.indexOf(' -> ', equals + 3);
  if (equals < 0 || arrow < 0) {
    return [
      { text: action[1] },
      { text: marker, tone: 'update' },
      { text: rest },
    ];
  }

  return [
    { text: action[1] },
    { text: marker, tone: 'update' },
    { text: rest.slice(0, equals + 3) },
    { text: rest.slice(equals + 3, arrow), tone: 'delete' },
    { text: rest.slice(arrow, arrow + 4), tone: 'update' },
    { text: rest.slice(arrow + 4), tone: 'create' },
  ];
}

export function diffTokens(
  format: string | undefined,
  text: string,
): DiffToken[] {
  if (format !== 'tf-plan') return [{ text }];

  return text
    .split(/(\r?\n)/)
    .flatMap((part) =>
      /^\r?\n$/.test(part) ? [{ text: part }] : terraformLineTokens(part),
    );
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
