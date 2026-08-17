import { useMutation } from '@tanstack/react-query';

import type { EntityLink } from '../../api/types';
import { useTrackedJob } from '../jobs';
import { applyTenantPlan, calculateTenantDiff, tenantKeys } from './api';

export function useTenantJob(
  tenantId: number,
  lockedByJob?: EntityLink | null,
) {
  const tracked = useTrackedJob(lockedByJob, [tenantKeys.all]);
  const mutation = useMutation({
    mutationFn: (
      request:
        | { kind: 'diff'; blockIds?: number[] }
        | { kind: 'apply_planned'; planJobId: number },
    ) =>
      request.kind === 'diff'
        ? calculateTenantDiff(tenantId, request.blockIds)
        : applyTenantPlan(tenantId, request.planJobId),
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
  };
}

export type TenantJobController = ReturnType<typeof useTenantJob>;
