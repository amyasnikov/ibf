import type { DataSource } from '../../api/types';
import { useCurrentUser } from '../auth/use-current-user';
import {
  canEditLocalDataFiles,
  canManageDataSource,
  dataSourceRole,
  type DataSourceRole,
} from './model';

export function useDataSourceAccess(source: DataSource | undefined): {
  role: DataSourceRole;
  canManage: boolean;
  canEditFiles: boolean;
} {
  const currentUser = useCurrentUser();
  const role = dataSourceRole(currentUser.data, source);
  return {
    role,
    canManage: canManageDataSource(role),
    canEditFiles: canEditLocalDataFiles(role, source?.type),
  };
}
