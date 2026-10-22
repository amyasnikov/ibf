import { useQuery } from '@tanstack/react-query';
import { Link, useLocation, useParams } from 'react-router-dom';

import { ApiErrorBanner } from '../../components/api-error-banner';
import { EntityRefLink } from '../../components/entity-link';
import { formatDate } from '../../components/format';
import {
  DetailGrid,
  EmptyState,
  PageContent,
  Panel,
} from '../../components/page';
import { PageHeader } from '../../components/page-header';
import { StatusBadge } from '../../components/status-badge';
import { StructuredEditor } from '../../components/structured-editor';
import { positiveInt } from '../admin/params';
import { auditKeys, getAuditEntry } from './api';
import {
  AuditContextLink,
  AuditJobLink,
  AuditObjectLink,
  type AuditDetailState,
} from './audit-list';
import { AuditDiffView } from './diff-view';
import { actionLabel, actionTone, auditEntryTitle } from './model';

const defaultListCrumb = { label: 'Audit Log', to: '/audit' };

export function AuditEntryDetailPage() {
  const params = useParams();
  const state = useLocation().state as AuditDetailState | null;
  const listCrumb = state?.back ?? defaultListCrumb;
  const id = positiveInt(params.entryId ?? null, 0);
  const entry = useQuery({
    queryKey: auditKeys.detail(id),
    queryFn: ({ signal }) => getAuditEntry(id, signal),
    enabled: id > 0,
  });

  if (id <= 0) {
    return (
      <>
        <PageHeader
          breadcrumbs={[listCrumb, { label: 'Invalid entry' }]}
          title="Invalid audit entry"
        />
        <PageContent>
          <Panel>
            <EmptyState
              action={
                <Link className="icn-link" to={listCrumb.to}>
                  Return to {listCrumb.label.toLowerCase()}
                </Link>
              }
              description="The audit entry ID in this URL is not valid."
              title="Audit entry not found"
            />
          </Panel>
        </PageContent>
      </>
    );
  }

  if (!entry.data) {
    return (
      <>
        <PageHeader
          breadcrumbs={[listCrumb, { label: `#${id}` }]}
          title={`Audit entry #${id}`}
        />
        <PageContent>
          {entry.error ? (
            <ApiErrorBanner
              error={entry.error}
              onRetry={() => void entry.refetch()}
            />
          ) : (
            <p className="text-sm text-slate-600" role="status">
              Loading audit entry…
            </p>
          )}
        </PageContent>
      </>
    );
  }

  const item = entry.data;

  return (
    <>
      <PageHeader
        badge={{
          label: actionLabel(item.action),
          tone: actionTone(item.action),
        }}
        breadcrumbs={[listCrumb, { label: `#${id}` }]}
        title={auditEntryTitle(item)}
      />
      <PageContent>
        <Panel title="Summary">
          <DetailGrid
            className="lg:grid-cols-3"
            items={[
              { label: 'Time', value: formatDate(item.created_at) },
              {
                label: 'Action',
                value: (
                  <StatusBadge tone={actionTone(item.action)}>
                    {actionLabel(item.action)}
                  </StatusBadge>
                ),
              },
              {
                label: 'Actor',
                value: <EntityRefLink entity="user" item={item.actor} />,
              },
              { label: 'Object', value: <AuditObjectLink entry={item} /> },
              { label: 'Context', value: <AuditContextLink entry={item} /> },
              { label: 'Job', value: <AuditJobLink entry={item} /> },
            ]}
          />
        </Panel>
        {item.action === 'execute' ? (
          <Panel title="Arguments">
            <div className="p-5">
              <StructuredEditor
                disabled
                hideLabel
                label="Arguments"
                minHeight="120px"
                onChange={() => undefined}
                value={item.job?.arguments ?? {}}
              />
            </div>
          </Panel>
        ) : (
          <Panel
            description="Recorded field changes. Secret values are never stored."
            title="Changes"
          >
            <AuditDiffView entry={item} />
          </Panel>
        )}
      </PageContent>
    </>
  );
}
