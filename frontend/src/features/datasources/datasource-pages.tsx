import { useMemo, useState } from 'react';
import {
  useMutation,
  useQueries,
  useQuery,
  useQueryClient,
} from '@tanstack/react-query';
import { Pencil, Plus, RefreshCw, Trash2 } from 'lucide-react';
import {
  Link,
  useNavigate,
  useParams,
  useSearchParams,
} from 'react-router-dom';

import type { DataFile, DataSourceBrief, EntityLink } from '../../api/types';
import { ApiErrorBanner } from '../../components/api-error-banner';
import { DeletePreviewDialog } from '../../components/delete-preview-dialog';
import { EntityRefLink } from '../../components/entity-link';
import { formatDate } from '../../components/format';
import { Modal } from '../../components/modal';
import { EmptyState, PageContent, Panel } from '../../components/page';
import { PageHeader } from '../../components/page-header';
import {
  Pagination,
  SearchForm,
  ServerTable,
  type TableColumn,
} from '../../components/server-table';
import { StatusBadge } from '../../components/status-badge';
import { useCurrentUser } from '../auth/use-current-user';
import { JobProgress, useTrackedJob } from '../jobs';
import { useDataSourceAccess } from './hooks';
import { DataSourceMetadata, DataSourceTabs } from './shared';
import {
  DATA_SOURCE_OWNER_ONLY_TOOLTIP,
  canManageDataSource,
  dataSourceRole,
  dataSourceRoleTone,
  dataSourceTypeLabel,
  isSynchronizedDataSource,
} from './model';
import {
  createFile,
  dataSourceKeys,
  getDataSource,
  listDataSources,
  listFiles,
  listTeams,
  syncDataSource,
} from './api';

function positiveInt(value: string | undefined, fallback = 1): number {
  const parsed = Number(value);
  return Number.isInteger(parsed) && parsed > 0 ? parsed : fallback;
}

function sourceTypeTone(type: string | undefined) {
  return isSynchronizedDataSource(type)
    ? ('info' as const)
    : ('neutral' as const);
}

export function DataSourceListPage() {
  const currentUser = useCurrentUser();
  const navigate = useNavigate();
  const [params, setParams] = useSearchParams();
  const [deleting, setDeleting] = useState<DataSourceBrief>();
  const allTeams = useQuery({
    queryKey: ['teams', 'data-source-access'],
    queryFn: listTeams,
    enabled: Boolean(currentUser.data?.is_superuser),
  });
  const teamLinks = useMemo<EntityLink[]>(() => {
    if (currentUser.data?.is_superuser) {
      return (allTeams.data?.items ?? []).map((team) => ({
        id: team.id,
        name: team.short_name,
      }));
    }
    return currentUser.data?.teams ?? [];
  }, [allTeams.data?.items, currentUser.data]);
  const q = params.get('q') ?? '';
  const sort = params.get('sort') ?? '-created_at';
  const page = positiveInt(params.get('page') ?? undefined);
  const size = positiveInt(params.get('size') ?? undefined, 50);
  const requestedTeamId = positiveInt(params.get('team') ?? undefined, 0);
  const selectedTeam = teamLinks.find((team) => team.id === requestedTeamId);
  const accessLoading =
    currentUser.isPending ||
    (Boolean(currentUser.data?.is_superuser) && allTeams.isPending);
  const inaccessibleTeam =
    !accessLoading && requestedTeamId > 0 && !selectedTeam;
  const queriedTeams = inaccessibleTeam
    ? []
    : selectedTeam
      ? [selectedTeam]
      : teamLinks;
  const paged = Boolean(selectedTeam) || queriedTeams.length <= 1;
  const queryPage = paged ? page : 1;
  const sourceQueries = useQueries({
    queries: queriedTeams
      .filter((team) => team.id)
      .map((team) => ({
        queryKey: dataSourceKeys.team(
          team.id!,
          `${queryPage}|${size}|${q}|${sort}`,
        ),
        queryFn: () =>
          listDataSources(team.id!, { page: queryPage, size, q, sort }),
        refetchInterval: (query: {
          state: { data?: { items?: DataSourceBrief[] } };
        }) =>
          query.state.data?.items?.some((source) =>
            Boolean(source.locked_by_job?.id),
          )
            ? 2000
            : false,
      })),
  });
  const groups = queriedTeams.map((team, index) => ({
    team,
    query: sourceQueries[index],
    items: sourceQueries[index]?.data?.items ?? [],
  }));
  const sources = groups.flatMap((group) => group.items);
  const firstError =
    (currentUser.data?.is_superuser ? allTeams.error : undefined) ??
    sourceQueries.find((query) => query.error)?.error;
  const loading =
    accessLoading || sourceQueries.some((query) => query.isPending);

  function updateParams(values: Record<string, string | number | undefined>) {
    const next = new URLSearchParams(params);
    for (const [name, value] of Object.entries(values)) {
      if (value !== undefined && value !== '') next.set(name, String(value));
      else next.delete(name);
    }
    setParams(next);
  }

  const columns: TableColumn<DataSourceBrief>[] = [
    {
      key: 'name',
      label: 'Name',
      sortKey: 'name',
      render: (sourceItem) => (
        <Link className="icn-link" to={`/datasources/${sourceItem.id}/files`}>
          {sourceItem.name || `Source #${sourceItem.id}`}
        </Link>
      ),
    },
    {
      key: 'type',
      label: 'Type',
      sortKey: 'type',
      render: (source) => (
        <StatusBadge tone={sourceTypeTone(source.type)}>
          {dataSourceTypeLabel(source.type)}
        </StatusBadge>
      ),
    },
    {
      key: 'team',
      label: 'Team',
      render: (source) => <EntityRefLink entity="team" item={source.team} />,
    },
    {
      key: 'files',
      label: 'Files',
      render: (source) => source.data_file_count ?? 0,
    },
    {
      key: 'syncable',
      label: 'Syncable',
      render: (source) => (source.syncable ? 'Yes' : 'No'),
    },
    {
      key: 'active-job',
      label: 'Active job',
      render: (source) =>
        source.locked_by_job?.id ? (
          <Link className="icn-link" to={`/jobs/${source.locked_by_job.id}`}>
            #{source.locked_by_job.id}
          </Link>
        ) : (
          '—'
        ),
    },
    {
      key: 'actions',
      label: 'Actions',
      render: (source) => {
        const canManage = canManageDataSource(
          dataSourceRole(currentUser.data, source),
        );
        return (
          <div className="flex gap-1">
            <button
              aria-label={`Edit ${source.name}`}
              className="rounded-md p-2 text-slate-500 hover:bg-slate-100 hover:text-slate-950 disabled:text-slate-300"
              disabled={!canManage || Boolean(source.locked_by_job?.id)}
              onClick={() =>
                source.id &&
                navigate(`/datasources/${source.id}/settings`, {
                  state: { editing: true },
                })
              }
              title={
                !canManage
                  ? DATA_SOURCE_OWNER_ONLY_TOOLTIP
                  : source.locked_by_job?.id
                    ? 'A sync job is running.'
                    : 'Edit data source'
              }
              type="button"
            >
              <Pencil aria-hidden="true" className="size-4" />
            </button>
            <button
              aria-label={`Delete ${source.name}`}
              className="rounded-md p-2 text-slate-500 hover:bg-red-50 hover:text-red-700 disabled:text-slate-300"
              disabled={!canManage || Boolean(source.locked_by_job?.id)}
              onClick={() => setDeleting(source)}
              title={
                !canManage
                  ? DATA_SOURCE_OWNER_ONLY_TOOLTIP
                  : source.locked_by_job?.id
                    ? 'A sync job is running.'
                    : 'Preview deletion'
              }
              type="button"
            >
              <Trash2 aria-hidden="true" className="size-4" />
            </button>
          </div>
        );
      },
    },
  ];

  return (
    <>
      <PageHeader
        actions={
          <Link className="icn-button-primary" to="/datasources/new">
            <Plus aria-hidden="true" className="size-4" />
            Create data source
          </Link>
        }
        description="Manage team-owned local files and synchronized Git and REST sources."
        title="Data Sources"
      />
      <PageContent>
        {firstError ? <ApiErrorBanner error={firstError} /> : null}
        <Panel>
          <SearchForm
            onSearch={(value) => updateParams({ q: value, page: 1 })}
            value={q}
          >
            <label>
              <span className="sr-only">Filter by team</span>
              <select
                aria-label="Filter by team"
                className="icn-input min-w-40"
                onChange={(event) =>
                  updateParams({ team: event.target.value, page: 1 })
                }
                value={
                  inaccessibleTeam ? requestedTeamId : (selectedTeam?.id ?? '')
                }
              >
                <option value="">All accessible teams</option>
                {inaccessibleTeam ? (
                  <option disabled value={requestedTeamId}>
                    Team #{requestedTeamId} is not accessible
                  </option>
                ) : null}
                {teamLinks.map((team) => (
                  <option key={team.id} value={team.id}>
                    {team.name || `Team #${team.id}`}
                  </option>
                ))}
              </select>
            </label>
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
                    {option} per team
                  </option>
                ))}
              </select>
            </label>
          </SearchForm>
          {inaccessibleTeam ? (
            <EmptyState
              description="Choose one of your accessible teams or clear the team filter."
              title="Team data sources are not accessible"
            />
          ) : loading ? (
            <p className="p-6 text-sm text-slate-600" role="status">
              Loading data sources…
            </p>
          ) : sources.length === 0 ? (
            <ServerTable
              columns={columns}
              emptyDescription="Create a source to store infrastructure modules and validators."
              emptyTitle="No data sources"
              items={sources}
              onSort={(value) => updateParams({ sort: value, page: 1 })}
              rowKey={(source) => source.id!}
              sort={sort}
            />
          ) : (
            <div className="divide-y divide-slate-200">
              {groups
                .filter((group) => group.items.length > 0)
                .map((group) => (
                  <section key={group.team.id}>
                    {!paged ? (
                      <h2 className="bg-slate-50 px-4 py-3 text-sm font-semibold text-slate-900">
                        {group.team.name || `Team #${group.team.id}`}
                      </h2>
                    ) : null}
                    <ServerTable
                      columns={columns}
                      items={group.items}
                      onSort={(value) => updateParams({ sort: value, page: 1 })}
                      rowKey={(source) => source.id!}
                      sort={sort}
                    />
                  </section>
                ))}
            </div>
          )}
          {!loading && paged && groups[0]?.query.data ? (
            <Pagination
              lastPage={groups[0].query.data.last_page ?? true}
              onPage={(nextPage) => updateParams({ page: nextPage })}
              page={page}
              total={groups[0].query.data.total}
            />
          ) : !loading && sources.length > 0 ? (
            <p className="border-t border-slate-200 px-4 py-3 text-sm text-slate-600">
              Showing the first {size} matching sources per team. Select one
              team to page through all of its results.
            </p>
          ) : null}
        </Panel>
      </PageContent>
      {deleting?.id ? (
        <DeletePreviewDialog
          invalidate={[dataSourceKeys.all]}
          onClose={() => setDeleting(undefined)}
          open
          path={`/datasources/${deleting.id}`}
        />
      ) : null}
    </>
  );
}

function CreateFileForm({
  dataSourceId,
  open,
  onClose,
}: {
  dataSourceId: number;
  open: boolean;
  onClose: () => void;
}) {
  const navigate = useNavigate();
  const mutation = useMutation({
    mutationFn: ({ path, data }: { path: string; data: string }) =>
      createFile(dataSourceId, { path, data }),
    onSuccess: (created) => {
      onClose();
      if (created.id) navigate(`/files/${created.id}`);
    },
  });

  return (
    <Modal
      description="Add a non-empty text file to this local data source."
      onClose={onClose}
      open={open}
      title="Create data file"
    >
      <form
        noValidate
        onSubmit={(event) => {
          event.preventDefault();
          const data = new FormData(event.currentTarget);
          mutation.mutate({
            path: String(data.get('path') ?? '').trim(),
            data: String(data.get('data') ?? ''),
          });
        }}
      >
        <div className="space-y-4 p-5">
          {mutation.error ? <ApiErrorBanner error={mutation.error} /> : null}
          <label>
            <span className="icn-label">Path</span>
            <input
              className="icn-input font-mono"
              name="path"
              placeholder="modules/network/main.tf"
              required
            />
          </label>
          <label>
            <span className="icn-label">Initial contents</span>
            <textarea
              className="icn-input min-h-40 font-mono"
              name="data"
              required
            />
          </label>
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
            className="icn-button-primary"
            disabled={mutation.isPending}
            type="submit"
          >
            {mutation.isPending ? 'Creating…' : 'Create file'}
          </button>
        </footer>
      </form>
    </Modal>
  );
}

export function DataSourceFilesPage() {
  const dataSourceId = positiveInt(useParams().dataSourceId, 0);
  const queryClient = useQueryClient();
  const navigate = useNavigate();
  const [params, setParams] = useSearchParams();
  const [createOpen, setCreateOpen] = useState(false);
  const [deletingId, setDeletingId] = useState<number>();
  const source = useQuery({
    queryKey: dataSourceKeys.detail(dataSourceId),
    queryFn: () => getDataSource(dataSourceId),
    enabled: dataSourceId > 0,
  });
  const tracked = useTrackedJob(source.data?.locked_by_job, [
    dataSourceKeys.all,
    dataSourceKeys.detail(dataSourceId),
  ]);
  const sync = useMutation({
    mutationFn: () => syncDataSource(dataSourceId),
    onSuccess: (scheduledJob) => {
      tracked.track(scheduledJob);
      void queryClient.invalidateQueries({ queryKey: dataSourceKeys.all });
      void queryClient.invalidateQueries({
        queryKey: dataSourceKeys.detail(dataSourceId),
      });
    },
  });
  const { role, canManage, canEditFiles } = useDataSourceAccess(source.data);
  const page = positiveInt(params.get('page') ?? undefined);
  const size = positiveInt(params.get('size') ?? undefined, 50);
  const q = params.get('q') ?? '';
  const sort = params.get('sort') ?? 'path';
  const queryString = `${page}|${size}|${q}|${sort}`;
  const files = useQuery({
    queryKey: dataSourceKeys.files(dataSourceId, queryString),
    queryFn: () => listFiles(dataSourceId, { page, size, q, sort }),
    enabled: dataSourceId > 0,
  });
  const local = source.data?.type === 'local';
  const synchronizedReadOnly = isSynchronizedDataSource(source.data?.type);
  const consumerReadOnly = local && !canEditFiles;
  const syncing = sync.isPending || tracked.isActive;
  const locked = Boolean(source.data?.locked_by_job?.id) || syncing;
  const filesEditable = canEditFiles && !locked;

  function update(values: Record<string, string | number>) {
    const next = new URLSearchParams(params);
    for (const [name, value] of Object.entries(values)) {
      if (value === '') next.delete(name);
      else next.set(name, String(value));
    }
    setParams(next);
  }

  const columns: TableColumn<DataFile>[] = [
    {
      key: 'path',
      label: 'Path',
      sortKey: 'path',
      render: (file) => (
        <Link className="icn-link font-mono" to={`/files/${file.id}`}>
          {file.path || `File #${file.id}`}
        </Link>
      ),
    },
    {
      key: 'checksum',
      label: 'Checksum',
      render: (file) => (
        <code className="text-xs text-slate-600">{file.checksum ?? '—'}</code>
      ),
    },
    {
      key: 'updated',
      label: 'Updated',
      sortKey: 'updated_at',
      render: (file) => formatDate(file.updated_at),
    },
    {
      key: 'actions',
      label: 'Actions',
      render: (file) => (
        <button
          aria-describedby={
            !filesEditable ? 'data-source-files-readonly' : undefined
          }
          aria-label={`Delete ${file.path}`}
          className="rounded-md p-2 text-slate-500 hover:bg-red-50 hover:text-red-700 disabled:text-slate-300"
          disabled={!filesEditable}
          onClick={() => setDeletingId(file.id)}
          title={
            filesEditable
              ? 'Preview deletion'
              : locked
                ? 'A sync job is running.'
                : consumerReadOnly
                  ? DATA_SOURCE_OWNER_ONLY_TOOLTIP
                  : 'Synchronized files change through source sync.'
          }
          type="button"
        >
          <Trash2 aria-hidden="true" className="size-4" />
        </button>
      ),
    },
  ];

  if (!dataSourceId) {
    return (
      <PageContent>
        <ApiErrorBanner error={new Error('Invalid data source ID.')} />
      </PageContent>
    );
  }

  return (
    <>
      <PageHeader
        actions={
          <>
            <button
              className="icn-button-secondary"
              disabled={!canManage || !source.data || locked}
              onClick={() =>
                navigate(`/datasources/${dataSourceId}/settings`, {
                  state: { editing: true },
                })
              }
              title={
                !canManage
                  ? DATA_SOURCE_OWNER_ONLY_TOOLTIP
                  : locked
                    ? 'A sync job is running.'
                    : source.data?.type === 'git'
                      ? 'Edit repository settings'
                      : source.data?.type === 'rest'
                        ? 'Edit REST settings'
                        : 'Edit data source'
              }
              type="button"
            >
              <Pencil aria-hidden="true" className="size-4" />
              Edit
            </button>
            {isSynchronizedDataSource(source.data?.type) ? (
              <button
                className="icn-button-job"
                disabled={!canManage || !source.data?.syncable || syncing}
                onClick={() => sync.mutate()}
                title={
                  !canManage
                    ? DATA_SOURCE_OWNER_ONLY_TOOLTIP
                    : syncing
                      ? 'A sync job is already running.'
                      : `Fetch files from ${dataSourceTypeLabel(source.data?.type)}.`
                }
                type="button"
              >
                <RefreshCw
                  aria-hidden="true"
                  className={`size-4 ${syncing ? 'animate-spin' : ''}`}
                />
                {syncing ? 'Syncing…' : 'Sync'}
              </button>
            ) : null}
            <button
              aria-describedby={
                !filesEditable ? 'data-source-files-readonly' : undefined
              }
              className="icn-button-primary"
              disabled={!filesEditable}
              onClick={() => setCreateOpen(true)}
              title={
                filesEditable
                  ? undefined
                  : locked
                    ? 'A sync job is running.'
                    : consumerReadOnly
                      ? DATA_SOURCE_OWNER_ONLY_TOOLTIP
                      : 'Synchronized files change through source sync.'
              }
              type="button"
            >
              <Plus aria-hidden="true" className="size-4" />
              Create file
            </button>
          </>
        }
        badge={
          source.data
            ? {
                label: role,
                tone: dataSourceRoleTone(role),
              }
            : undefined
        }
        breadcrumbs={[
          { label: 'Data Sources', to: '/datasources' },
          { label: source.data?.name ?? `#${dataSourceId}` },
        ]}
        description={
          consumerReadOnly
            ? 'Browse files in this local data source. Only the owning team can add or remove files.'
            : synchronizedReadOnly
              ? 'Browse synchronized files. Use Edit to change connection settings, or Sync to refresh files.'
              : 'Browse and edit the files available to infrastructure modules and validators.'
        }
        metadata={
          source.data ? <DataSourceMetadata source={source.data} /> : undefined
        }
        title={source.data?.name ?? 'Data source files'}
      />
      <DataSourceTabs
        canRead={canManage}
        dataSourceId={dataSourceId}
        type={source.data?.type}
      />
      <PageContent>
        {source.error ? <ApiErrorBanner error={source.error} /> : null}
        {sync.error || tracked.error ? (
          <ApiErrorBanner error={sync.error ?? tracked.error} />
        ) : null}
        {tracked.job ? (
          <JobProgress
            cancelPending={tracked.cancelPending}
            job={tracked.job}
            onCancel={() => void tracked.cancel()}
          />
        ) : null}
        {files.error ? (
          <ApiErrorBanner
            error={files.error}
            onRetry={() => void files.refetch()}
          />
        ) : null}
        {synchronizedReadOnly ? (
          <p
            className="rounded-md border border-blue-200 bg-blue-50 p-3 text-sm text-blue-800"
            id="data-source-files-readonly"
          >
            Synchronized files are read-only here. Run Sync to update them from
            the source.
          </p>
        ) : consumerReadOnly ? (
          <p
            className="rounded-md border border-slate-200 bg-slate-50 p-3 text-sm text-slate-700"
            id="data-source-files-readonly"
          >
            Your team has read-only access to this data source. Only the owning
            team can create, edit, or delete files.
          </p>
        ) : null}
        <Panel>
          <SearchForm
            onSearch={(value) => update({ q: value, page: 1 })}
            placeholder="Search file paths…"
            value={q}
          />
          {files.isPending ? (
            <p className="p-6 text-sm text-slate-600" role="status">
              Loading data files…
            </p>
          ) : (
            <ServerTable
              columns={columns}
              emptyDescription="Local sources can add files here; Git and REST sources populate through sync."
              emptyTitle="No data files"
              items={files.data?.items ?? []}
              onSort={(value) => update({ sort: value, page: 1 })}
              rowKey={(file) => file.id!}
              sort={sort}
            />
          )}
          {files.data ? (
            <Pagination
              lastPage={files.data.last_page ?? true}
              onPage={(nextPage) => update({ page: nextPage })}
              page={page}
              total={files.data.total}
            />
          ) : null}
        </Panel>
      </PageContent>
      <CreateFileForm
        dataSourceId={dataSourceId}
        onClose={() => setCreateOpen(false)}
        open={createOpen}
      />
      {deletingId ? (
        <DeletePreviewDialog
          invalidate={[dataSourceKeys.files(dataSourceId, queryString)]}
          onClose={() => setDeletingId(undefined)}
          open
          path={`/files/${deletingId}`}
        />
      ) : null}
    </>
  );
}
