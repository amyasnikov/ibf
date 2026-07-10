import { useEffect, useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';

import { ApiRequestError } from '../../api/client';
import type { Job } from '../../api/types';
import { getJob, jobKey, scheduleTenantJob, tenantKeys } from './api';

export type TenantJobKind = 'apply' | 'calcdiff';

export type TenantJobController = {
  error: unknown;
  isActive: boolean;
  job: Job | undefined;
  start: (kind: TenantJobKind, blockIds?: number[]) => Promise<Job>;
};

function storageKey(tenantId: number): string {
  return `iacinator:tenant:${tenantId}:active-job`;
}

function storedJob(tenantId: number): number | undefined {
  const value = window.sessionStorage.getItem(storageKey(tenantId));
  const parsed = Number(value);
  return Number.isInteger(parsed) && parsed > 0 ? parsed : undefined;
}

function terminal(status: string | undefined): boolean {
  return status === 'completed' || status === 'failed';
}

export function useTenantJob(tenantId: number): TenantJobController {
  const queryClient = useQueryClient();
  const [jobId, setJobId] = useState<number | undefined>(() =>
    storedJob(tenantId),
  );
  const mutation = useMutation({
    mutationFn: async ({
      kind,
      blockIds,
    }: {
      kind: TenantJobKind;
      blockIds?: number[];
    }) => {
      const job = await scheduleTenantJob(tenantId, kind, blockIds);
      if (!job.id) throw new Error('The API did not return a job ID.');
      return { ...job, id: job.id };
    },
    onSuccess: (job) => {
      setJobId(job.id);
      window.sessionStorage.setItem(storageKey(tenantId), String(job.id));
    },
  });
  const query = useQuery({
    queryKey: jobKey(jobId ?? 0),
    queryFn: () => getJob(jobId!),
    enabled: jobId !== undefined,
    retry: false,
    refetchInterval: (current) =>
      terminal(current.state.data?.status) ? false : 1500,
  });
  const job = query.data ?? mutation.data;

  useEffect(() => {
    if (!jobId || !terminal(job?.status)) return;
    window.sessionStorage.removeItem(storageKey(tenantId));
    void queryClient.invalidateQueries({ queryKey: tenantKeys.all });
  }, [job?.status, jobId, queryClient, tenantId]);

  useEffect(() => {
    if (
      !jobId ||
      !(query.error instanceof ApiRequestError) ||
      query.error.status < 400 ||
      query.error.status >= 500
    ) {
      return;
    }
    window.sessionStorage.removeItem(storageKey(tenantId));
    setJobId(undefined);
  }, [jobId, query.error, tenantId]);

  return {
    error: mutation.error ?? query.error,
    isActive:
      mutation.isPending ||
      (jobId !== undefined && query.isPending) ||
      job?.status === 'pending' ||
      job?.status === 'running',
    job,
    start: (kind, blockIds) =>
      mutation.mutateAsync({
        kind,
        blockIds: blockIds?.length ? blockIds : undefined,
      }),
  };
}
