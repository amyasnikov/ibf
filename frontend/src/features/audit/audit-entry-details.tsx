import { useQuery } from '@tanstack/react-query';

import type { AuditEntry } from '../../api/types';
import { ApiErrorBanner } from '../../components/api-error-banner';
import { StructuredEditor } from '../../components/structured-editor';
import { auditKeys, getAuditEntry } from './api';
import { AuditDiffView } from './diff-view';

export function AuditEntryDetails({
  entry,
  batchEntry,
  batchRequested = false,
  batchLoading = false,
  batchError = false,
}: {
  entry: AuditEntry & { id: number };
  batchEntry?: AuditEntry;
  batchRequested?: boolean;
  batchLoading?: boolean;
  batchError?: boolean;
}) {
  const forbidden = (batchEntry ?? entry).details_status === 'forbidden';
  const detail = useQuery({
    queryKey: auditKeys.detail(entry.id),
    queryFn: ({ signal }) => getAuditEntry(entry.id, signal),
    enabled: !batchRequested && !forbidden,
    staleTime: Infinity,
  });
  const item = batchEntry ?? detail.data;

  if (forbidden) {
    return (
      <p className="p-5 text-sm text-slate-600">
        You do not have permission to view this entry's details.
      </p>
    );
  }
  if (batchRequested) {
    if (batchLoading) {
      return (
        <p className="p-5 text-sm text-slate-600" role="status">
          Loading audit entry details…
        </p>
      );
    }
    if (batchError) {
      return (
        <p className="p-5 text-sm text-slate-600">
          Details could not be loaded. Retry expanding this page.
        </p>
      );
    }
    if (!item) {
      return (
        <p className="p-5 text-sm text-slate-600">
          No details were returned for this entry.
        </p>
      );
    }
  } else if (!item) {
    if (detail.error) {
      return (
        <div className="p-5">
          <ApiErrorBanner
            error={detail.error}
            onRetry={() => void detail.refetch()}
          />
        </div>
      );
    }
    return (
      <p className="p-5 text-sm text-slate-600" role="status">
        Loading audit entry details…
      </p>
    );
  }

  return item.action === 'execute' ? (
    <div className="p-5">
      <StructuredEditor
        disabled
        hideLabel
        label={`Arguments for audit entry #${entry.id}`}
        minHeight="120px"
        onChange={() => undefined}
        value={item.job?.arguments ?? {}}
      />
    </div>
  ) : (
    <AuditDiffView entry={item} />
  );
}
