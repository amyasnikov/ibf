import { entityLabel } from '../../api/entity-links';
import type { AuditEntryBrief } from '../../api/types';
import type { StatusTone } from '../../components/status-badge';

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
  'datasource_sync',
] as const;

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
