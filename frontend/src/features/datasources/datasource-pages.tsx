import { useEffect, useMemo, useRef, useState, type FormEvent } from 'react';
import {
  useMutation,
  useQueries,
  useQuery,
  useQueryClient,
} from '@tanstack/react-query';
import { Pencil, Play, Plus, Trash2 } from 'lucide-react';
import {
  Link,
  useNavigate,
  useParams,
  useSearchParams,
} from 'react-router-dom';

import type {
  DataFile,
  DataSource,
  DataSourceListItem,
  EntityLink,
  Job,
} from '../../api/types';
import { ApiErrorBanner } from '../../components/api-error-banner';
import { DeletePreviewDialog } from '../../components/delete-preview-dialog';
import { EntityRefLink } from '../../components/entity-link';
import {
  ENTITY_PICKER_PAGE_SIZE,
  EntityPicker,
  toEntityPage,
  type EntityPickerProps,
} from '../../components/entity-picker';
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
import { useDataSourceAccess } from './hooks';
import {
  DATA_SOURCE_OWNER_ONLY_TOOLTIP,
  canManageDataSource,
  dataSourceRole,
  dataSourceRoleTone,
} from './model';
import {
  createDataSource,
  createFile,
  dataSourceKeys,
  getDataSource,
  getJob,
  listDataSources,
  listFiles,
  listTeamOptions,
  listTeams,
  syncDataSource,
  updateDataSource,
} from './api';

function positiveInt(value: string | undefined, fallback = 1): number {
  const parsed = Number(value);
  return Number.isInteger(parsed) && parsed > 0 ? parsed : fallback;
}

function record(value: unknown): Record<string, unknown> {
  return value && typeof value === 'object' && !Array.isArray(value)
    ? (value as Record<string, unknown>)
    : {};
}

function stringValue(values: Record<string, unknown>, key: string): string {
  return typeof values[key] === 'string' ? values[key] : '';
}

function patternsValue(values: Record<string, unknown>): string {
  const patterns = values.include_patterns;
  return Array.isArray(patterns)
    ? patterns
        .filter((item): item is string => typeof item === 'string')
        .join('\n')
    : '';
}

function sourceTypeTone(type: string | undefined) {
  return type === 'git' ? ('info' as const) : ('neutral' as const);
}

function DataSourceForm({
  open,
  source,
  teams,
  useRemoteTeams,
  onClose,
}: {
  open: boolean;
  source?: DataSource;
  teams: EntityLink[];
  useRemoteTeams: boolean;
  onClose: () => void;
}) {
  const queryClient = useQueryClient();
  const [type, setType] = useState(source?.type ?? 'local');
  const values = record(source?.type_values);
  const teamPicker: EntityPickerProps = useRemoteTeams
    ? {
        queryKey: ['teams', 'data-source-owner'],
        loadOptions: async (query, page, signal) =>
          toEntityPage(
            await listTeamOptions(
              {
                page,
                size: ENTITY_PICKER_PAGE_SIZE,
                q: query,
                sort: 'short_name',
              },
              signal,
            ),
            (team) => ({
              value: team.id!,
              label: `${team.short_name} — ${team.full_name}`,
            }),
          ),
      }
    : {
        options: teams.flatMap((team) =>
          team.id
            ? [{ value: team.id, label: team.name || `Team #${team.id}` }]
            : [],
        ),
      };
  const mutation = useMutation({
    mutationFn: async ({
      teamId,
      name,
      type: nextType,
      typeValues,
    }: {
      teamId: number;
      name: string;
      type: string;
      typeValues: Record<string, unknown>;
    }) => {
      if (source?.id) {
        await updateDataSource(source.id, {
          name,
          type_values: typeValues,
        });
        return;
      }
      await createDataSource(teamId, {
        name,
        type: nextType,
        type_values: typeValues,
      });
    },
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: dataSourceKeys.all });
      if (source?.id) {
        await queryClient.invalidateQueries({
          queryKey: dataSourceKeys.detail(source.id),
        });
      }
      onClose();
    },
  });

  useEffect(() => {
    if (open) setType(source?.type ?? 'local');
  }, [open, source?.type]);

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const data = new FormData(event.currentTarget);
    const teamId = source?.team?.id ?? Number(data.get('team'));
    const nextType = source?.type ?? String(data.get('type'));
    const password = String(data.get('password') ?? '');
    const typeValues =
      nextType === 'git'
        ? {
            url: String(data.get('url') ?? '').trim(),
            branch: String(data.get('branch') ?? '').trim(),
            username: String(data.get('username') ?? '').trim(),
            // On edit, omit an empty password so the existing secret is kept.
            ...(source && password === '' ? {} : { password }),
            include_patterns: String(data.get('include_patterns') ?? '')
              .split('\n')
              .map((item) => item.trim())
              .filter(Boolean),
          }
        : {};
    mutation.mutate({
      teamId,
      name: String(data.get('name') ?? '').trim(),
      type: nextType,
      typeValues,
    });
  }

  return (
    <Modal
      description={
        source
          ? 'Update the source name and connection settings.'
          : 'Create a local source or connect a Git repository.'
      }
      onClose={onClose}
      open={open}
      title={source ? 'Edit data source' : 'Create data source'}
    >
      <form onSubmit={submit}>
        <div className="space-y-4 p-5">
          {mutation.error ? <ApiErrorBanner error={mutation.error} /> : null}
          {!source ? (
            <label htmlFor="data-source-team">
              <span className="icn-label">Owning team</span>
              <EntityPicker
                {...teamPicker}
                id="data-source-team"
                name="team"
                placeholder="Select a team"
                required
              />
            </label>
          ) : null}
          <label>
            <span className="icn-label">Name</span>
            <input
              className="icn-input"
              defaultValue={source?.name}
              maxLength={255}
              name="name"
              required
            />
          </label>
          <label>
            <span className="icn-label">Type</span>
            <select
              className="icn-input"
              disabled={Boolean(source)}
              name="type"
              onChange={(event) => setType(event.target.value)}
              value={type}
            >
              <option value="local">Local</option>
              <option value="git">Git</option>
            </select>
          </label>
          {type === 'git' ? (
            <fieldset className="space-y-4 rounded-md border border-slate-200 p-4">
              <legend className="px-1 text-sm font-semibold">
                Git connection
              </legend>
              <label>
                <span className="icn-label">Repository URL</span>
                <input
                  className="icn-input"
                  defaultValue={stringValue(values, 'url')}
                  name="url"
                  pattern="https?://.*"
                  placeholder="https://example.com/team/repository.git"
                  required
                  type="url"
                />
              </label>
              <label>
                <span className="icn-label">Branch</span>
                <input
                  className="icn-input"
                  defaultValue={stringValue(values, 'branch')}
                  name="branch"
                  required
                />
              </label>
              <div className="grid gap-4 sm:grid-cols-2">
                <label>
                  <span className="icn-label">Username</span>
                  <input
                    autoComplete="username"
                    className="icn-input"
                    defaultValue={stringValue(values, 'username')}
                    name="username"
                  />
                </label>
                <label>
                  <span className="icn-label">Password</span>
                  <input
                    autoComplete="new-password"
                    className="icn-input"
                    name="password"
                    placeholder={
                      source
                        ? 'Leave blank to keep current password'
                        : undefined
                    }
                    type="password"
                  />
                </label>
              </div>
              <label>
                <span className="icn-label">Include patterns</span>
                <textarea
                  className="icn-input min-h-24 font-mono"
                  defaultValue={patternsValue(values)}
                  name="include_patterns"
                  placeholder="modules/**\nvalidators/**"
                  required
                />
                <span className="mt-1 block text-xs text-slate-500">
                  One glob pattern per line.
                </span>
              </label>
            </fieldset>
          ) : null}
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
            {mutation.isPending ? 'Saving…' : 'Save'}
          </button>
        </footer>
      </form>
    </Modal>
  );
}

function SyncButton({
  source,
  canManage,
}: {
  source: DataSource;
  canManage: boolean;
}) {
  const queryClient = useQueryClient();
  const resumableJobId =
    source.type === 'git' && !source.syncable
      ? source.last_sync_job?.id
      : undefined;
  const [jobId, setJobId] = useState<number | undefined>(resumableJobId);
  const invalidatedJob = useRef<number>();
  const mutation = useMutation({
    mutationFn: () => syncDataSource(source.id!),
    onSuccess: (scheduledJob) => {
      setJobId(scheduledJob.id);
      void queryClient.invalidateQueries({ queryKey: dataSourceKeys.all });
      void queryClient.invalidateQueries({
        queryKey: dataSourceKeys.detail(source.id!),
      });
    },
  });
  const job = useQuery({
    queryKey: ['jobs', jobId],
    queryFn: () => getJob(jobId!),
    enabled: Boolean(jobId),
    refetchInterval: (query) => {
      const status = (query.state.data as Job | undefined)?.status;
      return status === 'pending' || status === 'running' ? 1500 : false;
    },
  });
  const running =
    job.data?.status === 'pending' || job.data?.status === 'running';
  const active =
    mutation.isPending || (Boolean(jobId) && job.isPending) || running;

  useEffect(() => {
    if (resumableJobId && resumableJobId !== jobId) {
      setJobId(resumableJobId);
    }
  }, [jobId, resumableJobId]);

  useEffect(() => {
    if (jobId && job.data && !running && invalidatedJob.current !== jobId) {
      invalidatedJob.current = jobId;
      void queryClient.invalidateQueries({ queryKey: dataSourceKeys.all });
      void queryClient.invalidateQueries({
        queryKey: dataSourceKeys.detail(source.id!),
      });
    }
  }, [job.data, jobId, queryClient, running, source.id]);

  return (
    <div className="inline-flex items-center gap-2">
      <button
        className="icn-button-secondary"
        disabled={!canManage || !source.syncable || active}
        onClick={() => mutation.mutate()}
        title={
          !canManage
            ? DATA_SOURCE_OWNER_ONLY_TOOLTIP
            : source.type !== 'git'
              ? 'Local sources do not sync.'
              : !source.syncable
                ? 'A sync is already running.'
                : 'Fetch files from Git.'
        }
        type="button"
      >
        <Play aria-hidden="true" className="size-4" />
        {active ? 'Syncing…' : 'Sync'}
      </button>
      {jobId ? (
        <Link className="icn-link text-xs" to={`/jobs/${jobId}`}>
          Job #{jobId}
        </Link>
      ) : null}
      {mutation.error || job.error || job.data?.status === 'failed' ? (
        <span className="text-xs text-red-700" title="Sync failed">
          Failed
        </span>
      ) : job.data?.status === 'completed' ? (
        <span className="text-xs text-emerald-700">Completed</span>
      ) : null}
    </div>
  );
}

export function DataSourceListPage() {
  const currentUser = useCurrentUser();
  const [params, setParams] = useSearchParams();
  const [formOpen, setFormOpen] = useState(false);
  const [editing, setEditing] = useState<DataSource>();
  const [deleting, setDeleting] = useState<DataSourceListItem>();
  const fetchDetail = useMutation({
    mutationFn: getDataSource,
    onSuccess: (source) => {
      setEditing(source);
      setFormOpen(true);
    },
  });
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
          state: { data?: { items?: DataSourceListItem[] } };
        }) =>
          query.state.data?.items?.some(
            (source) => source.type === 'git' && !source.syncable,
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

  const columns: TableColumn<DataSourceListItem>[] = [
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
          {source.type ?? 'unknown'}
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
      key: 'last-job',
      label: 'Last sync job',
      render: (source) =>
        source.last_sync_job?.id ? (
          <Link className="icn-link" to={`/jobs/${source.last_sync_job.id}`}>
            #{source.last_sync_job.id}
          </Link>
        ) : (
          '—'
        ),
    },
    {
      key: 'sync',
      label: 'Sync action',
      render: (source) =>
        source.type === 'git' ? (
          <SyncButton
            canManage={canManageDataSource(
              dataSourceRole(currentUser.data, source),
            )}
            source={source}
          />
        ) : (
          'Not syncable'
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
              disabled={!canManage || fetchDetail.isPending}
              onClick={() => source.id && fetchDetail.mutate(source.id)}
              title={
                canManage ? 'Edit data source' : DATA_SOURCE_OWNER_ONLY_TOOLTIP
              }
              type="button"
            >
              <Pencil aria-hidden="true" className="size-4" />
            </button>
            <button
              aria-label={`Delete ${source.name}`}
              className="rounded-md p-2 text-slate-500 hover:bg-red-50 hover:text-red-700 disabled:text-slate-300"
              disabled={!canManage}
              onClick={() => setDeleting(source)}
              title={
                canManage ? 'Preview deletion' : DATA_SOURCE_OWNER_ONLY_TOOLTIP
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
          <button
            className="icn-button-primary"
            disabled={teamLinks.length === 0}
            onClick={() => {
              setEditing(undefined);
              setFormOpen(true);
            }}
            title={
              teamLinks.length === 0
                ? 'You do not have an owning team.'
                : undefined
            }
            type="button"
          >
            <Plus aria-hidden="true" className="size-4" />
            Create data source
          </button>
        }
        description="Manage team-owned local files and synchronized Git repositories."
        title="Data Sources"
      />
      <PageContent>
        {(firstError ?? fetchDetail.error) ? (
          <ApiErrorBanner error={firstError ?? fetchDetail.error} />
        ) : null}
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
      <DataSourceForm
        key={`${editing?.id ?? 'create'}-${formOpen ? 'open' : 'closed'}`}
        onClose={() => setFormOpen(false)}
        open={formOpen}
        source={editing}
        teams={teamLinks}
        useRemoteTeams={Boolean(currentUser.data?.is_superuser)}
      />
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
  const [params, setParams] = useSearchParams();
  const [createOpen, setCreateOpen] = useState(false);
  const [editOpen, setEditOpen] = useState(false);
  const [deletingId, setDeletingId] = useState<number>();
  const currentUser = useCurrentUser();
  const source = useQuery({
    queryKey: dataSourceKeys.detail(dataSourceId),
    queryFn: () => getDataSource(dataSourceId),
    enabled: dataSourceId > 0,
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
  const gitReadOnly = source.data?.type === 'git';
  const granteeReadOnly = local && !canEditFiles;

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
            !canEditFiles ? 'data-source-files-readonly' : undefined
          }
          aria-label={`Delete ${file.path}`}
          className="rounded-md p-2 text-slate-500 hover:bg-red-50 hover:text-red-700 disabled:text-slate-300"
          disabled={!canEditFiles}
          onClick={() => setDeletingId(file.id)}
          title={
            canEditFiles
              ? 'Preview deletion'
              : granteeReadOnly
                ? DATA_SOURCE_OWNER_ONLY_TOOLTIP
                : 'Git files change through sync.'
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
              disabled={!canManage || !source.data}
              onClick={() => setEditOpen(true)}
              title={
                canManage
                  ? source.data?.type === 'git'
                    ? 'Edit repository settings'
                    : 'Edit data source'
                  : DATA_SOURCE_OWNER_ONLY_TOOLTIP
              }
              type="button"
            >
              <Pencil aria-hidden="true" className="size-4" />
              Edit
            </button>
            {source.data?.type === 'git' ? (
              <SyncButton canManage={canManage} source={source.data} />
            ) : null}
            <button
              aria-describedby={
                !canEditFiles ? 'data-source-files-readonly' : undefined
              }
              className="icn-button-primary"
              disabled={!canEditFiles}
              onClick={() => setCreateOpen(true)}
              title={
                canEditFiles
                  ? undefined
                  : granteeReadOnly
                    ? DATA_SOURCE_OWNER_ONLY_TOOLTIP
                    : 'Git files change through sync.'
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
          granteeReadOnly
            ? 'Browse files in this local data source. Only the owning team can add or remove files.'
            : gitReadOnly
              ? 'Browse Git-backed files. Use Edit to change repository settings, or Sync to refresh files.'
              : 'Browse and edit the files available to infrastructure modules and validators.'
        }
        metadata={
          source.data ? (
            <span>
              {source.data.type === 'git' ? 'Git' : 'Local'} data source
              {source.data.team ? (
                <>
                  {' · Owning team '}
                  <EntityRefLink entity="team" item={source.data.team} />
                </>
              ) : null}
            </span>
          ) : undefined
        }
        title={source.data?.name ?? 'Data source files'}
      />
      <PageContent>
        {source.error ? <ApiErrorBanner error={source.error} /> : null}
        {files.error ? (
          <ApiErrorBanner
            error={files.error}
            onRetry={() => void files.refetch()}
          />
        ) : null}
        {gitReadOnly ? (
          <p
            className="rounded-md border border-blue-200 bg-blue-50 p-3 text-sm text-blue-800"
            id="data-source-files-readonly"
          >
            Git-backed files are read-only here. Run Sync to update them from
            the repository.
          </p>
        ) : granteeReadOnly ? (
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
              emptyDescription="Local sources can add files here; Git sources populate through sync."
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
      <DataSourceForm
        key={`edit-${source.data?.id ?? dataSourceId}-${editOpen ? 'open' : 'closed'}`}
        onClose={() => setEditOpen(false)}
        open={editOpen}
        source={source.data}
        teams={
          source.data?.team?.id
            ? [source.data.team]
            : (currentUser.data?.teams ?? [])
        }
        useRemoteTeams={false}
      />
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
