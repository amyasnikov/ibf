import { useQuery } from '@tanstack/react-query';
import { Play } from 'lucide-react';

import { ApiErrorBanner } from '../../components/api-error-banner';
import { Modal } from '../../components/modal';
import { listBlocks, tenantKeys } from './api';
import { applyConfirmScope } from './apply-confirm';

export function ApplyConfirmDialog({
  onClose,
  onConfirm,
  open,
  pending = false,
  selectedBlocks = [],
  tenantId,
  totalBlocks,
}: {
  onClose: () => void;
  onConfirm: () => void;
  open: boolean;
  pending?: boolean;
  selectedBlocks?: { id: number; name: string }[];
  tenantId: number;
  totalBlocks?: number;
}) {
  const needsTotal = totalBlocks === undefined;
  const countQuery = useQuery({
    queryKey: [...tenantKeys.detail(tenantId), 'block-count'],
    queryFn: async () => {
      const page = await listBlocks(tenantId, { page: 1, size: 1 });
      return page.total ?? 0;
    },
    enabled: open && needsTotal,
  });
  const total = totalBlocks ?? countQuery.data;
  const loading = needsTotal && countQuery.isPending;
  const error = needsTotal ? countQuery.error : null;
  const selectedNames = selectedBlocks.map(
    (block) => block.name || `Resource Block #${block.id}`,
  );
  const scope =
    total === undefined ? undefined : applyConfirmScope(selectedNames, total);

  return (
    <Modal
      description="Apply pushes infrastructure changes. Confirm the scope before continuing."
      onClose={onClose}
      open={open}
      title="Confirm Apply"
    >
      <div className="space-y-4 p-5">
        {loading ? (
          <p className="text-sm text-slate-600" role="status">
            Loading Resource Block count…
          </p>
        ) : null}
        {error ? (
          <ApiErrorBanner
            error={error}
            onRetry={() => void countQuery.refetch()}
          />
        ) : null}
        {scope?.kind === 'full' ? (
          <p className="text-sm text-slate-700">
            This will apply a <strong>full</strong> update to all{' '}
            <strong>{scope.totalCount}</strong> Resource Blocks on this tenant.
          </p>
        ) : null}
        {scope?.kind === 'partial' && scope.names ? (
          <>
            <p className="text-sm text-slate-700">
              This will apply a <strong>partial</strong> update to{' '}
              <strong>
                {scope.selectedCount}/{scope.totalCount}
              </strong>{' '}
              Resource Blocks:
            </p>
            <ul className="max-h-48 list-disc overflow-y-auto rounded-md border border-slate-200 bg-slate-50 px-5 py-3 text-sm text-slate-800">
              {selectedBlocks.map((block) => (
                <li key={block.id}>
                  {block.name || `Resource Block #${block.id}`}
                </li>
              ))}
            </ul>
          </>
        ) : null}
        {scope?.kind === 'partial' && !scope.names ? (
          <p className="text-sm text-slate-700">
            This will apply a <strong>partial</strong> update to{' '}
            <strong>
              {scope.selectedCount}/{scope.totalCount}
            </strong>{' '}
            Resource Blocks.
          </p>
        ) : null}
      </div>
      <footer className="flex justify-end gap-2 border-t border-slate-200 px-5 py-4">
        <button
          className="icn-button-secondary"
          disabled={pending}
          onClick={onClose}
          type="button"
        >
          Cancel
        </button>
        <button
          className="icn-button-danger"
          disabled={pending || loading || !!error || scope === undefined}
          onClick={onConfirm}
          type="button"
        >
          <Play aria-hidden="true" className="size-4" />
          {pending ? 'Applying…' : 'Confirm Apply'}
        </button>
      </footer>
    </Modal>
  );
}
