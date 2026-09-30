import { useEffect, useState, type FormEvent } from 'react';
import {
  Check,
  Download,
  LoaderCircle,
  Play,
  TriangleAlert,
} from 'lucide-react';

import type { ImportResource } from '../../api/types';
import { ApiErrorBanner } from '../../components/api-error-banner';
import { Modal } from '../../components/modal';
import { StatusBadge } from '../../components/status-badge';
import { JobProgress } from '../jobs';
import { jobLastLog } from './diff-apply';
import { DiffApplyDialog } from './diff-apply-dialog';
import type { ScopeJobController } from './job-controller';
import {
  canImportBlocks,
  groupImportResources,
  groupImportResults,
  jobImportResources,
  jobImportResults,
  type ImportBlock,
  type ImportResourceRef,
} from './block-import';

function ImportDialog({
  canPlan,
  controller,
  discovered,
  onClose,
  onDiscovered,
  onPlan,
  onRestart,
  open,
}: {
  canPlan: boolean;
  controller: ScopeJobController;
  discovered: ImportResourceRef[];
  onClose: () => void;
  onDiscovered: (resources: ImportResourceRef[]) => void;
  onPlan: () => void;
  onRestart: () => void;
  open: boolean;
}) {
  const [ids, setIds] = useState<Record<string, string>>({});
  const [submitting, setSubmitting] = useState(false);
  const job = controller.job;
  const calculated =
    job?.workflow === 'calc_import' && job.status === 'completed';
  const calculatedResources = calculated ? jobImportResources(job) : undefined;
  const resources = calculatedResources ?? discovered;
  const results =
    job?.workflow === 'do_import' ? jobImportResults(job) : undefined;
  const importFinished =
    job?.workflow === 'do_import' &&
    !controller.isActive &&
    job.status !== 'cancelled';
  const resultReady = importFinished && results !== undefined;
  const failed =
    !controller.isActive &&
    job !== undefined &&
    (job.status === 'failed' || job.status === 'cancelled') &&
    !resultReady;
  const lastLog = jobLastLog(job);

  useEffect(() => {
    if (calculatedResources) onDiscovered(calculatedResources);
  }, [calculatedResources, onDiscovered]);

  const close = () => {
    if (
      controller.isActive &&
      !window.confirm(
        'Close this workflow? The job will continue running. Reopen Import selected to monitor or cancel it.',
      )
    ) {
      return;
    }
    if (!controller.isActive) controller.reset();
    onClose();
  };

  const restart = () => {
    setIds({});
    setSubmitting(false);
    onRestart();
  };

  const submit = (event: FormEvent) => {
    event.preventDefault();
    if (!calculatedResources?.length) return;
    const importResources: ImportResource[] = calculatedResources.map(
      ({ resource }) => ({ id: ids[resource]?.trim() ?? '', name: resource }),
    );
    if (importResources.some((resource) => !resource.id)) return;
    onDiscovered(calculatedResources);
    setSubmitting(true);
    void controller.startImport(importResources).catch(() => {
      setSubmitting(false);
    });
  };

  return (
    <Modal
      description="Import existing resources into the selected new Blocks."
      onClose={close}
      open={open}
      title="Import Blocks"
    >
      <form onSubmit={submit}>
        <div className="space-y-4 p-5">
          {controller.error ? (
            <ApiErrorBanner error={controller.error} />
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

          {controller.isActive &&
          job?.workflow !== 'do_import' &&
          !submitting ? (
            <div className="flex min-h-52 items-center justify-center gap-3 text-sm text-slate-600">
              <LoaderCircle
                aria-hidden="true"
                className="size-5 animate-spin"
              />
              Discovering import resources…
            </div>
          ) : null}

          {controller.isActive &&
          (job?.workflow === 'do_import' || submitting) ? (
            <div className="flex min-h-52 items-center justify-center gap-3 text-sm text-slate-600">
              <LoaderCircle
                aria-hidden="true"
                className="size-5 animate-spin"
              />
              Importing resources…
            </div>
          ) : null}

          {calculated && calculatedResources === undefined ? (
            <p className="text-sm text-red-700" role="alert">
              The completed discovery job did not return usable resource output.
            </p>
          ) : null}

          {calculated && calculatedResources?.length === 0 ? (
            <div className="rounded-md border border-slate-200 bg-slate-50 p-4 text-sm text-slate-700">
              No resources were found to import for the selected Blocks.
            </div>
          ) : null}

          {controller.error && !job ? (
            <button
              className="icn-button-secondary"
              onClick={restart}
              type="button"
            >
              Discover resources again
            </button>
          ) : null}

          {calculated && calculatedResources?.length && !submitting ? (
            <div className="space-y-6">
              {groupImportResources(calculatedResources).map((group) => (
                <section className="space-y-3" key={group.block}>
                  <h3 className="text-base font-semibold text-slate-950">
                    {group.block}
                  </h3>
                  {group.items.map((resource) => (
                    <label className="block" key={resource.resource}>
                      <span className="icn-label font-mono">
                        {resource.resource}
                      </span>
                      <input
                        autoComplete="off"
                        className="icn-input"
                        onChange={(event) =>
                          setIds((current) => ({
                            ...current,
                            [resource.resource]: event.target.value,
                          }))
                        }
                        pattern=".*\S.*"
                        placeholder="Resource ID"
                        required
                        title="Enter a resource ID"
                        value={ids[resource.resource] ?? ''}
                      />
                    </label>
                  ))}
                </section>
              ))}
            </div>
          ) : null}

          {importFinished && results === undefined ? (
            <p className="text-sm text-red-700" role="alert">
              The completed import job did not return usable result output.
            </p>
          ) : null}

          {resultReady && results?.length === 0 ? (
            <p className="text-sm text-red-700" role="alert">
              The completed import job returned no resource results.
            </p>
          ) : null}

          {resultReady && results?.length ? (
            <div className="space-y-6">
              {groupImportResults(resources, results).map((group) => (
                <section className="space-y-3" key={group.block}>
                  <h3 className="text-base font-semibold text-slate-950">
                    {group.block}
                  </h3>
                  <div className="space-y-2">
                    {group.items.map((result) => (
                      <div
                        className="rounded-md border border-slate-200 p-4"
                        key={result.resource}
                      >
                        <div className="flex items-center gap-3">
                          {result.status === 'completed' ? (
                            <Check
                              aria-hidden="true"
                              className="size-5 text-emerald-700"
                            />
                          ) : (
                            <TriangleAlert
                              aria-hidden="true"
                              className="size-5 text-red-700"
                            />
                          )}
                          <span className="min-w-0 flex-1 break-all font-mono text-sm">
                            {result.resource}
                          </span>
                          <StatusBadge
                            tone={
                              result.status === 'completed'
                                ? 'success'
                                : 'danger'
                            }
                          >
                            {result.status === 'completed'
                              ? 'Imported'
                              : 'Error'}
                          </StatusBadge>
                        </div>
                        {result.status === 'failed' ? (
                          <details className="mt-3 border-t border-slate-200 pt-3">
                            <summary className="cursor-pointer text-sm font-medium text-red-700">
                              View error
                            </summary>
                            <pre className="mt-2 max-h-52 overflow-auto whitespace-pre-wrap rounded bg-slate-950 p-3 font-mono text-xs text-slate-100">
                              {result.output ||
                                'No command output was returned.'}
                            </pre>
                          </details>
                        ) : null}
                      </div>
                    ))}
                  </div>
                </section>
              ))}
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
                onClick={restart}
                type="button"
              >
                Discover resources again
              </button>
            </div>
          ) : null}
        </div>

        <footer className="flex justify-end gap-2 border-t border-slate-200 px-5 py-4">
          <button
            className="icn-button-secondary"
            onClick={close}
            type="button"
          >
            Close
          </button>
          {calculated && calculatedResources?.length && !submitting ? (
            <button className="icn-button-primary" type="submit">
              <Download aria-hidden="true" className="size-4" />
              Import resources
            </button>
          ) : null}
          {resultReady && canPlan ? (
            <button className="icn-button-job" onClick={onPlan} type="button">
              <Play aria-hidden="true" className="size-4" />
              Run plan for selected Blocks
            </button>
          ) : null}
        </footer>
      </form>
    </Modal>
  );
}

export function ImportBlocksButton({
  controller,
  disabled = false,
  selectedBlocks,
}: {
  controller: ScopeJobController;
  disabled?: boolean;
  selectedBlocks: ImportBlock[];
}) {
  const [dialog, setDialog] = useState<'import' | 'plan'>();
  const [targetBlockIds, setTargetBlockIds] = useState<number[]>([]);
  const [discovered, setDiscovered] = useState<ImportResourceRef[]>([]);
  const eligible = canImportBlocks(selectedBlocks);

  const start = (blockIds = selectedBlocks.map((block) => block.id)) => {
    if (!blockIds.length) return;
    controller.reset();
    setTargetBlockIds(blockIds);
    setDiscovered([]);
    setDialog('import');
    void controller.startImportDiscovery(blockIds).catch(() => undefined);
  };

  const startPlan = () => {
    controller.reset();
    setDialog('plan');
    void controller.startDiff(targetBlockIds).catch(() => undefined);
  };

  return (
    <>
      <button
        className="icn-button-primary"
        disabled={disabled || (!controller.isActive && !eligible)}
        onClick={() => {
          if (controller.isActive) setDialog('import');
          else start();
        }}
        title={
          controller.isActive
            ? undefined
            : disabled
              ? 'Your role cannot import Blocks'
              : selectedBlocks.length === 0
                ? 'Select new Blocks to import'
                : !eligible
                  ? 'Only new Blocks can be imported'
                  : undefined
        }
        type="button"
      >
        <Download aria-hidden="true" className="size-4" />
        {controller.isActive
          ? 'View active job'
          : `Import selected (${selectedBlocks.length})`}
      </button>
      {dialog === 'import' ? (
        <ImportDialog
          canPlan={targetBlockIds.length > 0}
          controller={controller}
          discovered={discovered}
          onClose={() => setDialog(undefined)}
          onDiscovered={setDiscovered}
          onPlan={startPlan}
          onRestart={() => start(targetBlockIds)}
          open
        />
      ) : null}
      {dialog === 'plan' ? (
        <DiffApplyDialog
          controller={controller}
          onClose={() => setDialog(undefined)}
          onRestart={() => {
            controller.reset();
            void controller.startDiff(targetBlockIds).catch(() => undefined);
          }}
          open
        />
      ) : null}
    </>
  );
}
