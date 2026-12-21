import type { Job } from '../../api/types';
import type { StatusTone } from '../../components/status-badge';

export function isActiveJob(job: Job | undefined): boolean {
  return job?.status === 'pending' || job?.status === 'running';
}

export function isTerminalJob(job: Job | undefined): boolean {
  return (
    job?.status === 'completed' ||
    job?.status === 'partially_completed' ||
    job?.status === 'failed' ||
    job?.status === 'cancelled'
  );
}

export function jobStatusTone(status: string | undefined): StatusTone {
  if (status === 'completed') return 'success';
  if (status === 'partially_completed') return 'warning';
  if (status === 'failed') return 'danger';
  if (status === 'pending' || status === 'running') return 'info';
  return 'neutral';
}

export function jobLabel(value: string | undefined): string {
  return value?.replaceAll('_', ' ') ?? 'Unknown';
}

export function jobActivityLabel(job: Job): string {
  if (job.status === 'pending') return 'Waiting for a worker…';
  if (job.workflow === 'apply_planned') return 'Applying…';
  if (job.workflow === 'calc_diff') return 'Calculating diff…';
  if (job.workflow === 'calc_import') return 'Discovering import resources…';
  if (job.workflow === 'do_import') return 'Importing resources…';
  if (job.workflow === 'datasource_sync') return 'Syncing data source…';
  if (job.workflow === 'provider_type_schema_sync') return 'Syncing schema…';
  if (job.workflow === 'provider_sync') return 'Syncing providers…';
  return jobLabel(job.workflow);
}

export function jobCancellationMessage(job: Job): string {
  if (job.workflow === 'apply_planned' || job.workflow === 'do_import') {
    return 'Cancel this job? Infrastructure changes already made will not be rolled back.';
  }
  if (job.workflow === 'provider_sync') {
    return 'Cancel this job? Provider types already synced keep their changes.';
  }
  return 'Cancel this job?';
}
