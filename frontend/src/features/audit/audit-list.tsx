import { useEffect, useState, type ReactNode } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { ChevronDown, ChevronRight, SlidersHorizontal } from 'lucide-react';
import { Link, useLocation, useSearchParams } from 'react-router-dom';

import type { AuditEntry, AuditEntryBrief } from '../../api/types';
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
import {
  auditKeys,
  auditListQuery,
  listAuditEntries,
  type AuditSource,
} from './api';
import { AuditEntryDetails } from './audit-entry-details';
import { ActiveFilterChips } from './active-filter-chips';
import { AuditFilterFields } from './audit-filter-fields';
import {
  activeAuditFilterChips,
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
  auditSourceOptions,
  objectTypeLabel,
  workflowLabel,
} from './model';

const globalSource: AuditSource = { kind: 'global' };

// Router state that lets the entry detail page link back to the list it was opened from.
export type AuditDetailState = { back?: { label: string; to: string } };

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

type ParamsUpdate = (
  update: (current: URLSearchParams) => URLSearchParams,
) => void;

// A source's entry table with search, filters, sorting, and paging. The caller
// owns `params`, so pages can keep them in the URL and dialogs in local state.
export function AuditEntriesList({
  source,
  params,
  onParamsChange,
  renderEntryId,
  pageSize,
  scrollable = false,
  toolbar = true,
}: {
  source: AuditSource;
  params: URLSearchParams;
  onParamsChange: ParamsUpdate;
  renderEntryId: (entry: AuditEntryBrief & { id: number }) => ReactNode;
  // A fixed page size hides the page-size control.
  pageSize?: number;
  // Caps the height and scrolls only the rows, keeping search and paging in
  // view, for use inside dialogs.
  scrollable?: boolean;
  // Shows search and filters; without it the list only sorts and pages.
  toolbar?: boolean;
}) {
  const options = auditSourceOptions(source);
  const queryClient = useQueryClient();
  const [filtersOpen, setFiltersOpen] = useState(false);
  const [expandedIds, setExpandedIds] = useState<Set<number>>(new Set());
  const [batchIds, setBatchIds] = useState<number[]>();
  const page = positiveInt(params.get('page'), 1);
  const size = pageSize ?? positiveInt(params.get('size'), 50);
  const q = params.get('q') ?? '';
  const sort = params.get('sort') ?? '-created_at';
  const criteria = auditCriteria(params, source);
  const filterCount = activeAuditFilterCount(criteria);
  const chips = activeAuditFilterChips(criteria, q);
  const expansionKey = JSON.stringify([
    source,
    page,
    size,
    q,
    sort,
    criteria.toString(),
  ]);
  const listParams = { page, size, q, sort };
  const entries = useQuery({
    queryKey: auditKeys.list(
      source,
      auditListQuery(source, listParams, criteria),
    ),
    queryFn: ({ signal }) =>
      listAuditEntries(source, listParams, criteria, signal),
  });
  const batchCriteria = new URLSearchParams();
  for (const id of batchIds ?? []) batchCriteria.append('id', String(id));
  const batchParams = {
    page: 1,
    size: batchIds?.length ?? 0,
    detail: true,
  };
  const batch = useQuery({
    queryKey: auditKeys.list(
      source,
      auditListQuery(source, batchParams, batchCriteria),
    ),
    queryFn: ({ signal }) =>
      listAuditEntries(source, batchParams, batchCriteria, signal),
    enabled: false,
    staleTime: Infinity,
  });
  const refetchBatch = batch.refetch;
  const batchItems = batch.data?.items;
  const batchEntries = new Map(
    (batchItems ?? [])
      .filter((entry) => entry.id !== undefined)
      .map((entry) => [entry.id!, entry]),
  );

  useEffect(() => {
    setExpandedIds(new Set());
    setBatchIds(undefined);
  }, [expansionKey]);

  useEffect(() => {
    if (batchIds) void refetchBatch();
  }, [batchIds, refetchBatch]);

  useEffect(() => {
    for (const entry of batchItems ?? []) {
      if (entry.id !== undefined && entry.details_status !== 'forbidden') {
        queryClient.setQueryData(auditKeys.detail(entry.id), entry);
      }
    }
  }, [batchItems, queryClient]);

  function toggleEntry(id: number) {
    setExpandedIds((current) => {
      const next = new Set(current);
      if (next.has(id)) next.delete(id);
      else next.add(id);
      return next;
    });
  }

  function expandPage() {
    const ids = (entries.data?.items ?? []).flatMap((entry) =>
      entry.id === undefined ? [] : [entry.id],
    );
    if (ids.length === 0) return;
    setBatchIds(ids);
    setExpandedIds(new Set(ids));
  }

  function updateParams(changes: Record<string, number | string | undefined>) {
    onParamsChange((current) => {
      const next = new URLSearchParams(current);
      for (const [key, value] of Object.entries(changes)) {
        if (value === undefined || value === '') next.delete(key);
        else next.set(key, String(value));
      }
      return next;
    });
  }

  function setFilters(nextCriteria: URLSearchParams, nextQ: string) {
    onParamsChange((current) => {
      const next = new URLSearchParams(current);
      next.delete('q');
      next.delete('page');
      for (const key of auditFilterKeys(source)) next.delete(key);
      if (nextQ) next.set('q', nextQ);
      for (const [key, value] of nextCriteria) next.append(key, value);
      return next;
    });
  }

  function removeFilters(keys: string[]) {
    onParamsChange((current) => {
      const next = new URLSearchParams(current);
      next.delete('page');
      for (const key of keys) next.delete(key);
      return next;
    });
  }

  const columns: TableColumn<AuditEntry>[] = [
    {
      key: 'expand',
      label: '',
      className: 'w-12',
      render: (entry) => {
        const expanded = entry.id !== undefined && expandedIds.has(entry.id);
        return (
          <button
            aria-controls={`audit-entry-${entry.id}-details`}
            aria-expanded={expanded}
            aria-label={`${expanded ? 'Collapse' : 'Expand'} audit entry #${entry.id}`}
            className="inline-flex size-7 items-center justify-center rounded-sm text-slate-600 hover:bg-slate-100 hover:text-slate-950 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-600 disabled:opacity-50"
            disabled={entry.id === undefined}
            onClick={() => toggleEntry(entry.id!)}
            type="button"
          >
            {expanded ? (
              <ChevronDown aria-hidden="true" className="size-4" />
            ) : (
              <ChevronRight aria-hidden="true" className="size-4" />
            )}
          </button>
        );
      },
    },
    {
      key: 'id',
      label: 'ID',
      sortKey: 'id',
      render: (entry) =>
        entry.id === undefined
          ? '—'
          : renderEntryId({ ...entry, id: entry.id }),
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
    ...(options.objectColumn
      ? [
          {
            key: 'object',
            label: 'Object',
            render: (entry: AuditEntryBrief) => (
              <AuditObjectLink entry={entry} />
            ),
          },
        ]
      : []),
    ...(options.contextColumn
      ? [
          {
            key: 'context',
            label: 'Context',
            render: (entry: AuditEntryBrief) => (
              <AuditContextLink entry={entry} />
            ),
          },
        ]
      : []),
    {
      key: 'actor',
      label: 'Actor',
      render: (entry) => <EntityRefLink entity="user" item={entry.actor} />,
    },
    ...(options.jobColumn
      ? [
          {
            key: 'job',
            label: 'Job',
            render: (entry: AuditEntryBrief) => <AuditJobLink entry={entry} />,
          },
        ]
      : []),
  ];

  return (
    <div className={scrollable ? 'flex max-h-[70vh] flex-col' : undefined}>
      {toolbar ? (
        <SearchForm
          onSearch={(value) => setFilters(criteria, value.trim())}
          placeholder={
            options.objectColumn
              ? 'Search objects, actors, workflows…'
              : 'Search actors…'
          }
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
          {pageSize === undefined ? (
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
          ) : null}
        </SearchForm>
      ) : null}
      {toolbar ? (
        <ActiveFilterChips chips={chips} onRemove={removeFilters} />
      ) : null}
      {entries.data?.items?.length ? (
        <div className="flex flex-wrap items-center gap-2 border-b border-slate-200 px-4 py-3">
          <button
            className="icn-button-secondary"
            disabled={batch.isFetching}
            onClick={expandPage}
            type="button"
          >
            Expand all
          </button>
          <button
            className="icn-button-secondary"
            onClick={() => setExpandedIds(new Set())}
            type="button"
          >
            Collapse all
          </button>
          {batch.isFetching ? (
            <span className="text-sm text-slate-600" role="status">
              Loading details for this page…
            </span>
          ) : null}
        </div>
      ) : null}
      {batch.error ? (
        <div className="p-5">
          <ApiErrorBanner
            error={batch.error}
            onRetry={() => void batch.refetch()}
          />
        </div>
      ) : null}
      <div className={scrollable ? 'min-h-0 flex-1 overflow-auto' : undefined}>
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
          <ServerTable
            columns={columns}
            emptyDescription="Try changing the search or filters."
            emptyTitle="No audit entries found"
            expandedRowId={(entry) => `audit-entry-${entry.id}-details`}
            isExpanded={(entry) =>
              entry.id !== undefined && expandedIds.has(entry.id)
            }
            items={entries.data.items ?? []}
            onSort={(value) => updateParams({ sort: value, page: 1 })}
            renderExpandedRow={(entry) =>
              entry.id === undefined ? null : (
                <AuditEntryDetails
                  batchEntry={batchEntries.get(entry.id)}
                  batchError={Boolean(batch.error)}
                  batchLoading={
                    batch.isFetching || (!batch.data && !batch.error)
                  }
                  batchRequested={batchIds?.includes(entry.id) ?? false}
                  entry={{ ...entry, id: entry.id }}
                />
              )
            }
            rowKey={(entry) => entry.id ?? `${entry.created_at}`}
            sort={sort}
            stickyHeader={scrollable}
          />
        ) : null}
      </div>
      {entries.data ? (
        <Pagination
          lastPage={entries.data.last_page ?? true}
          onPage={(value) => updateParams({ page: value })}
          page={page}
          total={entries.data.total}
        />
      ) : null}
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
    </div>
  );
}

// The URL-backed entry list for pages; entries open the detail page.
export function AuditEntriesPanel({
  source,
  backLabel,
  toolbar,
}: {
  source: AuditSource;
  // Breadcrumb label the entry detail page uses to return to this list.
  backLabel: string;
  // Shows search and filters; without it the list only sorts and pages.
  toolbar?: boolean;
}) {
  const [searchParams, setSearchParams] = useSearchParams();
  const location = useLocation();
  const detailState: AuditDetailState = {
    back: { label: backLabel, to: `${location.pathname}${location.search}` },
  };
  return (
    <Panel>
      <AuditEntriesList
        onParamsChange={setSearchParams}
        params={searchParams}
        renderEntryId={(entry) => (
          <Link
            className="icn-link font-mono"
            state={detailState}
            to={`/audit/${entry.id}`}
          >
            #{entry.id}
          </Link>
        )}
        source={source}
        toolbar={toolbar}
      />
    </Panel>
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
          <AuditEntriesPanel backLabel="Audit Log" source={globalSource} />
        ) : (
          <p role="alert">Only superusers can view the full audit log.</p>
        )}
      </PageContent>
    </>
  );
}
