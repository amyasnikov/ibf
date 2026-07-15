import { useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { CheckCircle2, Circle, Plus, Settings, Trash2 } from 'lucide-react';
import { Link, useNavigate, useParams } from 'react-router-dom';

import type { Infra, InfraCreate, TenantCreate } from '../../api/types';
import { ApiErrorBanner } from '../../components/api-error-banner';
import { DeletePreviewDialog } from '../../components/delete-preview-dialog';
import {
  ENTITY_PICKER_PAGE_SIZE,
  EntityPicker,
  toEntityPage,
  type EntityPickerProps,
} from '../../components/entity-picker';
import { displayName, formatDate } from '../../components/format';
import {
  DetailGrid,
  EmptyState,
  PageContent,
  Panel,
} from '../../components/page';
import { PageHeader } from '../../components/page-header';
import {
  Pagination,
  SearchForm,
  ServerTable,
  type TableColumn,
} from '../../components/server-table';
import { StatusBadge } from '../../components/status-badge';
import { useCurrentUser } from '../auth/use-current-user';
import {
  createInfra,
  createTenant,
  getInfra,
  infraKeys,
  listBlockTemplates,
  listAllInfraTenants,
  listInfras,
  listProviderTypes,
  listProviders,
  listTeamOptions,
  listTenants,
  updateInfra,
  type ListParams,
} from './api';
import { InfraChrome, RequiredMark, RouteError, RouteLoading } from './shared';
import { useIsInfraOwner, useListParams } from './hooks';

function routeId(value: string | undefined): number {
  const id = Number(value);
  return Number.isInteger(id) && id > 0 ? id : 0;
}

function ownerTeamIds(user: ReturnType<typeof useCurrentUser>['data']) {
  return new Set(user?.teams?.flatMap((team) => (team.id ? [team.id] : [])));
}

export function InfraListPage() {
  const listState = useListParams('name');
  const type = listState.value('type');
  const params = { ...listState.params, type: type || undefined };
  const query = useQuery({
    queryKey: infraKeys.list(params),
    queryFn: () => listInfras(params),
  });
  const currentUser = useCurrentUser();
  const ownedTeams = ownerTeamIds(currentUser.data);
  const columns: TableColumn<Infra>[] = [
    {
      key: 'name',
      label: 'Name',
      sortKey: 'name',
      render: (infra) => (
        <Link className="icn-link" to={`/infras/${infra.id}/overview`}>
          {displayName(infra.name)}
        </Link>
      ),
    },
    {
      key: 'team',
      label: 'Team',
      sortKey: 'team_id',
      render: (infra) => displayName(infra.team?.name),
    },
    {
      key: 'type',
      label: 'Type',
      sortKey: 'type',
      render: (infra) => infra.type ?? '—',
    },
    {
      key: 'executable',
      label: 'Executable',
      render: (infra) => infra.executable ?? 'Detail only',
    },
    {
      key: 'dedup',
      label: 'Dedup',
      render: (infra) =>
        `${infra.dedup_is_suffix ? 'Suffix' : 'Prefix'} · ${infra.dedup_length ?? '—'}`,
    },
    {
      key: 'role',
      label: 'Role',
      render: (infra) => {
        const owner =
          Boolean(currentUser.data?.is_superuser) ||
          Boolean(infra.team?.id && ownedTeams.has(infra.team.id));
        return (
          <StatusBadge tone={owner ? 'success' : 'neutral'}>
            {owner ? 'Owner' : 'Read-only'}
          </StatusBadge>
        );
      },
    },
  ];

  return (
    <>
      <PageHeader
        actions={
          <Link className="icn-button-primary" to="/infras/new">
            <Plus aria-hidden="true" className="size-4" />
            Create Infra
          </Link>
        }
        description="Configure infrastructure definitions and their owner workflows."
        title="Infras"
      />
      <PageContent>
        <Panel>
          <SearchForm
            onSearch={listState.setSearch}
            placeholder="Search infras"
            value={listState.params.q}
          >
            <label>
              <span className="icn-label">Type</span>
              <select
                className="icn-input min-w-40"
                onChange={(event) =>
                  listState.setValue('type', event.currentTarget.value)
                }
                value={type}
              >
                <option value="">All types</option>
                <option value="terraform">Terraform</option>
              </select>
            </label>
          </SearchForm>
          {query.isPending ? (
            <p className="p-5 text-sm text-slate-600" role="status">
              Loading infras…
            </p>
          ) : null}
          {query.error ? (
            <div className="p-5">
              <ApiErrorBanner
                error={query.error}
                onRetry={() => void query.refetch()}
              />
            </div>
          ) : null}
          {query.data ? (
            <>
              <ServerTable
                columns={columns}
                emptyDescription="Create an infra to start configuring provider types, templates, and tenants."
                emptyTitle="No infras found"
                items={query.data.items ?? []}
                onSort={listState.setSort}
                rowKey={(infra) => infra.id ?? infra.name ?? ''}
                sort={listState.params.sort}
              />
              <Pagination
                lastPage={Boolean(query.data.last_page)}
                onPage={listState.setPage}
                page={listState.params.page}
                total={query.data.total}
              />
            </>
          ) : null}
        </Panel>
      </PageContent>
    </>
  );
}

function InfraFields({ teamPicker }: { teamPicker: EntityPickerProps }) {
  return (
    <div className="grid gap-5 sm:grid-cols-2">
      <label htmlFor="infra-owner-team">
        <span className="icn-label">
          Owner team
          <RequiredMark />
        </span>
        <EntityPicker
          {...teamPicker}
          id="infra-owner-team"
          name="team"
          placeholder="Select a team"
          required
        />
      </label>
      <label>
        <span className="icn-label">
          Name
          <RequiredMark />
        </span>
        <input className="icn-input" name="name" required />
      </label>
      <label className="sm:col-span-2">
        <span className="icn-label">Description</span>
        <textarea className="icn-input min-h-24" name="description" />
      </label>
      <label>
        <span className="icn-label">
          Type
          <RequiredMark />
        </span>
        <select className="icn-input" defaultValue="terraform" name="type">
          <option value="terraform">Terraform</option>
        </select>
      </label>
      <label>
        <span className="icn-label">
          Executable
          <RequiredMark />
        </span>
        <input
          className="icn-input font-mono"
          defaultValue="/usr/bin/terraform"
          name="executable"
          required
        />
      </label>
      <label>
        <span className="icn-label">
          Dedup length
          <RequiredMark />
        </span>
        <input
          className="icn-input"
          defaultValue="3"
          max="5"
          min="1"
          name="dedup_length"
          required
          type="number"
        />
      </label>
      <label className="flex items-center gap-3 self-end rounded-md border border-slate-200 px-3 py-2">
        <input name="dedup_is_suffix" type="checkbox" />
        <span className="text-sm font-medium text-slate-800">
          Use suffix deduplication
        </span>
      </label>
    </div>
  );
}

export function InfraCreatePage() {
  const navigate = useNavigate();
  const currentUser = useCurrentUser();
  const ownTeams = (currentUser.data?.teams ?? []).flatMap((team) =>
    team.id ? [{ value: team.id, label: team.name || `Team #${team.id}` }] : [],
  );
  const teamPicker: EntityPickerProps = currentUser.data?.is_superuser
    ? {
        queryKey: ['teams', 'infra-owner'],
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
    : { options: ownTeams };
  const mutation = useMutation({
    mutationFn: createInfra,
    onSuccess: (created) =>
      navigate(created.id ? `/infras/${created.id}/overview` : '/infras'),
  });

  if (currentUser.isPending) {
    return <RouteLoading label="Loading owner teams…" />;
  }

  return (
    <>
      <PageHeader
        breadcrumbs={[{ label: 'Infras', to: '/infras' }, { label: 'Create' }]}
        description="Create the owner boundary before adding templates, providers, and tenants."
        title="Create Infra"
      />
      <PageContent>
        <Panel>
          {!currentUser.data?.is_superuser && ownTeams.length === 0 ? (
            <EmptyState
              description="You must belong to an owner team before creating an infra."
              title="No owner team available"
            />
          ) : (
            <form
              className="space-y-6 p-5"
              onSubmit={(event) => {
                event.preventDefault();
                const form = new FormData(event.currentTarget);
                mutation.mutate({
                  team: Number(form.get('team')),
                  name: String(form.get('name') ?? ''),
                  description: String(form.get('description') ?? ''),
                  executable: String(form.get('executable') ?? ''),
                  type: String(form.get('type') ?? 'terraform'),
                  dedup_length: Number(form.get('dedup_length')),
                  dedup_is_suffix: form.get('dedup_is_suffix') === 'on',
                } satisfies InfraCreate);
              }}
            >
              <InfraFields teamPicker={teamPicker} />
              {mutation.error ? (
                <ApiErrorBanner error={mutation.error} />
              ) : null}
              <div className="flex justify-end gap-2 border-t border-slate-200 pt-5">
                <Link className="icn-button-secondary" to="/infras">
                  Cancel
                </Link>
                <button
                  className="icn-button-primary"
                  disabled={mutation.isPending}
                  type="submit"
                >
                  {mutation.isPending ? 'Creating…' : 'Create Infra'}
                </button>
              </div>
            </form>
          )}
        </Panel>
      </PageContent>
    </>
  );
}

const checklistParams: ListParams = {
  page: 1,
  size: 1,
  q: '',
  sort: 'name',
};

export function InfraOverviewPage() {
  const infraId = routeId(useParams().infraId);
  const infra = useQuery({
    queryKey: infraKeys.detail(infraId),
    queryFn: () => getInfra(infraId),
    enabled: infraId > 0,
  });
  const tenants = useQuery({
    queryKey: [...infraKeys.tenants(infraId, checklistParams), 'all'],
    queryFn: () => listAllInfraTenants(infraId),
    enabled: infraId > 0,
  });
  const templates = useQuery({
    queryKey: infraKeys.templates(infraId, checklistParams),
    queryFn: () => listBlockTemplates(infraId, checklistParams),
    enabled: infraId > 0,
    retry: false,
  });
  const providerTypes = useQuery({
    queryKey: infraKeys.providerTypes(infraId, checklistParams),
    queryFn: () => listProviderTypes(infraId, checklistParams),
    enabled: infraId > 0,
    retry: false,
  });
  const providers = useQuery({
    queryKey: infraKeys.providers(infraId, checklistParams),
    queryFn: () => listProviders(infraId, checklistParams),
    enabled: infraId > 0,
    retry: false,
  });

  if (!infraId) return <RouteError error={new Error('Invalid infra ID.')} />;
  if (infra.isPending) return <RouteLoading label="Loading infra…" />;
  if (infra.error)
    return (
      <RouteError error={infra.error} onRetry={() => void infra.refetch()} />
    );
  if (!infra.data) return null;

  const firstDiffTenant = tenants.data?.find((item) => item.last_diff_at);
  const checklist = [
    {
      label: 'Create provider type',
      complete: Boolean(providerTypes.data?.total),
      to: `/infras/${infraId}/provider-types`,
    },
    {
      label: 'Create provider',
      complete: Boolean(providers.data?.total),
      to: `/infras/${infraId}/providers`,
    },
    {
      label: 'Create resource template',
      complete: Boolean(templates.data?.total),
      to: `/infras/${infraId}/block-templates`,
    },
    {
      label: 'Create tenant',
      complete: Boolean(tenants.data?.length),
      to: `/infras/${infraId}/tenants`,
    },
    {
      label: 'Calculate first diff',
      complete: Boolean(tenants.data?.some((item) => item.last_diff_at)),
      to: firstDiffTenant?.id
        ? `/tenants/${firstDiffTenant.id}/diff`
        : `/infras/${infraId}/tenants`,
    },
  ];
  const childError =
    tenants.error || templates.error || providerTypes.error || providers.error;

  return (
    <InfraChrome infra={infra.data} section="Overview and setup checklist">
      {childError ? <ApiErrorBanner error={childError} /> : null}
      <div className="grid gap-6 xl:grid-cols-[1fr_1.25fr]">
        <Panel title="Summary">
          <DetailGrid
            items={[
              { label: 'Team', value: infra.data.team?.name },
              { label: 'Type', value: infra.data.type },
              { label: 'Executable', value: infra.data.executable },
              {
                label: 'Deduplication',
                value: `${infra.data.dedup_is_suffix ? 'Suffix' : 'Prefix'} (${infra.data.dedup_length})`,
              },
              { label: 'Description', value: infra.data.description },
              { label: 'Infra ID', value: infra.data.id },
            ]}
          />
        </Panel>
        <Panel
          description="Complete these steps to make the infra operational."
          title="Setup checklist"
        >
          <ul className="divide-y divide-slate-100">
            {checklist.map((item) => (
              <li
                className="flex items-center gap-3 px-5 py-3"
                key={item.label}
              >
                {item.complete ? (
                  <CheckCircle2
                    aria-label="Complete"
                    className="size-5 text-emerald-600"
                  />
                ) : (
                  <Circle
                    aria-label="Not complete"
                    className="size-5 text-slate-400"
                  />
                )}
                <Link className="icn-link" to={item.to}>
                  {item.label}
                </Link>
              </li>
            ))}
          </ul>
        </Panel>
      </div>
    </InfraChrome>
  );
}

export function InfraTenantsPage() {
  const infraId = routeId(useParams().infraId);
  const [creating, setCreating] = useState(false);
  const listState = useListParams('name');
  const queryClient = useQueryClient();
  const navigate = useNavigate();
  const infra = useQuery({
    queryKey: infraKeys.detail(infraId),
    queryFn: () => getInfra(infraId),
    enabled: infraId > 0,
  });
  const owner = useIsInfraOwner(infra.data);
  const tenants = useQuery({
    queryKey: infraKeys.tenants(infraId, listState.params),
    queryFn: () => listTenants(infraId, listState.params),
    enabled: infraId > 0,
  });
  const create = useMutation({
    mutationFn: createTenant,
    onSuccess: async (created) => {
      await queryClient.invalidateQueries({
        queryKey: ['infras', infraId, 'tenants'],
      });
      setCreating(false);
      if (created.id) navigate(`/tenants/${created.id}/blocks`);
    },
  });

  if (!infraId) return <RouteError error={new Error('Invalid infra ID.')} />;
  if (infra.isPending) return <RouteLoading label="Loading infra tenants…" />;
  if (infra.error)
    return (
      <RouteError error={infra.error} onRetry={() => void infra.refetch()} />
    );
  if (!infra.data) return null;

  return (
    <InfraChrome
      actions={
        <button
          className="icn-button-primary"
          disabled={!owner}
          onClick={() => setCreating((value) => !value)}
          title={owner ? undefined : 'Only the infra owner can create tenants.'}
          type="button"
        >
          <Plus aria-hidden="true" className="size-4" />
          Create Tenant
        </button>
      }
      infra={infra.data}
      section="Tenants"
    >
      {creating ? (
        <Panel title="Create tenant">
          <form
            className="space-y-5 p-5"
            onSubmit={(event) => {
              event.preventDefault();
              const form = new FormData(event.currentTarget);
              const grantedTo = Number(form.get('granted_to'));
              const defaultProvider = Number(form.get('default_provider'));
              create.mutate({
                infra: infraId,
                name: String(form.get('name') ?? ''),
                deduplicator: String(form.get('deduplicator') ?? ''),
                granted_to: grantedTo || undefined,
                default_provider: defaultProvider || undefined,
              } satisfies TenantCreate);
            }}
          >
            <div className="grid gap-5 sm:grid-cols-2">
              <label>
                <span className="icn-label">
                  Name
                  <RequiredMark />
                </span>
                <input className="icn-input" name="name" required />
              </label>
              <label>
                <span className="icn-label">
                  Deduplicator
                  <RequiredMark />
                </span>
                <input className="icn-input" name="deduplicator" required />
              </label>
              <label htmlFor="infra-tenant-granted-team">
                <span className="icn-label">Granted team</span>
                <EntityPicker
                  id="infra-tenant-granted-team"
                  loadOptions={async (query, page, signal) =>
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
                        label: team.short_name ?? '',
                      }),
                    )
                  }
                  name="granted_to"
                  placeholder="None"
                  queryKey={['teams', 'tenant-grant']}
                />
              </label>
              <label htmlFor="infra-tenant-default-provider">
                <span className="icn-label">Default provider</span>
                <EntityPicker
                  id="infra-tenant-default-provider"
                  loadOptions={async (query, page, signal) =>
                    toEntityPage(
                      await listProviders(
                        infraId,
                        {
                          page,
                          size: ENTITY_PICKER_PAGE_SIZE,
                          q: query,
                          sort: 'name',
                        },
                        signal,
                      ),
                      (provider) => ({
                        value: provider.id!,
                        label: provider.name ?? '',
                      }),
                    )
                  }
                  name="default_provider"
                  placeholder="None"
                  queryKey={['infras', infraId, 'providers', 'tenant-default']}
                />
              </label>
            </div>
            {create.error ? <ApiErrorBanner error={create.error} /> : null}
            <div className="flex justify-end gap-2">
              <button
                className="icn-button-secondary"
                onClick={() => setCreating(false)}
                type="button"
              >
                Cancel
              </button>
              <button
                className="icn-button-primary"
                disabled={create.isPending}
                type="submit"
              >
                {create.isPending ? 'Creating…' : 'Create Tenant'}
              </button>
            </div>
          </form>
        </Panel>
      ) : null}
      <Panel>
        <SearchForm
          onSearch={listState.setSearch}
          placeholder="Search tenants"
          value={listState.params.q}
        />
        {tenants.isPending ? (
          <p className="p-5 text-sm text-slate-600" role="status">
            Loading tenants…
          </p>
        ) : null}
        {tenants.error ? (
          <div className="p-5">
            <ApiErrorBanner
              error={tenants.error}
              onRetry={() => void tenants.refetch()}
            />
          </div>
        ) : null}
        {tenants.data ? (
          <>
            <ServerTable
              columns={[
                {
                  key: 'name',
                  label: 'Name',
                  sortKey: 'name',
                  render: (tenant) => (
                    <Link
                      className="icn-link"
                      to={`/tenants/${tenant.id}/blocks`}
                    >
                      {displayName(tenant.name)}
                    </Link>
                  ),
                },
                {
                  key: 'granted',
                  label: 'Granted team',
                  render: (tenant) => displayName(tenant.granted_to?.name),
                },
                {
                  key: 'provider',
                  label: 'Default provider',
                  render: (tenant) =>
                    displayName(tenant.default_provider?.name),
                },
                {
                  key: 'last-diff',
                  label: 'Last diff',
                  render: (tenant) => formatDate(tenant.last_diff_at),
                },
              ]}
              emptyDescription="Create a tenant to expose this infra to an owner or customer workflow."
              emptyTitle="No tenants found"
              items={tenants.data.items ?? []}
              onSort={listState.setSort}
              rowKey={(tenant) => tenant.id ?? tenant.name ?? ''}
              sort={listState.params.sort}
            />
            <Pagination
              lastPage={Boolean(tenants.data.last_page)}
              onPage={listState.setPage}
              page={listState.params.page}
              total={tenants.data.total}
            />
          </>
        ) : null}
      </Panel>
    </InfraChrome>
  );
}

export function InfraSettingsPage() {
  const infraId = routeId(useParams().infraId);
  const [deleteOpen, setDeleteOpen] = useState(false);
  const [editing, setEditing] = useState(false);
  const queryClient = useQueryClient();
  const navigate = useNavigate();
  const currentUser = useCurrentUser();
  const infra = useQuery({
    queryKey: infraKeys.detail(infraId),
    queryFn: () => getInfra(infraId),
    enabled: infraId > 0,
  });
  const owner = useIsInfraOwner(infra.data);
  const update = useMutation({
    mutationFn: (payload: Parameters<typeof updateInfra>[1]) =>
      updateInfra(infraId, payload),
    onSuccess: async () => {
      await queryClient.invalidateQueries({
        queryKey: infraKeys.detail(infraId),
      });
      await queryClient.invalidateQueries({ queryKey: infraKeys.all });
      setEditing(false);
    },
  });

  if (!infraId) return <RouteError error={new Error('Invalid infra ID.')} />;
  if (infra.isPending) return <RouteLoading label="Loading infra settings…" />;
  if (infra.error)
    return (
      <RouteError error={infra.error} onRetry={() => void infra.refetch()} />
    );
  if (!infra.data) return null;

  const selectedTeam = infra.data.team?.id
    ? {
        value: infra.data.team.id,
        label: infra.data.team.name || `Team #${infra.data.team.id}`,
      }
    : undefined;
  const ownTeamOptions = (currentUser.data?.teams ?? []).flatMap((team) =>
    team.id ? [{ value: team.id, label: team.name || `Team #${team.id}` }] : [],
  );
  const teamPicker: EntityPickerProps = currentUser.data?.is_superuser
    ? {
        queryKey: ['teams', 'infra-owner-settings'],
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
            (team) => ({ value: team.id!, label: team.short_name ?? '' }),
          ),
      }
    : { options: ownTeamOptions };

  return (
    <InfraChrome
      actions={
        <>
          <button
            className="icn-button-secondary"
            disabled={!owner || editing}
            onClick={() => setEditing(true)}
            title={owner ? undefined : 'Only the infra owner can edit it.'}
            type="button"
          >
            <Settings aria-hidden="true" className="size-4" />
            Edit
          </button>
          <button
            className="icn-button-danger"
            disabled={!owner || editing}
            onClick={() => setDeleteOpen(true)}
            title={owner ? undefined : 'Only the infra owner can delete it.'}
            type="button"
          >
            <Trash2 aria-hidden="true" className="size-4" />
            Delete
          </button>
        </>
      }
      infra={infra.data}
      section="Settings"
    >
      <Panel
        description={
          editing
            ? 'Changes affect every tenant and configuration object under this infra.'
            : 'Use Edit to change infra ownership and execution settings.'
        }
        title="Infra settings"
      >
        <form
          className="space-y-6 p-5"
          key={`${infra.data.updated_at}-${editing}`}
          onSubmit={(event) => {
            event.preventDefault();
            const form = new FormData(event.currentTarget);
            const next = {
              team: Number(form.get('team')),
              name: String(form.get('name') ?? ''),
              description: String(form.get('description') ?? ''),
              executable: String(form.get('executable') ?? ''),
              dedup_length: Number(form.get('dedup_length')),
              dedup_is_suffix: form.get('dedup_is_suffix') === 'on',
            };
            const payload: Parameters<typeof updateInfra>[1] = {};
            if (next.team !== infra.data.team?.id) payload.team = next.team;
            if (next.name !== infra.data.name) payload.name = next.name;
            if (next.description !== (infra.data.description ?? '')) {
              payload.description = next.description;
            }
            if (next.executable !== infra.data.executable) {
              payload.executable = next.executable;
            }
            if (next.dedup_length !== infra.data.dedup_length) {
              payload.dedup_length = next.dedup_length;
            }
            if (next.dedup_is_suffix !== infra.data.dedup_is_suffix) {
              payload.dedup_is_suffix = next.dedup_is_suffix;
            }
            if (Object.keys(payload).length > 0) update.mutate(payload);
            else setEditing(false);
          }}
        >
          <div className="grid gap-5 sm:grid-cols-2">
            <label htmlFor="infra-settings-owner-team">
              <span className="icn-label">Owner team</span>
              <EntityPicker
                {...teamPicker}
                defaultValue={infra.data.team?.id}
                disabled={!owner || !editing}
                id="infra-settings-owner-team"
                name="team"
                selectedOption={selectedTeam}
                required
              />
            </label>
            <label>
              <span className="icn-label">Name</span>
              <input
                className="icn-input"
                defaultValue={infra.data.name}
                disabled={!owner || !editing}
                name="name"
                required
              />
            </label>
            <label className="sm:col-span-2">
              <span className="icn-label">Description</span>
              <textarea
                className="icn-input min-h-24"
                defaultValue={infra.data.description}
                disabled={!owner || !editing}
                name="description"
              />
            </label>
            <label>
              <span className="icn-label">Executable</span>
              <input
                className="icn-input font-mono"
                defaultValue={infra.data.executable}
                disabled={!owner || !editing}
                name="executable"
                required
              />
            </label>
            <label>
              <span className="icn-label">Dedup length</span>
              <input
                className="icn-input"
                defaultValue={infra.data.dedup_length}
                disabled={!owner || !editing}
                max="5"
                min="1"
                name="dedup_length"
                required
                type="number"
              />
            </label>
            <label className="flex items-center gap-3 rounded-md border border-slate-200 px-3 py-2">
              <input
                defaultChecked={infra.data.dedup_is_suffix}
                disabled={!owner || !editing}
                name="dedup_is_suffix"
                type="checkbox"
              />
              <span className="text-sm font-medium text-slate-800">
                Use suffix deduplication
              </span>
            </label>
          </div>
          {update.error ? <ApiErrorBanner error={update.error} /> : null}
          {update.isSuccess ? (
            <p className="text-sm text-emerald-700" role="status">
              Settings saved.
            </p>
          ) : null}
          {editing ? (
            <div className="flex justify-end gap-2">
              <button
                className="icn-button-secondary"
                onClick={() => {
                  update.reset();
                  setEditing(false);
                }}
                type="button"
              >
                Cancel
              </button>
              <button
                className="icn-button-primary"
                disabled={update.isPending}
                type="submit"
              >
                <Settings aria-hidden="true" className="size-4" />
                {update.isPending ? 'Saving…' : 'Save settings'}
              </button>
            </div>
          ) : null}
        </form>
      </Panel>
      <DeletePreviewDialog
        invalidate={[infraKeys.all]}
        onClose={() => setDeleteOpen(false)}
        onDeleted={() => navigate('/infras')}
        open={deleteOpen}
        path={`/infras/${infraId}`}
      />
    </InfraChrome>
  );
}
