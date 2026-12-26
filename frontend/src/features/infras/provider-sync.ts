import type {
  DeletePreview,
  EntityLink,
  Job,
  ProviderSyncFieldBinding,
  ProviderSyncRule,
  ProviderSyncRuleRequest,
} from '../../api/types';
import type { ProviderValueSchema } from './provider-values-form';

export type SyncRuleDraft = {
  enabled: boolean;
  file: string;
  name_path: string;
  fields: Required<ProviderSyncFieldBinding>[];
};

type BlockerEntity = NonNullable<
  NonNullable<DeletePreview['preventing_deletion']>['entities']
>[number];

export type SyncRetained = {
  provider?: EntityLink;
  blockers: BlockerEntity[];
};

export type SyncTypeResult = {
  provider_type?: EntityLink;
  created: number;
  updated: number;
  unchanged: number;
  deleted: number;
  conflicts: string[];
  retained: SyncRetained[];
  error?: string;
};

function ruleRequest(rule: ProviderSyncRule): ProviderSyncRuleRequest {
  return {
    provider_type: rule.provider_type?.id,
    enabled: rule.enabled ?? false,
    file: rule.file ?? '',
    name_path: rule.name_path ?? '',
    fields: rule.fields ?? [],
  };
}

// The API replaces every rule on PATCH, so a change to one rule resends the
// others exactly as they were read.
export function rulesWith(
  rules: ProviderSyncRule[] | undefined,
  providerTypeId: number,
  draft: SyncRuleDraft,
): ProviderSyncRuleRequest[] {
  const next = { provider_type: providerTypeId, ...draft };
  const current = (rules ?? []).map(ruleRequest);
  const index = current.findIndex(
    (rule) => rule.provider_type === providerTypeId,
  );
  if (index < 0) return [...current, next];
  return current.map((rule, position) => (position === index ? next : rule));
}

export function rulesWithout(
  rules: ProviderSyncRule[] | undefined,
  providerTypeId: number,
): ProviderSyncRuleRequest[] {
  return (rules ?? [])
    .filter((rule) => rule.provider_type?.id !== providerTypeId)
    .map(ruleRequest);
}

// Required properties without a provider-type default need a binding.
export function unboundRequiredFields(
  schema: ProviderValueSchema | undefined,
  defaults: Record<string, unknown> | undefined,
  fields: ProviderSyncFieldBinding[],
): string[] {
  const bound = new Set(fields.map((field) => field.field_name));
  return (schema?.required ?? []).filter(
    (name) => !bound.has(name) && !Object.hasOwn(defaults ?? {}, name),
  );
}

export function ruleDraft(
  rule: ProviderSyncRule | undefined,
  schema: ProviderValueSchema | undefined,
  defaults: Record<string, unknown> | undefined,
): SyncRuleDraft {
  if (rule) {
    return {
      enabled: rule.enabled ?? false,
      file: rule.file ?? '',
      name_path: rule.name_path ?? '',
      fields: (rule.fields ?? []).map((field) => ({
        field_name: field.field_name ?? '',
        path: field.path ?? '',
      })),
    };
  }
  return {
    enabled: true,
    file: '',
    name_path: '/name',
    fields: unboundRequiredFields(schema, defaults, []).map((name) => ({
      field_name: name,
      path: `/${name.replaceAll('~', '~0').replaceAll('/', '~1')}`,
    })),
  };
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value);
}

function count(value: unknown): number {
  return typeof value === 'number' && Number.isFinite(value) ? value : 0;
}

function link(value: unknown): EntityLink | undefined {
  return isRecord(value) && typeof value.id === 'number'
    ? { id: value.id, name: typeof value.name === 'string' ? value.name : '' }
    : undefined;
}

function retained(value: unknown): SyncRetained[] {
  if (!Array.isArray(value)) return [];
  return value.filter(isRecord).map((item) => ({
    provider: link(item.provider),
    blockers: Array.isArray(item.blockers)
      ? (item.blockers.filter(isRecord) as BlockerEntity[])
      : [],
  }));
}

export function providerSyncResults(
  job: Job | undefined,
): SyncTypeResult[] | undefined {
  if (job?.workflow !== 'provider_sync') return undefined;
  const types = job.output?.provider_types;
  if (!Array.isArray(types)) return undefined;
  return types.filter(isRecord).map((item) => ({
    provider_type: link(item.provider_type),
    created: count(item.created),
    updated: count(item.updated),
    unchanged: count(item.unchanged),
    deleted: count(item.deleted),
    conflicts: Array.isArray(item.conflicts)
      ? item.conflicts.filter((name) => typeof name === 'string')
      : [],
    retained: retained(item.retained),
    error:
      typeof item.error === 'string' && item.error !== ''
        ? item.error
        : undefined,
  }));
}
