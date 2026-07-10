import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Trash2 } from 'lucide-react';
import { Link } from 'react-router-dom';

import { apiRequest, deleteJson } from '../api/client';
import type { DeletePreview } from '../api/types';
import { ApiErrorBanner } from './api-error-banner';
import { Modal } from './modal';

function entityPath(entity: string | undefined, id: number | undefined) {
  if (!entity || !id) return undefined;
  const roots: Record<string, string> = {
    user: '/admin/users',
    team: '/admin/teams',
    data_source: '/datasources',
    data_file: '/files',
    infra: '/infras',
    provider_type: '/provider-types',
    provider: '/providers',
    block_template: '/block-templates',
    infra_tenant: '/tenants',
    job: '/jobs',
  };
  const root = roots[entity];
  if (!root) return undefined;
  if (entity === 'data_source') return `${root}/${id}/files`;
  if (entity === 'infra') return `${root}/${id}/overview`;
  if (entity === 'infra_tenant') return `${root}/${id}/blocks`;
  return `${root}/${id}`;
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
      <ul className="mt-2 space-y-2 text-sm text-slate-700">
        {section.entities?.map((entity, index) => (
          <li key={`${entity.entity ?? 'entity'}-${index}`}>
            <span className="font-medium">{entity.entity ?? 'Entity'}:</span>{' '}
            {entity.items?.length
              ? entity.items.map((item, itemIndex) => {
                  const path = entityPath(entity.entity, item.id);
                  const label = item.name || `#${item.id}`;
                  return (
                    <span key={item.id ?? `${label}-${itemIndex}`}>
                      {itemIndex > 0 ? ', ' : null}
                      {path ? (
                        <Link
                          className="icn-link"
                          onClick={onNavigate}
                          to={path}
                        >
                          {label}
                        </Link>
                      ) : (
                        label
                      )}
                    </span>
                  );
                })
              : `${entity.total ?? 0} item(s)`}
          </li>
        ))}
      </ul>
    </section>
  );
}

export function DeletePreviewDialog({
  open,
  path,
  invalidate = [],
  onClose,
  onDeleted,
}: {
  open: boolean;
  path: string;
  invalidate?: readonly (readonly unknown[])[];
  onClose: () => void;
  onDeleted?: () => void;
}) {
  const queryClient = useQueryClient();
  const preview = useQuery({
    queryKey: ['delete-preview', path],
    queryFn: () => apiRequest<DeletePreview>(`${path}/delete-preview`),
    enabled: open,
    retry: false,
  });
  const deletion = useMutation({
    mutationFn: () => deleteJson(path),
    onSuccess: async () => {
      await Promise.all(
        invalidate.map((queryKey) =>
          queryClient.invalidateQueries({ queryKey: [...queryKey] }),
        ),
      );
      onClose();
      onDeleted?.();
    },
  });
  const target = preview.data?.target;

  return (
    <Modal
      description="Review dependencies and cascades before confirming."
      onClose={onClose}
      open={open}
      title="Delete preview"
    >
      <div className="space-y-4 p-5">
        {preview.isPending ? (
          <p className="text-sm text-slate-600" role="status">
            Loading deletion impact…
          </p>
        ) : null}
        {preview.error ? (
          <ApiErrorBanner
            error={preview.error}
            onRetry={() => void preview.refetch()}
          />
        ) : null}
        {preview.data ? (
          <>
            <p className="text-sm text-slate-700">
              Target:{' '}
              <strong>
                {target?.name || `${target?.entity ?? 'entity'} #${target?.id}`}
              </strong>
            </p>
            <PreviewSection
              onNavigate={onClose}
              section={preview.data.preventing_deletion}
              title="Prevents deletion"
            />
            <PreviewSection
              onNavigate={onClose}
              section={preview.data.cascade_deleted}
              title="Deleted with this item"
            />
            {!preview.data.can_delete ? (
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
          disabled={!preview.data?.can_delete || deletion.isPending}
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
