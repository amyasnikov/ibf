import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { ArrowLeft } from 'lucide-react';

import { ApiErrorBanner } from '../../components/api-error-banner';
import { EntityRefLink } from '../../components/entity-link';
import { formatDate } from '../../components/format';
import { StatusBadge } from '../../components/status-badge';
import { auditKeys, getAuditEntry, type AuditSource } from './api';
import { AuditEntriesList } from './audit-list';
import { AuditDiffView } from './diff-view';
import { actionLabel, actionTone } from './model';

function BlockChangelogEntry({
  id,
  onBack,
}: {
  id: number;
  onBack: () => void;
}) {
  const entry = useQuery({
    queryKey: auditKeys.detail(id),
    queryFn: ({ signal }) => getAuditEntry(id, signal),
  });
  const item = entry.data;

  return (
    <div className="flex max-h-[70vh] flex-col">
      <div className="flex flex-wrap items-center gap-3 border-b border-slate-200 px-5 py-3 text-sm">
        <button className="icn-button-secondary" onClick={onBack} type="button">
          <ArrowLeft aria-hidden="true" className="size-4" />
          Back to changelog
        </button>
        <span className="font-mono text-slate-700">#{id}</span>
        {item ? (
          <>
            <StatusBadge tone={actionTone(item.action)}>
              {actionLabel(item.action)}
            </StatusBadge>
            <span className="text-slate-600">
              {formatDate(item.created_at)} by{' '}
              <EntityRefLink entity="user" item={item.actor} />
            </span>
          </>
        ) : null}
      </div>
      <div className="min-h-0 flex-1 overflow-auto">
        {entry.isPending ? (
          <p className="p-5 text-sm text-slate-600" role="status">
            Loading audit entry…
          </p>
        ) : null}
        {entry.error ? (
          <div className="p-5">
            <ApiErrorBanner
              error={entry.error}
              onRetry={() => void entry.refetch()}
            />
          </div>
        ) : null}
        {item ? <AuditDiffView entry={item} /> : null}
      </div>
    </div>
  );
}

// A block's changelog for its detail dialog. Paging, search, and filters stay
// in local state so they neither leave the dialog nor touch the page URL.
export function BlockChangelog({
  scopeId,
  blockId,
}: {
  scopeId: number;
  blockId: number;
}) {
  const [params, setParams] = useState(() => new URLSearchParams());
  const [openEntry, setOpenEntry] = useState<number>();
  const source: AuditSource = { kind: 'block', scopeId, blockId };

  if (openEntry !== undefined) {
    return (
      <BlockChangelogEntry
        id={openEntry}
        onBack={() => setOpenEntry(undefined)}
      />
    );
  }

  return (
    <AuditEntriesList
      onParamsChange={(update) => setParams((current) => update(current))}
      pageSize={25}
      params={params}
      scrollable
      toolbar={false}
      renderEntryId={(entry) => (
        <button
          aria-label={`Show audit entry #${entry.id}`}
          className="icn-link font-mono"
          onClick={() => setOpenEntry(entry.id)}
          type="button"
        >
          #{entry.id}
        </button>
      )}
      source={source}
    />
  );
}
