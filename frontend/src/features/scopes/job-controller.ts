import { useMutation } from '@tanstack/react-query';

import type { EntityLink, ImportResource } from '../../api/types';
import { useTrackedJob } from '../jobs';
import {
  applyScopePlan,
  calculateScopeDiff,
  calculateScopeImport,
  importScopeResources,
  scopeKeys,
} from './api';

export function useScopeJob(scopeId: number, lockedByJob?: EntityLink | null) {
  const tracked = useTrackedJob(lockedByJob, [scopeKeys.all]);
  const mutation = useMutation({
    mutationFn: (
      request:
        | { kind: 'diff'; blockIds?: number[] }
        | { kind: 'apply_planned'; planJobId: number }
        | { kind: 'calc_import'; blockIds: number[] }
        | { kind: 'do_import'; resources: ImportResource[] },
    ) => {
      switch (request.kind) {
        case 'diff':
          return calculateScopeDiff(scopeId, request.blockIds);
        case 'apply_planned':
          return applyScopePlan(scopeId, request.planJobId);
        case 'calc_import':
          return calculateScopeImport(scopeId, request.blockIds);
        case 'do_import':
          return importScopeResources(scopeId, request.resources);
      }
    },
    onSuccess: tracked.track,
  });

  return {
    ...tracked,
    error: mutation.error ?? tracked.error,
    isActive: mutation.isPending || tracked.isActive,
    startApply: (planJobId: number) =>
      mutation.mutateAsync({ kind: 'apply_planned', planJobId }),
    startDiff: (blockIds?: number[]) =>
      mutation.mutateAsync({
        kind: 'diff',
        blockIds: blockIds?.length ? blockIds : undefined,
      }),
    startImportDiscovery: (blockIds: number[]) =>
      mutation.mutateAsync({ kind: 'calc_import', blockIds }),
    startImport: (resources: ImportResource[]) =>
      mutation.mutateAsync({ kind: 'do_import', resources }),
  };
}

export type ScopeJobController = ReturnType<typeof useScopeJob>;
