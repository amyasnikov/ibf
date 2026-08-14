import { LoaderCircle } from 'lucide-react';
import { Link } from 'react-router-dom';

import type { Job } from '../../api/types';
import { StatusBadge } from '../../components/status-badge';
import {
  isActiveJob,
  jobActivityLabel,
  jobCancellationMessage,
  jobLabel,
  jobStatusTone,
} from './model';

export function JobProgress({
  cancelPending = false,
  compact = false,
  job,
  onCancel,
}: {
  cancelPending?: boolean;
  compact?: boolean;
  job: Job;
  onCancel?: () => void;
}) {
  const active = isActiveJob(job);
  return (
    <div
      className={
        compact
          ? 'inline-flex flex-wrap items-center gap-2 text-xs text-slate-600'
          : 'flex flex-wrap items-center gap-3 rounded-md border border-slate-200 bg-white p-4 text-sm text-slate-700'
      }
      role="status"
    >
      {active ? (
        <LoaderCircle aria-hidden="true" className="size-4 animate-spin" />
      ) : null}
      <StatusBadge tone={jobStatusTone(job.status)}>
        {jobLabel(job.status)}
      </StatusBadge>
      <span>{active ? jobActivityLabel(job) : jobLabel(job.workflow)}</span>
      {job.id ? (
        <Link className="icn-link" to={`/jobs/${job.id}`}>
          Job #{job.id}
        </Link>
      ) : null}
      {active && onCancel ? (
        <button
          className="icn-button-secondary px-2 py-1 text-xs"
          disabled={cancelPending}
          onClick={() => {
            if (window.confirm(jobCancellationMessage(job))) onCancel();
          }}
          type="button"
        >
          {cancelPending ? 'Cancelling…' : 'Cancel job'}
        </button>
      ) : null}
    </div>
  );
}
