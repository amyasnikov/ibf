import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { SlidersHorizontal } from 'lucide-react';
import { Link, useSearchParams } from 'react-router-dom';

import type { AuditEntryBrief } from '../../api/types';
import { ApiErrorBanner } from '../../components/api-error-banner';
import { EntityRefLink } from '../../components/entity-link';
import { FilterDialog } from '../../components/filter-dialog';
import { formatDate } from '../../components/format';
import { PageContent, Panel } from '../../components/page';
import { PageHeader } from '../../components/page-header';
import {
  Pagination,
  SearchForm,
  ServerTable,
  type TableColumn,
} from '../../components/server-table';
import { StatusBadge } from '../../components/status-badge';
import { positiveInt } from '../admin/params';
import { useCurrentUser } from '../auth/use-current-user';
import { auditKeys, listAuditEntries, type AuditSource } from './api';
import { AuditFilterFields } from './audit-filter-fields';
import {
  activeAuditFilterCount,
  auditCriteria,
  auditFilterDraft,
  auditFilterKeys,
  auditFilterParams,
  emptyAuditFilter,
} from './filters';
import {
  actionLabel,
  actionTone,
  objectTypeLabel,
  workflowLabel,
} from './model';

const globalSource: AuditSource = { kind: 'global' };

export function AuditObjectLink({ entry }: { entry: AuditEntryBrief }) {
  const scopeId =
    entry.context?.entity_type === 'infra_scope' ? entry.context.id : undefined;
  return (
    <span className="flex flex-col">
      <span className="text-xs text-slate-500">
        {objectTypeLabel(entry.object?.entity_type)}
      </span>
      {entry.action === 'delete' ? (
        // The object no longer exists, so show its recorded name without a link.
        <span>
          {entry.object?.name?.trim() || '—'}
          {entry.object?.id ? (
            <span className="ml-1 font-mono text-xs text-slate-500">
              #{entry.object.id}
            </span>
          ) : null}
        </span>
      ) : (
        <EntityRefLink
          entity={entry.object?.entity_type ?? ''}
          item={entry.object}
          scopeId={scopeId}
        />
      )}
    </span>
  );
}

export function AuditContextLink({ entry }: { entry: AuditEntryBrief }) {
  if (!entry.context?.entity_type) {
    return <>{entry.context?.name?.trim() || '—'}</>;
  }
  return (
    <span className="flex flex-col">
      <span className="text-xs text-slate-500">
        {objectTypeLabel(entry.context.entity_type)}
      </span>
      <EntityRefLink entity={entry.context.entity_type} item={entry.context} />
    </span>
  );
}

export function AuditJobLink({ entry }: { entry: AuditEntryBrief }) {
  if (!entry.job?.id) return <>—</>;
  return (
    <Link className="icn-link capitalize" to={`/jobs/${entry.job.id}`}>
      {workflowLabel(entry.job.workflow)} #{entry.job.id}
    </Link>
  );
}

export function AuditEntriesPanel({ source }: { source: AuditSource }) {
  const [searchParams, setSearchParams] = useSearchParams();
  const [filtersOpen, setFiltersOpen] = useState(false);
  const page = positiveInt(searchParams.get('page'), 1);
  const size = positiveInt(searchParams.get('size'), 50);
  const q = searchParams.get('q') ?? '';
  const sort = searchParams.get('sort') ?? '-created_at';
  const criteria = auditCriteria(searchParams, source);
  const filterCount = activeAuditFilterCount(criteria);
  const entries = useQuery({
    queryKey: auditKeys.list(source, searchParams.toString()),
    queryFn: ({ signal }) =>
      listAuditEntries(source, { page, size, q, sort }, criteria, signal),
  });

  function updateParams(changes: Record<string, number | string | undefined>) {
    setSearchParams((current) => {
      const next = new URLSearchParams(current);
      for (const [key, value] of Object.entries(changes)) {
        if (value === undefined || value === '') next.delete(key);
        else next.set(key, String(value));
      }
      return next;
    });
  }

  function setFilters(nextCriteria: URLSearchParams, nextQ: string) {
    setSearchParams((current) => {
      const next = new URLSearchParams(current);
      next.delete('q');
      next.delete('page');
      for (const key of auditFilterKeys(source)) next.delete(key);
      if (nextQ) next.set('q', nextQ);
      for (const [key, value] of nextCriteria) next.append(key, value);
      return next;
    });
  }

  const columns: TableColumn<AuditEntryBrief>[] = [
    {
      key: 'id',
      label: 'ID',
      sortKey: 'id',
      render: (entry) =>
        entry.id === undefined ? (
          '—'
        ) : (
          <Link className="icn-link font-mono" to={`/audit/${entry.id}`}>
            #{entry.id}
          </Link>
        ),
    },
    {
      key: 'created_at',
      label: 'Time',
      sortKey: 'created_at',
      className: 'whitespace-nowrap',
      render: (entry) => formatDate(entry.created_at),
    },
    {
      key: 'action',
      label: 'Action',
      sortKey: 'action',
      render: (entry) => (
        <StatusBadge tone={actionTone(entry.action)}>
          {actionLabel(entry.action)}
        </StatusBadge>
      ),
    },
    {
      key: 'object',
      label: 'Object',
      render: (entry) => <AuditObjectLink entry={entry} />,
    },
    {
      key: 'context',
      label: 'Context',
      render: (entry) => <AuditContextLink entry={entry} />,
    },
    {
      key: 'actor',
      label: 'Actor',
      render: (entry) => <EntityRefLink entity="user" item={entry.actor} />,
    },
    {
      key: 'job',
      label: 'Job',
      render: (entry) => <AuditJobLink entry={entry} />,
    },
  ];

  return (
    <>
      <Panel>
        <SearchForm
          onSearch={(value) => setFilters(criteria, value.trim())}
          placeholder="Search objects, actors, workflows…"
          value={q}
        >
          <button
            className="icn-button-secondary"
            onClick={() => setFiltersOpen(true)}
            type="button"
          >
            <SlidersHorizontal aria-hidden="true" className="size-4" /> Filters
            {filterCount > 0 ? (
              <span className="rounded-full bg-blue-600 px-1.5 text-xs font-semibold text-white">
                {filterCount}
              </span>
            ) : null}
          </button>
          <label>
            <span className="sr-only">Page size</span>
            <select
              aria-label="Page size"
              className="icn-input"
              onChange={(event) =>
                updateParams({ size: event.target.value, page: 1 })
              }
              value={size}
            >
              {[25, 50, 100, 200].map((option) => (
                <option key={option} value={option}>
                  {option} per page
                </option>
              ))}
            </select>
          </label>
        </SearchForm>
        {entries.isPending ? (
          <p className="p-5 text-sm text-slate-600" role="status">
            Loading audit entries…
          </p>
        ) : null}
        {entries.error ? (
          <div className="p-5">
            <ApiErrorBanner
              error={entries.error}
              onRetry={() => void entries.refetch()}
            />
          </div>
        ) : null}
        {entries.data ? (
          <>
            <ServerTable
              columns={columns}
              emptyDescription="Try changing the search or filters."
              emptyTitle="No audit entries found"
              items={entries.data.items ?? []}
              onSort={(value) => updateParams({ sort: value, page: 1 })}
              rowKey={(entry) => entry.id ?? `${entry.created_at}`}
              sort={sort}
            />
            <Pagination
              lastPage={entries.data.last_page ?? true}
              onPage={(value) => updateParams({ page: value })}
              page={page}
              total={entries.data.total}
            />
          </>
        ) : null}
      </Panel>
      {filtersOpen ? (
        <FilterDialog
          empty={emptyAuditFilter}
          fields={(draft, setDraft) => (
            <AuditFilterFields
              draft={draft}
              onChange={setDraft}
              source={source}
            />
          )}
          initial={auditFilterDraft(criteria, q)}
          onApply={(draft) => {
            setFilters(auditFilterParams(draft, source), draft.search.trim());
            setFiltersOpen(false);
          }}
          onClose={() => setFiltersOpen(false)}
          title="Filter audit entries"
        />
      ) : null}
    </>
  );
}

export function AuditPage() {
  const user = useCurrentUser();
  if (!user.data) return null;
  return (
    <>
      <PageHeader
        description="Changes and workflow runs across all teams, infras, and scopes."
        title="Audit Log"
      />
      <PageContent>
        {user.data.is_superuser ? (
          <AuditEntriesPanel source={globalSource} />
        ) : (
          <p role="alert">Only superusers can view the full audit log.</p>
        )}
      </PageContent>
    </>
  );
}
