import { Link } from 'react-router-dom';

import type { Job } from '../../api/types';
import { ApiErrorBanner } from '../../components/api-error-banner';
import { StatusBadge } from '../../components/status-badge';
import type { TenantJobController } from './job-controller';

function jobMessage(job: Job): string {
  if (job.status === 'pending') return 'Waiting for a worker…';
  if (job.status === 'running') {
    return job.workflow === 'apply' ? 'Applying changes…' : 'Calculating diff…';
  }
  if (job.status === 'failed') {
    const log = [...(job.logs ?? [])]
      .reverse()
      .find((entry) => entry.level === 'error');
    return log?.message ?? 'The job failed.';
  }
  return job.workflow === 'apply' ? 'Apply completed.' : 'Diff completed.';
}

export function TenantJobNotice({
  controller,
  compact = false,
}: {
  controller: TenantJobController;
  compact?: boolean;
}) {
  if (controller.error) {
    return compact ? (
      <p className="mt-2 text-xs text-red-700" role="alert">
        {controller.error instanceof Error
          ? controller.error.message
          : 'The job request failed.'}
      </p>
    ) : (
      <ApiErrorBanner error={controller.error} />
    );
  }
  if (!controller.job) return null;

  const tone =
    controller.job.status === 'failed'
      ? 'danger'
      : controller.job.status === 'completed'
        ? 'success'
        : 'info';
  return (
    <div
      className={
        compact
          ? 'mt-2 text-xs text-slate-600'
          : 'flex flex-wrap items-center gap-3 rounded-md border border-slate-200 bg-white p-4 text-sm text-slate-700'
      }
      role="status"
    >
      {!compact ? (
        <StatusBadge tone={tone}>
          {controller.job.status ?? 'pending'}
        </StatusBadge>
      ) : null}
      <span>{jobMessage(controller.job)}</span>
      {controller.job.id ? (
        <Link className="icn-link" to={`/jobs/${controller.job.id}`}>
          Job #{controller.job.id}
        </Link>
      ) : null}
    </div>
  );
}
