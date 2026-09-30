import { useMemo, useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { Check, GitCompareArrows, LoaderCircle, Play } from 'lucide-react';

import type { Job } from '../../api/types';
import { ApiErrorBanner } from '../../components/api-error-banner';
import { Modal } from '../../components/modal';
import { StatusBadge } from '../../components/status-badge';
import { JobProgress } from '../jobs';
import { getJob, jobKeys } from '../jobs/api';
import {
  canApply,
  diffTokens,
  diffScope,
  isAppliedPlan,
  jobDiffText,
  jobDiffFormat,
  jobHasDiff,
  jobLastLog,
} from './diff-apply';
import type { ScopeJobController } from './job-controller';

function argumentId(job: Job | undefined, name: string): number | undefined {
  const value = job?.arguments?.[name];
  return typeof value === 'number' && value > 0 ? value : undefined;
}

function DiffViewer({
  format,
  muted = false,
  text,
}: {
  format?: string;
  muted?: boolean;
  text: string;
}) {
  const tokens = useMemo(() => diffTokens(format, text), [format, text]);
  const toneClasses = {
    create: 'text-emerald-400',
    delete: 'text-red-400',
    update: 'text-amber-300',
  } as const;

  return (
    <div
      className={`overflow-hidden rounded-lg border border-slate-700 bg-slate-950 shadow-inner ${muted ? 'opacity-60' : ''}`}
    >
      <div className="flex gap-1.5 border-b border-slate-700 px-4 py-3">
        <span className="size-3 rounded-full bg-red-500" />
        <span className="size-3 rounded-full bg-amber-400" />
        <span className="size-3 rounded-full bg-emerald-500" />
      </div>
      <pre className="max-h-[50vh] overflow-auto whitespace-pre-wrap p-5 font-mono text-xs leading-5 text-slate-100">
        {tokens.map((token, index) => (
          <span
            className={token.tone ? toneClasses[token.tone] : undefined}
            key={index}
          >
            {token.text}
          </span>
        ))}
      </pre>
    </div>
  );
}

export function DiffApplyDialog({
  controller,
  onClose,
  onRestart,
  open,
}: {
  controller: ScopeJobController;
  onClose: () => void;
  onRestart: () => void;
  open: boolean;
}) {
  const [confirmation, setConfirmation] = useState('');
  const [plan, setPlan] = useState<Job>();
  const job = controller.job;
  const applying = job?.workflow === 'apply_planned';
  const applyingFlow = applying || plan !== undefined;
  const resumedPlanId = applying ? argumentId(job, 'plan_job_id') : undefined;
  const resumedPlan = useQuery({
    queryKey: jobKeys.detail(resumedPlanId ?? 0),
    queryFn: () => getJob(resumedPlanId!),
    enabled: resumedPlanId !== undefined && plan === undefined,
  });
  const displayedPlan =
    plan ?? resumedPlan.data ?? (!applying ? job : undefined);
  const diff = jobDiffText(displayedPlan);
  const diffFormat = jobDiffFormat(displayedPlan);
  const hasDiff = jobHasDiff(displayedPlan);
  const failed = job?.status === 'failed' || job?.status === 'cancelled';
  const lastLog = jobLastLog(job);
  const applied = isAppliedPlan(job);
  const calculating = !applyingFlow;
  const planReady =
    !controller.isActive &&
    job?.workflow === 'calc_diff' &&
    job.status === 'completed';

  const close = () => {
    if (
      controller.isActive &&
      !window.confirm(
        'Close this workflow? The job will continue running. Reopen Diff & apply to monitor or cancel it.',
      )
    ) {
      return;
    }
    if (!controller.isActive) controller.reset();
    onClose();
  };

  return (
    <Modal
      description="Review an exact infrastructure plan before applying it."
      onClose={close}
      open={open}
      title="Diff & apply"
    >
      <div className="space-y-4 p-5">
        {controller.error ? <ApiErrorBanner error={controller.error} /> : null}
        {resumedPlan.error ? (
          <ApiErrorBanner error={resumedPlan.error} />
        ) : null}

        {controller.isActive &&
        job &&
        (job.status === 'pending' || job.status === 'running') ? (
          <JobProgress
            cancelPending={controller.cancelPending}
            job={job}
            onCancel={() => void controller.cancel()}
          />
        ) : null}

        {calculating && controller.isActive ? (
          <div className="flex min-h-52 items-center justify-center gap-3 text-sm text-slate-600">
            <LoaderCircle aria-hidden="true" className="size-5 animate-spin" />
            Calculating diff…
          </div>
        ) : null}

        {applyingFlow && controller.isActive && !applying ? (
          <div className="flex items-center justify-center gap-3 py-4 text-sm text-slate-600">
            <LoaderCircle aria-hidden="true" className="size-5 animate-spin" />
            Scheduling apply…
          </div>
        ) : null}

        {diff !== undefined ? (
          <div className="space-y-2">
            <p className="text-sm text-slate-600">
              Scope: {diffScope(displayedPlan)}
            </p>
            <DiffViewer
              format={diffFormat}
              muted={applyingFlow && controller.isActive}
              text={diff}
            />
          </div>
        ) : null}

        {planReady && diff === undefined ? (
          <p className="text-sm text-red-700" role="alert">
            The completed diff job did not return displayable output.
          </p>
        ) : null}

        {planReady && diff !== undefined && hasDiff ? (
          <label className="block">
            <span className="icn-label">
              Type <code>apply</code> to confirm these changes
            </span>
            <input
              autoComplete="off"
              className="icn-input"
              onChange={(event) => setConfirmation(event.target.value)}
              value={confirmation}
            />
          </label>
        ) : null}

        {applied ? (
          <div className="flex items-center gap-3 rounded-md border border-emerald-300 bg-emerald-50 p-4 text-emerald-900">
            <Check aria-hidden="true" className="size-5" />
            <StatusBadge tone="success">APPLIED</StatusBadge>
            <span>The displayed plan was applied successfully.</span>
          </div>
        ) : null}

        {failed && job ? (
          <div className="space-y-3">
            <JobProgress job={job} />
            {job.status === 'failed' && lastLog ? (
              <div
                className="rounded-md border border-red-200 bg-red-50 p-4"
                role="alert"
              >
                <p className="mb-2 text-xs font-semibold uppercase tracking-wide text-red-700">
                  Last log entry
                </p>
                <p className="whitespace-pre-wrap font-mono text-sm text-red-900">
                  {lastLog.message ?? '—'}
                </p>
              </div>
            ) : null}
            <button
              className="icn-button-secondary"
              onClick={() => {
                setPlan(undefined);
                setConfirmation('');
                onRestart();
              }}
              type="button"
            >
              Calculate a new diff
            </button>
          </div>
        ) : null}
      </div>

      <footer className="flex justify-end gap-2 border-t border-slate-200 px-5 py-4">
        <button className="icn-button-secondary" onClick={close} type="button">
          Close
        </button>
        {planReady && diff !== undefined ? (
          <span title={hasDiff ? undefined : 'There are no changes to apply.'}>
            <button
              aria-label={
                hasDiff
                  ? undefined
                  : 'Apply plan: There are no changes to apply.'
              }
              className="icn-button-danger"
              disabled={!hasDiff || !canApply(confirmation) || !job.id}
              onClick={() => {
                if (!hasDiff || !job.id) return;
                setPlan(job);
                setConfirmation('');
                void controller.startApply(job.id).catch(() => undefined);
              }}
              type="button"
            >
              <Play aria-hidden="true" className="size-4" />
              Apply plan
            </button>
          </span>
        ) : null}
      </footer>
    </Modal>
  );
}

export function DiffApplyButton({
  controller,
  disabled = false,
  selectedBlocks = [],
}: {
  controller: ScopeJobController;
  disabled?: boolean;
  selectedBlocks?: { id: number; name: string }[];
}) {
  const [open, setOpen] = useState(false);
  const blockIds = selectedBlocks.map((block) => block.id);

  const start = () => {
    controller.reset();
    setOpen(true);
    void controller.startDiff(blockIds).catch(() => undefined);
  };

  return (
    <>
      <button
        className="icn-button-job"
        disabled={disabled}
        onClick={() => {
          if (controller.isActive) setOpen(true);
          else start();
        }}
        type="button"
      >
        <GitCompareArrows aria-hidden="true" className="size-4" />
        {controller.isActive
          ? 'View active job'
          : selectedBlocks.length
            ? `Diff & apply selected (${selectedBlocks.length})`
            : 'Diff & apply'}
      </button>
      {open ? (
        <DiffApplyDialog
          controller={controller}
          onClose={() => setOpen(false)}
          onRestart={start}
          open
        />
      ) : null}
    </>
  );
}
