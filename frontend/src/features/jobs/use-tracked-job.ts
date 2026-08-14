import { useEffect, useRef, useState } from 'react';
import {
  useMutation,
  useQuery,
  useQueryClient,
  type QueryKey,
} from '@tanstack/react-query';

import type { EntityLink, Job } from '../../api/types';
import { cancelJob, getJob, jobKeys } from './api';
import { isActiveJob, isTerminalJob } from './model';

export function useTrackedJob(
  lockedByJob?: EntityLink | null,
  invalidate: QueryKey[] = [],
) {
  const queryClient = useQueryClient();
  const [jobId, setJobId] = useState<number | undefined>(lockedByJob?.id);
  const [scheduledJob, setScheduledJob] = useState<Job>();
  const invalidated = useRef<number>();
  const ignoredLock = useRef<number>();

  useEffect(() => {
    if (
      lockedByJob?.id &&
      lockedByJob.id !== ignoredLock.current &&
      lockedByJob.id !== jobId
    ) {
      setJobId(lockedByJob.id);
      setScheduledJob(undefined);
    }
  }, [jobId, lockedByJob?.id]);

  const query = useQuery({
    queryKey: jobKeys.detail(jobId ?? 0),
    queryFn: () => getJob(jobId!),
    enabled: jobId !== undefined,
    retry: false,
    refetchInterval: (current) =>
      isActiveJob(current.state.data) ? 1_500 : false,
  });
  const job = query.data ?? scheduledJob;
  const cancel = useMutation({
    mutationFn: () => cancelJob(jobId!),
    onSuccess: () => void query.refetch(),
  });

  useEffect(() => {
    if (!jobId || !isTerminalJob(job) || invalidated.current === jobId) return;
    invalidated.current = jobId;
    for (const queryKey of invalidate) {
      void queryClient.invalidateQueries({ queryKey });
    }
  }, [invalidate, job, jobId, queryClient]);

  return {
    cancel: () => cancel.mutateAsync(),
    cancelPending: cancel.isPending,
    error: query.error ?? cancel.error,
    isActive: isActiveJob(job) || (jobId !== undefined && query.isPending),
    job,
    refetch: query.refetch,
    reset: () => {
      ignoredLock.current = lockedByJob?.id;
      setJobId(undefined);
      setScheduledJob(undefined);
    },
    track: (next: Job) => {
      if (!next.id) throw new Error('The API did not return a job ID.');
      ignoredLock.current = undefined;
      invalidated.current = undefined;
      setScheduledJob(next);
      setJobId(next.id);
    },
  };
}
