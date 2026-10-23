import { parseDateValue } from '../../components/calendar';
import type { AuditSource } from './api';
import { auditSourceOptions } from './model';

export type AuditFilterDraft = {
  search: string;
  actions: string[];
  objectTypes: string[];
  actors: number[];
  workflows: string[];
  jobs: string;
  createdAfter: string;
  createdBefore: string;
  contextScope?: number;
  contextInfra?: number;
  contextTeam?: number;
};

const commonKeys = [
  'action',
  'object_type',
  'actor',
  'workflow',
  'job',
  'created_after',
  'created_before',
] as const;

const contextKeys = ['context_scope', 'context_infra', 'context_team'] as const;

export const emptyAuditFilter: AuditFilterDraft = {
  search: '',
  actions: [],
  objectTypes: [],
  actors: [],
  workflows: [],
  jobs: '',
  createdAfter: '',
  createdBefore: '',
};

export function auditFilterKeys(source: AuditSource): readonly string[] {
  const options = auditSourceOptions(source);
  return [
    ...commonKeys.filter((key) => {
      if (key === 'object_type') return options.objectTypes.length > 0;
      if (key === 'workflow') return options.workflows.length > 0;
      if (key === 'job') return options.jobFilter;
      return true;
    }),
    ...(options.contextFilters ? contextKeys : []),
  ];
}

export function auditCriteria(
  params: URLSearchParams,
  source: AuditSource,
): URLSearchParams {
  const result = new URLSearchParams();
  for (const key of auditFilterKeys(source)) {
    for (const value of params.getAll(key)) result.append(key, value);
  }
  return result;
}

export function parseIds(value: string): number[] {
  return value
    .split(/[\s,]+/)
    .map(Number)
    .filter((id) => Number.isInteger(id) && id > 0);
}

function positiveId(value: string | null): number | undefined {
  const id = Number(value);
  return Number.isInteger(id) && id > 0 ? id : undefined;
}

function pad(value: number): string {
  return String(value).padStart(2, '0');
}

// Converts an RFC 3339 instant to the browser-local `datetime-local` format.
export function toLocalInput(value: string | null): string {
  if (!value) return '';
  const date = new Date(value);
  if (Number.isNaN(date.valueOf())) return '';
  return (
    `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}` +
    `T${pad(date.getHours())}:${pad(date.getMinutes())}`
  );
}

export function fromLocalInput(value: string): string | undefined {
  if (!value) return undefined;
  const date = new Date(value);
  return Number.isNaN(date.valueOf()) ? undefined : date.toISOString();
}

const textPattern = /^(\d{4}-\d{2}-\d{2})(?:[ T]([01]\d|2[0-3]):([0-5]\d))?$/;

// Parses `YYYY-MM-DD[ HH:mm]` into the `YYYY-MM-DDTHH:mm` draft value.
export function parseDateTimeText(
  text: string,
  defaultTime: string,
): string | undefined {
  const match = textPattern.exec(text.trim());
  if (!match || !parseDateValue(match[1])) return undefined;
  const time = match[2] ? `${match[2]}:${match[3]}` : defaultTime;
  return `${match[1]}T${time}`;
}

export function auditFilterDraft(
  criteria: URLSearchParams,
  search = '',
): AuditFilterDraft {
  return {
    search,
    actions: criteria.getAll('action'),
    objectTypes: criteria.getAll('object_type'),
    actors: criteria.getAll('actor').map(Number).filter(Boolean),
    workflows: criteria.getAll('workflow'),
    jobs: criteria.getAll('job').join(', '),
    createdAfter: toLocalInput(criteria.get('created_after')),
    createdBefore: toLocalInput(criteria.get('created_before')),
    contextScope: positiveId(criteria.get('context_scope')),
    contextInfra: positiveId(criteria.get('context_infra')),
    contextTeam: positiveId(criteria.get('context_team')),
  };
}

export function auditFilterParams(
  draft: AuditFilterDraft,
  source: AuditSource,
): URLSearchParams {
  const result = new URLSearchParams();
  const append = (key: string, values: readonly (string | number)[]) => {
    for (const value of values) result.append(key, String(value));
  };
  append('action', draft.actions);
  const options = auditSourceOptions(source);
  if (options.objectTypes.length > 0) append('object_type', draft.objectTypes);
  append('actor', draft.actors);
  if (options.workflows.length > 0) append('workflow', draft.workflows);
  if (options.jobFilter) append('job', parseIds(draft.jobs));
  const after = fromLocalInput(draft.createdAfter);
  if (after) result.set('created_after', after);
  const before = fromLocalInput(draft.createdBefore);
  if (before) result.set('created_before', before);
  if (options.contextFilters) {
    if (draft.contextScope)
      result.set('context_scope', String(draft.contextScope));
    if (draft.contextInfra)
      result.set('context_infra', String(draft.contextInfra));
    if (draft.contextTeam)
      result.set('context_team', String(draft.contextTeam));
  }
  return result;
}

export function activeAuditFilterCount(criteria: URLSearchParams): number {
  return new Set(criteria.keys()).size;
}

export type AuditFilterChip = {
  // The search param keys one removal clears.
  keys: string[];
  label: string;
  values: string[];
};

const chipLabels: Record<string, string> = {
  q: 'Search',
  action: 'Action',
  object_type: 'Object type',
  actor: 'Actor',
  workflow: 'Workflow',
  job: 'Job',
  created_after: 'Created after',
  created_before: 'Created before',
  context_team: 'Team',
  context_infra: 'Infra',
  context_scope: 'Scope',
};

// One chip per applied filter, with all its values, in the order of the dialog.
export function activeAuditFilterChips(
  criteria: URLSearchParams,
  q: string,
): AuditFilterChip[] {
  const chips: AuditFilterChip[] = [];
  if (q) chips.push({ keys: ['q'], label: chipLabels.q, values: [q] });
  for (const key of Object.keys(chipLabels)) {
    const values = criteria.getAll(key);
    if (key !== 'q' && values.length > 0) {
      chips.push({ keys: [key], label: chipLabels[key], values });
    }
  }
  return chips;
}
