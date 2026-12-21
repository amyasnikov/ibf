import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { Trash2 } from 'lucide-react';
import {
  Link,
  useNavigate,
  useParams,
  useSearchParams,
} from 'react-router-dom';

import { ApiErrorBanner } from '../../components/api-error-banner';
import { DeletePreviewDialog } from '../../components/delete-preview-dialog';
import { formatDate } from '../../components/format';
import { PageHeader } from '../../components/page-header';
import {
  DetailGrid,
  EmptyState,
  PageContent,
  Panel,
} from '../../components/page';
import {
  Pagination,
  SearchForm,
  ServerTable,
  type TableColumn,
} from '../../components/server-table';
import { StatusBadge, type StatusTone } from '../../components/status-badge';
import { StructuredEditor } from '../../components/structured-editor';
import type { Job, JobBrief } from '../../api/types';
import { jobKeys, listJobs } from './api';
import {
  isActiveJob,
  jobCancellationMessage,
  jobLabel,
  jobStatusTone,
} from './model';
import { useTrackedJob } from './use-tracked-job';

const workflows = [
  'datasource_sync',
  'provider_type_schema_sync',
  'provider_sync',
  'calc_diff',
  'apply_planned',
  'calc_import',
  'do_import',
] as const;

const statuses = [
  'pending',
  'running',
  'completed',
  'partially_completed',
  'failed',
  'cancelled',
] as const;

function positiveInt(value: string | null, fallback: number): number {
  const parsed = Number(value);
  return Number.isInteger(parsed) && parsed > 0 ? parsed : fallback;
}

function statusTone(status: string | undefined): StatusTone {
  switch (status) {
    case 'completed':
      return 'success';
    case 'partially_completed':
      return 'warning';
    case 'error':
    case 'failed':
      return 'danger';
    case 'cancelled':
      return 'neutral';
    case 'info':
    case 'pending':
    case 'running':
      return 'info';
    case 'warning':
      return 'warning';
    default:
      return 'neutral';
  }
}

function JobStatus({ status }: { status: string | undefined }) {
  return (
    <StatusBadge tone={jobStatusTone(status)}>{jobLabel(status)}</StatusBadge>
  );
}

function InvalidJob() {
  return (
    <>
      <PageHeader
        breadcrumbs={[{ label: 'Jobs', to: '/jobs' }, { label: 'Invalid job' }]}
        title="Invalid job"
      />
      <PageContent>
        <Panel>
          <EmptyState
            action={
              <Link className="icn-link" to="/jobs">
                Return to jobs
              </Link>
            }
            description="The job ID in this URL is not valid."
            title="Job not found"
          />
        </Panel>
      </PageContent>
    </>
  );
}

export function JobsPage() {
  const [searchParams, setSearchParams] = useSearchParams();
  const page = positiveInt(searchParams.get('page'), 1);
  const size = positiveInt(searchParams.get('size'), 50);
  const q = searchParams.get('q') ?? '';
  const sort = searchParams.get('sort') ?? '';
  const workflow = searchParams.get('workflow') ?? '';
  const status = searchParams.get('status') ?? '';
  const queryString = searchParams.toString();
  const jobs = useQuery({
    queryKey: jobKeys.list(queryString),
    queryFn: () => listJobs({ page, size, q, sort, workflow, status }),
  });

  function update(values: Record<string, string | number | undefined>) {
    setSearchParams((current) => {
      const next = new URLSearchParams(current);
      for (const [key, value] of Object.entries(values)) {
        if (value === undefined || value === '') next.delete(key);
        else next.set(key, String(value));
      }
      return next;
    });
  }

  const columns: TableColumn<JobBrief>[] = [
    {
      key: 'id',
      label: 'ID',
      sortKey: 'id',
      render: (job) =>
        job.id === undefined ? (
          '—'
        ) : (
          <Link className="icn-link font-mono" to={`/jobs/${job.id}`}>
            #{job.id}
          </Link>
        ),
    },
    {
      key: 'workflow',
      label: 'Workflow',
      sortKey: 'workflow',
      render: (job) => (
        <span className="font-medium capitalize text-slate-900">
          {jobLabel(job.workflow)}
        </span>
      ),
    },
    {
      key: 'status',
      label: 'Status',
      sortKey: 'status',
      render: (job) => <JobStatus status={job.status} />,
    },
    {
      key: 'started_at',
      label: 'Started',
      sortKey: 'started_at',
      render: (job) => formatDate(job.started_at),
    },
    {
      key: 'finished_at',
      label: 'Finished',
      sortKey: 'finished_at',
      render: (job) => formatDate(job.finished_at),
    },
  ];

  return (
    <>
      <PageHeader
        description="Audit infrastructure workflows, outcomes, and logs."
        title="Jobs"
      />
      <PageContent>
        <Panel>
          <SearchForm
            onSearch={(value) => update({ q: value.trim(), page: 1 })}
            placeholder="Search workflows…"
            value={q}
          >
            <label>
              <span className="sr-only">Workflow</span>
              <select
                aria-label="Workflow"
                className="icn-input min-w-48"
                onChange={(event) =>
                  update({ workflow: event.target.value, page: 1 })
                }
                value={workflow}
              >
                <option value="">All workflows</option>
                {workflows.map((item) => (
                  <option key={item} value={item}>
                    {jobLabel(item)}
                  </option>
                ))}
              </select>
            </label>
            <label>
              <span className="sr-only">Status</span>
              <select
                aria-label="Status"
                className="icn-input min-w-40"
                onChange={(event) =>
                  update({ status: event.target.value, page: 1 })
                }
                value={status}
              >
                <option value="">All statuses</option>
                {statuses.map((item) => (
                  <option key={item} value={item}>
                    {jobLabel(item)}
                  </option>
                ))}
              </select>
            </label>
          </SearchForm>
          {jobs.isPending ? (
            <p className="p-6 text-sm text-slate-600" role="status">
              Loading jobs…
            </p>
          ) : null}
          {jobs.error ? (
            <div className="p-5">
              <ApiErrorBanner
                error={jobs.error}
                onRetry={() => void jobs.refetch()}
              />
            </div>
          ) : null}
          {jobs.data ? (
            <>
              <ServerTable
                columns={columns}
                emptyDescription="Try changing the search or filters."
                emptyTitle="No jobs found"
                items={jobs.data.items ?? []}
                onSort={(value) => update({ sort: value, page: 1 })}
                rowKey={(job) => job.id ?? `${job.workflow}-${job.started_at}`}
                sort={sort}
              />
              <Pagination
                lastPage={jobs.data.last_page ?? true}
                onPage={(value) => update({ page: value })}
                page={page}
                total={jobs.data.total}
              />
            </>
          ) : null}
        </Panel>
      </PageContent>
    </>
  );
}

function JobLogs({ job }: { job: Job }) {
  const logs = job.logs ?? [];
  if (logs.length === 0) {
    return (
      <EmptyState
        description="This job has not emitted any log messages."
        title="No logs"
      />
    );
  }

  return (
    <ol className="divide-y divide-slate-100">
      {logs.map((log, index) => (
        <li
          className="grid gap-3 p-5 sm:grid-cols-[11rem_7rem_1fr]"
          key={`${log.timestamp}-${index}`}
        >
          <time className="font-mono text-xs text-slate-500">
            {formatDate(log.timestamp)}
          </time>
          <span>
            <StatusBadge tone={statusTone(log.level)}>
              {log.level ?? 'log'}
            </StatusBadge>
          </span>
          <div className="min-w-0">
            <p className="whitespace-pre-wrap font-mono text-sm text-slate-800">
              {log.message ?? '—'}
            </p>
            {log.extra && Object.keys(log.extra).length > 0 ? (
              <details className="mt-3 rounded-md border border-slate-200 bg-slate-50 p-3">
                <summary className="cursor-pointer text-xs font-semibold uppercase tracking-wide text-slate-600">
                  Extra data
                </summary>
                <div className="mt-3">
                  <StructuredEditor
                    disabled
                    label={`Log ${index + 1} extra data`}
                    minHeight="120px"
                    onChange={() => undefined}
                    value={log.extra}
                  />
                </div>
              </details>
            ) : null}
          </div>
        </li>
      ))}
    </ol>
  );
}

export function JobResultTabs({ job }: { job: Job }) {
  const hasOutput = Object.keys(job.output ?? {}).length > 0;
  const [tab, setTab] = useState<'output' | 'logs'>(
    hasOutput ? 'output' : 'logs',
  );

  return (
    <Panel>
      <div
        aria-label="Job result"
        className="flex gap-1 border-b border-slate-200 px-5"
        role="tablist"
      >
        {(['output', 'logs'] as const).map((item) => (
          <button
            aria-controls={`job-${item}-panel`}
            aria-selected={tab === item}
            className={`border-b-2 px-3 py-4 text-sm font-medium capitalize transition ${
              tab === item
                ? 'border-blue-600 text-blue-700'
                : 'border-transparent text-slate-600 hover:border-slate-300 hover:text-slate-950'
            }`}
            id={`job-${item}-tab`}
            key={item}
            onClick={() => setTab(item)}
            role="tab"
            type="button"
          >
            {item}
          </button>
        ))}
      </div>
      <div
        aria-labelledby={`job-${tab}-tab`}
        id={`job-${tab}-panel`}
        role="tabpanel"
      >
        {tab === 'output' ? (
          hasOutput ? (
            <div className="p-5">
              <StructuredEditor
                disabled
                label="Job output"
                onChange={() => undefined}
                value={job.output ?? {}}
              />
            </div>
          ) : (
            <EmptyState
              description="This job did not return any output."
              title="No output"
            />
          )
        ) : (
          <JobLogs job={job} />
        )}
      </div>
    </Panel>
  );
}

export function JobDetailPage() {
  const params = useParams();
  const navigate = useNavigate();
  const [deleteOpen, setDeleteOpen] = useState(false);
  const id = positiveInt(params.jobId ?? null, 0);
  const tracked = useTrackedJob(id > 0 ? { id } : undefined, [jobKeys.all]);

  if (id <= 0) return <InvalidJob />;

  if (!tracked.job && tracked.isActive) {
    return (
      <>
        <PageHeader
          breadcrumbs={[{ label: 'Jobs', to: '/jobs' }, { label: `#${id}` }]}
          title={`Job #${id}`}
        />
        <PageContent>
          <p className="text-sm text-slate-600" role="status">
            Loading job…
          </p>
        </PageContent>
      </>
    );
  }

  if (tracked.error || !tracked.job) {
    return (
      <>
        <PageHeader
          breadcrumbs={[{ label: 'Jobs', to: '/jobs' }, { label: `#${id}` }]}
          title={`Job #${id}`}
        />
        <PageContent>
          <ApiErrorBanner
            error={tracked.error ?? new Error('Job data is unavailable.')}
            onRetry={() => void tracked.refetch()}
          />
        </PageContent>
      </>
    );
  }

  const item = tracked.job;
  const active = isActiveJob(item);

  return (
    <>
      <PageHeader
        actions={
          active ? (
            <button
              className="icn-button-secondary"
              disabled={tracked.cancelPending}
              onClick={() => {
                if (window.confirm(jobCancellationMessage(item))) {
                  void tracked.cancel();
                }
              }}
              type="button"
            >
              {tracked.cancelPending ? 'Cancelling…' : 'Cancel job'}
            </button>
          ) : (
            <button
              className="icn-button-danger"
              onClick={() => setDeleteOpen(true)}
              type="button"
            >
              <Trash2 aria-hidden="true" className="size-4" />
              Delete
            </button>
          )
        }
        badge={{ label: jobLabel(item.status), tone: statusTone(item.status) }}
        breadcrumbs={[{ label: 'Jobs', to: '/jobs' }, { label: `#${id}` }]}
        description="Workflow execution details, arguments, and logs."
        title={jobLabel(item.workflow)}
      />
      <PageContent>
        <div className="grid gap-6 lg:grid-cols-2">
          <Panel title="Summary">
            <div className="grid sm:grid-cols-2">
              <DetailGrid
                className="!grid-cols-1"
                items={[
                  { label: 'Job ID', value: `#${item.id ?? id}` },
                  {
                    label: 'Status',
                    value: <JobStatus status={item.status} />,
                  },
                  { label: 'Finished', value: formatDate(item.finished_at) },
                ]}
              />
              <DetailGrid
                className="!grid-cols-1"
                items={[
                  { label: 'Workflow', value: jobLabel(item.workflow) },
                  { label: 'Started', value: formatDate(item.started_at) },
                ]}
              />
            </div>
          </Panel>
          <Panel title="Arguments">
            <div className="p-5">
              <StructuredEditor
                disabled
                hideLabel
                label="Arguments"
                minHeight="120px"
                onChange={() => undefined}
                value={item.arguments ?? {}}
              />
            </div>
          </Panel>
        </div>
        <JobResultTabs job={item} />
      </PageContent>
      <DeletePreviewDialog
        invalidate={[jobKeys.all]}
        onClose={() => setDeleteOpen(false)}
        onDeleted={() => navigate('/jobs', { replace: true })}
        open={deleteOpen}
        path={`/jobs/${id}`}
      />
    </>
  );
}
