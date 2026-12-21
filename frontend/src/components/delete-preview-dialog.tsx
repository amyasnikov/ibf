import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Trash2 } from 'lucide-react';
import { Link } from 'react-router-dom';

import { apiRequest, deleteJson } from '../api/client';
import { entityLabel, entityPath } from '../api/entity-links';
import type { DeletePreview } from '../api/types';
import { getBlock, scopeKeys } from '../features/scopes/api';
import { ApiErrorBanner } from './api-error-banner';
import { Modal } from './modal';

// Links a deletion blocker; a block link first resolves the block's scope.
export function DeletePreviewItemLink({
  entity,
  id,
  label,
  onNavigate,
}: {
  entity: string | undefined;
  id: number | undefined;
  label: string;
  onNavigate?: () => void;
}) {
  const block = useQuery({
    queryKey: scopeKeys.block(id ?? 0),
    queryFn: ({ signal }) => getBlock(id!, signal),
    enabled: entity === 'block' && id !== undefined,
    staleTime: 60_000,
  });
  const scopeId = entity === 'block' ? block.data?.scope?.id : undefined;
  const path = entityPath(entity, id, { scopeId });
  const isPending = entity === 'block' && block.isPending;

  if (isPending) {
    return <span className="text-slate-500">{label}</span>;
  }

  if (!path) {
    return <span>{label}</span>;
  }

  return (
    <Link className="icn-link" onClick={onNavigate} to={path}>
      {label}
    </Link>
  );
}

function PreviewSection({
  title,
  section,
  onNavigate,
}: {
  title: string;
  section: DeletePreview['preventing_deletion'];
  onNavigate: () => void;
}) {
  if (!section?.total) return null;
  return (
    <section className="rounded-md border border-slate-200 p-3">
      <h3 className="text-sm font-semibold text-slate-900">
        {title} ({section.total})
      </h3>
      <div className="mt-3 space-y-3">
        {section.entities?.map((entity, index) => (
          <div key={`${entity.entity ?? 'entity'}-${index}`}>
            <h4 className="text-sm font-semibold text-slate-900">
              {entityLabel(entity.entity)}
            </h4>
            <p className="mt-1 text-sm text-slate-700">
              {entity.items?.length
                ? entity.items.map((item, itemIndex) => {
                    const label = item.name || `#${item.id}`;
                    return (
                      <span key={item.id ?? `${label}-${itemIndex}`}>
                        {itemIndex > 0 ? ', ' : null}
                        <DeletePreviewItemLink
                          entity={entity.entity}
                          id={item.id}
                          label={label}
                          onNavigate={onNavigate}
                        />
                      </span>
                    );
                  })
                : `${entity.total ?? 0} item(s)`}
            </p>
          </div>
        ))}
      </div>
    </section>
  );
}

type ConfirmationTarget = Omit<
  NonNullable<DeletePreview['target']>,
  'entity'
> & {
  entity?: string;
};

function DeletePreviewTarget({
  target,
  onNavigate,
}: {
  target: ConfirmationTarget | undefined;
  onNavigate: () => void;
}) {
  const label = target?.name || `${target?.entity ?? 'entity'} #${target?.id}`;
  const block = useQuery({
    queryKey: scopeKeys.block(target?.id ?? 0),
    queryFn: ({ signal }) => getBlock(target!.id!, signal),
    enabled: target?.entity === 'block' && target.id !== undefined,
    staleTime: 60_000,
  });
  const scopeId =
    target?.entity === 'block' ? block.data?.scope?.id : undefined;
  const path = entityPath(target?.entity, target?.id, { scopeId });
  const isPending = target?.entity === 'block' && block.isPending;

  return (
    <p className="text-sm text-slate-700">
      Target:{' '}
      {isPending ? (
        <strong>{label}</strong>
      ) : path ? (
        <Link className="icn-link font-semibold" onClick={onNavigate} to={path}>
          {label}
        </Link>
      ) : (
        <strong>{label}</strong>
      )}
    </p>
  );
}

export function DeletePreviewDialog({
  open,
  path,
  preview: previewEnabled = true,
  target: confirmationTarget,
  invalidate = [],
  onClose,
  onDeleted,
}: {
  open: boolean;
  path: string;
  preview?: boolean;
  target?: ConfirmationTarget;
  invalidate?: readonly (readonly unknown[])[];
  onClose: () => void;
  onDeleted?: (preview: DeletePreview | undefined) => void;
}) {
  const queryClient = useQueryClient();
  const preview = useQuery({
    queryKey: ['delete-preview', path],
    queryFn: () => apiRequest<DeletePreview>(`${path}/delete-preview`),
    enabled: open && previewEnabled,
    retry: false,
  });
  const deletion = useMutation({
    mutationFn: async () => {
      const confirmedPreview = previewEnabled ? preview.data : undefined;
      await deleteJson(path);
      return confirmedPreview;
    },
    onSuccess: async (confirmedPreview) => {
      await Promise.all(
        invalidate.map((queryKey) =>
          queryClient.invalidateQueries({ queryKey: [...queryKey] }),
        ),
      );
      onClose();
      onDeleted?.(confirmedPreview);
    },
  });
  const data:
    | (Omit<DeletePreview, 'target'> & { target?: ConfirmationTarget })
    | undefined = previewEnabled
    ? preview.data
    : { target: confirmationTarget, can_delete: true };
  const target = data?.target;
  const impacts = [
    data?.preventing_deletion?.total ? 'dependencies' : null,
    data?.cascade_deleted?.total ? 'cascades' : null,
  ]
    .filter(Boolean)
    .join(' and ');

  return (
    <Modal
      description={impacts ? `Review ${impacts} before confirming.` : undefined}
      onClose={onClose}
      open={open}
      title={`Confirm deleting ${target?.entity === 'infra_scope' ? 'scope' : (target?.entity?.replaceAll('_', ' ') ?? 'item')}`}
    >
      <div className="space-y-4 p-5">
        {previewEnabled && preview.isPending ? (
          <p className="text-sm text-slate-600" role="status">
            Loading deletion impact…
          </p>
        ) : null}
        {previewEnabled && preview.error ? (
          <ApiErrorBanner
            error={preview.error}
            onRetry={() => void preview.refetch()}
          />
        ) : null}
        {data ? (
          <>
            <DeletePreviewTarget onNavigate={onClose} target={target} />
            <PreviewSection
              onNavigate={onClose}
              section={data.preventing_deletion}
              title="Prevents deletion"
            />
            <PreviewSection
              onNavigate={onClose}
              section={data.cascade_deleted}
              title="Deleted with this item"
            />
            {!data.can_delete ? (
              <p className="rounded-md bg-red-50 p-3 text-sm text-red-800">
                This item cannot be deleted until the preventing relationships
                are removed.
              </p>
            ) : null}
          </>
        ) : null}
        {deletion.error ? <ApiErrorBanner error={deletion.error} /> : null}
      </div>
      <footer className="flex justify-end gap-2 border-t border-slate-200 px-5 py-4">
        <button
          className="icn-button-secondary"
          onClick={onClose}
          type="button"
        >
          Cancel
        </button>
        <button
          className="icn-button-danger"
          disabled={!data?.can_delete || deletion.isPending}
          onClick={() => deletion.mutate()}
          type="button"
        >
          <Trash2 aria-hidden="true" className="size-4" />
          {deletion.isPending ? 'Deleting…' : 'Delete'}
        </button>
      </footer>
    </Modal>
  );
}
