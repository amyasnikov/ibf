import type { DataSource, DataSourceBrief, User } from '../../api/types';
import type { StatusTone } from '../../components/status-badge';
import {
  restDataSourceDraft,
  restDataSourceTypeValues,
  type RESTDataSourceDraft,
} from './rest';

export type DataSourceRole = 'Superuser' | 'Owner' | 'Read-only';

export const DATA_SOURCE_OWNER_ONLY_TOOLTIP =
  'Only the owning team can change this data source.';

export function dataSourceRole(
  user: User | undefined,
  source: DataSource | DataSourceBrief | undefined,
): DataSourceRole {
  if (user?.is_superuser) return 'Superuser';
  const ownerTeamId = source?.team?.id;
  if (
    ownerTeamId &&
    (user?.teams ?? []).some((team) => team.id === ownerTeamId)
  ) {
    return 'Owner';
  }
  return 'Read-only';
}

export function dataSourceTypeLabel(type: string | undefined): string {
  switch (type) {
    case 'local':
      return 'Local';
    case 'git':
      return 'Git';
    case 'rest':
      return 'REST';
    default:
      return 'Unknown';
  }
}

export function isSynchronizedDataSource(type: string | undefined): boolean {
  return type === 'git' || type === 'rest';
}

export function canManageDataSource(role: DataSourceRole): boolean {
  return role === 'Owner' || role === 'Superuser';
}

export function canEditLocalDataFiles(
  role: DataSourceRole,
  sourceType: string | undefined,
): boolean {
  return canManageDataSource(role) && sourceType === 'local';
}

export function dataSourceRoleTone(role: DataSourceRole): StatusTone {
  if (role === 'Superuser') return 'info';
  if (role === 'Owner') return 'success';
  return 'neutral';
}

function record(value: unknown): Record<string, unknown> {
  return value && typeof value === 'object' && !Array.isArray(value)
    ? (value as Record<string, unknown>)
    : {};
}

function stringValue(values: Record<string, unknown>, key: string): string {
  return typeof values[key] === 'string' ? values[key] : '';
}

export function buildDataSourceTypeValues(
  type: string,
  data: FormData,
  restDraft: RESTDataSourceDraft,
  editing: boolean,
): Record<string, unknown> {
  if (type === 'git') {
    const password = String(data.get('password') ?? '');
    return {
      url: String(data.get('url') ?? '').trim(),
      branch: String(data.get('branch') ?? '').trim(),
      username: String(data.get('username') ?? '').trim(),
      // On edit, omit an empty password so the existing secret is kept.
      ...(editing && password === '' ? {} : { password }),
      include_patterns: String(data.get('include_patterns') ?? '')
        .split('\n')
        .map((item) => item.trim())
        .filter(Boolean),
    };
  }
  if (type === 'rest') {
    return restDataSourceTypeValues(restDraft, editing);
  }
  return {};
}

export function dataSourceTypeValuesEqual(
  source: DataSource,
  next: Record<string, unknown>,
): boolean {
  if (source.type === 'git') {
    const values = record(source.type_values);
    const currentPatterns = Array.isArray(values.include_patterns)
      ? values.include_patterns
      : [];
    return (
      next.url === stringValue(values, 'url') &&
      next.branch === stringValue(values, 'branch') &&
      next.username === stringValue(values, 'username') &&
      (next.password === undefined || next.password === '') &&
      JSON.stringify(next.include_patterns ?? []) ===
        JSON.stringify(currentPatterns)
    );
  }
  if (source.type === 'rest') {
    const current = restDataSourceTypeValues(
      restDataSourceDraft(source.type_values),
      true,
    );
    return JSON.stringify(current) === JSON.stringify(next);
  }
  return true;
}
