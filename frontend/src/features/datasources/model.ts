import type { DataSource, DataSourceListItem, User } from '../../api/types';
import type { StatusTone } from '../../components/status-badge';

export type DataSourceRole = 'Superuser' | 'Owner' | 'Read-only';

export const DATA_SOURCE_OWNER_ONLY_TOOLTIP =
  'Only the owning team can change this data source.';

export function dataSourceRole(
  user: User | undefined,
  source: DataSource | DataSourceListItem | undefined,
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
