import { entityLabel } from '../../api/entity-links';
import type { AuditEntryBrief } from '../../api/types';
import type { StatusTone } from '../../components/status-badge';
import type { AuditSource } from './api';

export const auditActions = ['create', 'update', 'delete', 'execute'] as const;

export const auditObjectTypes = [
  'block',
  'block_template',
  'infra_scope',
  'infra',
  'provider',
  'provider_type',
  'data_source',
  'data_file',
] as const;

export const auditWorkflows = [
  'apply_planned',
  'do_import',
  'provider_type_schema_sync',
  'provider_sync',
  'datasource_sync',
] as const;

export type AuditSourceOptions = {
  actions: readonly string[];
  // Object type and workflow filter choices; empty hides the filter.
  objectTypes: readonly string[];
  workflows: readonly string[];
  jobFilter: boolean;
  actorFilter: boolean;
  contextFilters: boolean;
  objectColumn: boolean;
  contextColumn: boolean;
  jobColumn: boolean;
};

const allOptions: AuditSourceOptions = {
  actions: auditActions,
  objectTypes: auditObjectTypes,
  workflows: auditWorkflows,
  jobFilter: true,
  actorFilter: true,
  contextFilters: false,
  objectColumn: true,
  contextColumn: true,
  jobColumn: true,
};

// A single object's list: the object and context are always the same.
const singleObjectOptions: AuditSourceOptions = {
  actions: [],
  objectTypes: [],
  workflows: [],
  jobFilter: false,
  actorFilter: true,
  contextFilters: false,
  objectColumn: false,
  contextColumn: false,
  jobColumn: false,
};

// Lists returned by a source contain only some entry kinds, so filters and
// columns that cannot narrow or vary the result are hidden.
export function auditSourceOptions(source: AuditSource): AuditSourceOptions {
  switch (source.kind) {
    case 'block':
      // Block lists hold only the block's own changes, with no workflow runs.
      return {
        ...singleObjectOptions,
        actions: ['create', 'update', 'delete'],
      };
    case 'object':
      // An entity's list has no toolbar, and only provider types have
      // workflow runs (schema syncs).
      return {
        ...singleObjectOptions,
        jobColumn: source.entityType === 'provider_type',
      };
    case 'scope':
      // Scope lists hold block changes and scope executions, so the action
      // filter already separates them and the context is always the scope.
      return {
        ...allOptions,
        objectTypes: [],
        workflows: ['apply_planned', 'do_import'],
        contextColumn: false,
      };
    case 'infra':
      // Infra lists hold the infra's own entities and workflow runs; the team
      // route cannot narrow by scope or team, so there are no context filters.
      return {
        ...allOptions,
        objectTypes: auditObjectTypes.filter(
          (type) => type !== 'data_source' && type !== 'data_file',
        ),
        workflows: [
          'apply_planned',
          'do_import',
          'provider_type_schema_sync',
          'provider_sync',
        ],
      };
    case 'datasource':
      // Data source lists hold the source's own changes, its manual file
      // changes, and its syncs; the execute action already selects the only
      // workflow, and the context is always the data source.
      return {
        ...allOptions,
        objectTypes: ['data_source', 'data_file'],
        workflows: [],
        contextColumn: false,
      };
    case 'global':
      return { ...allOptions, contextFilters: true };
    case 'team':
      return allOptions;
    case 'user':
      return { ...allOptions, actorFilter: false, contextFilters: true };
  }
}

const objectTypeLabels: Record<string, string> = {
  block: 'Block',
  block_template: 'Block template',
  infra_scope: 'Scope',
  infra: 'Infra',
  provider: 'Provider',
  provider_type: 'Provider type',
  data_source: 'Data source',
  data_file: 'Data file',
  team: 'Team',
};

const pastTense: Record<string, string> = {
  create: 'Created',
  update: 'Updated',
  delete: 'Deleted',
  execute: 'Executed',
};

export function actionTone(action: string | undefined): StatusTone {
  if (action === 'create') return 'success';
  if (action === 'update') return 'warning';
  if (action === 'delete') return 'danger';
  if (action === 'execute') return 'info';
  return 'neutral';
}

export function actionLabel(action: string | undefined): string {
  return action ? action.charAt(0).toUpperCase() + action.slice(1) : 'Unknown';
}

export function objectTypeLabel(entity: string | undefined): string {
  if (!entity) return 'Entity';
  return objectTypeLabels[entity] ?? entityLabel(entity);
}

export function workflowLabel(workflow: string | undefined): string {
  return workflow?.replaceAll('_', ' ') ?? 'Unknown';
}

export function auditEntryTitle(entry: AuditEntryBrief): string {
  const object = entry.object;
  const name = object?.name?.trim() || (object?.id ? `#${object.id}` : '');
  if (entry.action === 'execute') {
    const workflow = workflowLabel(entry.job?.workflow);
    return name ? `Executed ${workflow} on ${name}` : `Executed ${workflow}`;
  }
  const verb = pastTense[entry.action ?? ''] ?? actionLabel(entry.action);
  const type = objectTypeLabel(object?.entity_type).toLowerCase();
  return [verb, type, name].filter(Boolean).join(' ');
}
