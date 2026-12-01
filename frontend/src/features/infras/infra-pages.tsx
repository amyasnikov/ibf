import { useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import {
  CheckCircle2,
  Circle,
  Plus,
  Save,
  Settings,
  Trash2,
} from 'lucide-react';
import { Link, useNavigate, useParams } from 'react-router-dom';

import type { InfraBrief, InfraCreate, ScopeCreate } from '../../api/types';
import { ApiErrorBanner } from '../../components/api-error-banner';
import { DeletePreviewDialog } from '../../components/delete-preview-dialog';
import {
  ENTITY_PICKER_PAGE_SIZE,
  EntityPicker,
  toEntityPage,
  type EntityPickerProps,
} from '../../components/entity-picker';
import { EntityRefLink } from '../../components/entity-link';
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
import { ChangelogPanel } from '../audit';
import { useCurrentUser } from '../auth/use-current-user';
import {
  createInfra,
  createScope,
  getInfra,
  infraKeys,
  listBlockTemplates,
  listAllInfraScopes,
  listInfras,
  listProviderTypes,
  listProviders,
  listTeamOptions,
  listScopes,
  updateInfra,
  type ListParams,
} from './api';
import { SCOPE_DEDUPLICATOR_HINT } from './deduplication-hint';
import { FieldHint, ScopeDeduplicatorHint } from './deduplication-hint-ui';
import { InfraDeduplicationFields } from './infra-deduplication-fields';
import {
  INFRA_CHANGELOG_DENIED,
  InfraChrome,
  RequiredMark,
  RouteError,
  RouteLoading,
} from './shared';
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
  const mine = listState.value('mine') !== 'false';
  const params = { ...listState.params, type: type || undefined, mine };
  const query = useQuery({
    queryKey: infraKeys.list(params),
    queryFn: () => listInfras(params),
  });
  const currentUser = useCurrentUser();
  const ownedTeams = ownerTeamIds(currentUser.data);
  const columns: TableColumn<InfraBrief>[] = [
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
      render: (infra) => <EntityRefLink entity="team" item={infra.team} />,
    },
    {
      key: 'type',
      label: 'Type',
      sortKey: 'type',
      render: (infra) => infra.type ?? '—',
    },
    {
      key: 'scopes',
      label: 'Scopes',
      render: (infra) =>
        infra.id ? (
          <Link className="icn-link" to={`/infras/${infra.id}/scopes`}>
            {infra.scope_count ?? 0}
          </Link>
        ) : (
          (infra.scope_count ?? 0)
        ),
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
                <option value="opentofu">OpenTofu</option>
              </select>
            </label>
            <label className="flex items-center gap-2 pb-2 text-sm text-slate-700">
              <input
                checked={mine}
                className="size-4 rounded border-slate-300"
                onChange={(event) =>
                  listState.setValue(
                    'mine',
                    event.currentTarget.checked ? 'true' : 'false',
                  )
                }
                type="checkbox"
              />
              Only my infras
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
                emptyDescription="Create an infra to start configuring provider types, templates, and scopes."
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

const INFRA_EXECUTABLE_DEFAULTS = {
  terraform: '/usr/bin/terraform',
  opentofu: '/usr/bin/tofu',
} as const;

type SupportedInfraType = keyof typeof INFRA_EXECUTABLE_DEFAULTS;

function InfraFields({ teamPicker }: { teamPicker: EntityPickerProps }) {
  const [infraType, setInfraType] = useState<SupportedInfraType>('terraform');
  const [executable, setExecutable] = useState<string>(
    INFRA_EXECUTABLE_DEFAULTS.terraform,
  );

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
        <select
          className="icn-input"
          name="type"
          onChange={(event) => {
            const nextType = event.currentTarget.value as SupportedInfraType;
            setExecutable((current) =>
              current === INFRA_EXECUTABLE_DEFAULTS[infraType]
                ? INFRA_EXECUTABLE_DEFAULTS[nextType]
                : current,
            );
            setInfraType(nextType);
          }}
          value={infraType}
        >
          <option value="terraform">Terraform</option>
          <option value="opentofu">OpenTofu</option>
        </select>
      </label>
      <label>
        <span className="icn-label">
          Executable
          <RequiredMark />
        </span>
        <input
          className="icn-input font-mono"
          name="executable"
          onChange={(event) => setExecutable(event.currentTarget.value)}
          required
          value={executable}
        />
      </label>
      <InfraDeduplicationFields />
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
        description="Create the owner boundary before adding templates, providers, and scopes."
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
              noValidate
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
  const scopes = useQuery({
    queryKey: [...infraKeys.scopes(infraId, checklistParams), 'all'],
    queryFn: () => listAllInfraScopes(infraId),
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
      label: 'Create block template',
      complete: Boolean(templates.data?.total),
      to: `/infras/${infraId}/block-templates`,
    },
    {
      label: 'Create scope',
      complete: Boolean(scopes.data?.length),
      to: `/infras/${infraId}/scopes`,
    },
  ];
  const childError =
    scopes.error || templates.error || providerTypes.error || providers.error;

  return (
    <InfraChrome infra={infra.data} section="Overview and setup checklist">
      {childError ? <ApiErrorBanner error={childError} /> : null}
      <div className="grid gap-6 xl:grid-cols-[1fr_1.25fr]">
        <Panel title="Summary">
          <DetailGrid
            items={[
              {
                label: 'Team',
                value: <EntityRefLink entity="team" item={infra.data.team} />,
              },
              { label: 'Type', value: infra.data.type },
              { label: 'Executable', value: infra.data.executable },
              {
                label: 'Deduplicator length',
                value: infra.data.dedup_length,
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

export function InfraScopesPage() {
  const infraId = routeId(useParams().infraId);
  const [creating, setCreating] = useState(false);
  const listState = useListParams('name');
  const queryClient = useQueryClient();
  const infra = useQuery({
    queryKey: infraKeys.detail(infraId),
    queryFn: () => getInfra(infraId),
    enabled: infraId > 0,
  });
  const owner = useIsInfraOwner(infra.data);
  const scopes = useQuery({
    queryKey: infraKeys.scopes(infraId, listState.params),
    queryFn: () => listScopes(infraId, listState.params),
    enabled: infraId > 0,
  });
  const create = useMutation({
    mutationFn: createScope,
    onSuccess: async (created) => {
      await queryClient.invalidateQueries({
        queryKey: ['infras', infraId, 'scopes'],
      });
      setCreating(false);
      if (created.name) listState.setSearch(created.name);
    },
  });

  if (!infraId) return <RouteError error={new Error('Invalid infra ID.')} />;
  if (infra.isPending) return <RouteLoading label="Loading infra scopes…" />;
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
          disabled={!owner || create.isPending}
          form={creating ? 'create-scope-form' : undefined}
          onClick={(event) => {
            if (creating) return;
            // Opening changes this button into a submit button during the click.
            event.preventDefault();
            setCreating(true);
          }}
          title={owner ? undefined : 'Only the infra owner can create scopes.'}
          type={creating ? 'submit' : 'button'}
        >
          {creating ? (
            <Save aria-hidden="true" className="size-4" />
          ) : (
            <Plus aria-hidden="true" className="size-4" />
          )}
          Create Scope
        </button>
      }
      infra={infra.data}
      section="Scopes"
    >
      {creating ? (
        <Panel title="Create scope">
          <form
            noValidate
            className="space-y-5 p-5"
            id="create-scope-form"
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
              } satisfies ScopeCreate);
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
              <div>
                <div className="icn-label inline-flex items-center gap-1.5">
                  <label htmlFor="infra-scope-deduplicator">Deduplicator</label>
                  <RequiredMark />
                  <FieldHint text={SCOPE_DEDUPLICATOR_HINT} />
                </div>
                <input
                  aria-describedby="infra-scope-deduplicator-hint"
                  className="icn-input"
                  id="infra-scope-deduplicator"
                  name="deduplicator"
                  required
                />
                <ScopeDeduplicatorHint
                  id="infra-scope-deduplicator-hint"
                  infra={infra.data}
                />
              </div>
              <label htmlFor="infra-scope-granted-team">
                <span className="icn-label">Granted team</span>
                <EntityPicker
                  id="infra-scope-granted-team"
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
                  queryKey={['teams', 'scope-grant']}
                />
              </label>
              <label htmlFor="infra-scope-default-provider">
                <span className="icn-label">Default provider</span>
                <EntityPicker
                  id="infra-scope-default-provider"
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
                  queryKey={['infras', infraId, 'providers', 'scope-default']}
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
                <Save aria-hidden="true" className="size-4" />
                {create.isPending ? 'Creating…' : 'Create Scope'}
              </button>
            </div>
          </form>
        </Panel>
      ) : null}
      <Panel>
        <SearchForm
          onSearch={listState.setSearch}
          placeholder="Search scopes"
          value={listState.params.q}
        />
        {scopes.isPending ? (
          <p className="p-5 text-sm text-slate-600" role="status">
            Loading scopes…
          </p>
        ) : null}
        {scopes.error ? (
          <div className="p-5">
            <ApiErrorBanner
              error={scopes.error}
              onRetry={() => void scopes.refetch()}
            />
          </div>
        ) : null}
        {scopes.data ? (
          <>
            <ServerTable
              columns={[
                {
                  key: 'name',
                  label: 'Name',
                  sortKey: 'name',
                  render: (scope) => (
                    <Link
                      className="icn-link"
                      to={`/scopes/${scope.id}/blocks`}
                    >
                      {displayName(scope.name)}
                    </Link>
                  ),
                },
                {
                  key: 'granted',
                  label: 'Granted team',
                  render: (scope) => (
                    <EntityRefLink entity="team" item={scope.granted_to} />
                  ),
                },
                {
                  key: 'provider',
                  label: 'Default provider',
                  render: (scope) => (
                    <EntityRefLink
                      entity="provider"
                      item={scope.default_provider}
                    />
                  ),
                },
                {
                  key: 'updated',
                  label: 'Updated',
                  render: (scope) => formatDate(scope.updated_at),
                },
              ]}
              emptyDescription="Create a scope to expose this infra to an owner or customer workflow."
              emptyTitle="No scopes found"
              items={scopes.data.items ?? []}
              onSort={listState.setSort}
              rowKey={(scope) => scope.id ?? scope.name ?? ''}
              sort={listState.params.sort}
            />
            <Pagination
              lastPage={Boolean(scopes.data.last_page)}
              onPage={listState.setPage}
              page={listState.params.page}
              total={scopes.data.total}
            />
          </>
        ) : null}
      </Panel>
    </InfraChrome>
  );
}

export function InfraChangelogPage() {
  const infraId = routeId(useParams().infraId);
  const infra = useQuery({
    queryKey: infraKeys.detail(infraId),
    queryFn: () => getInfra(infraId),
    enabled: infraId > 0,
  });
  const owner = useIsInfraOwner(infra.data);

  if (!infraId) return <RouteError error={new Error('Invalid infra ID.')} />;
  if (infra.isPending) return <RouteLoading label="Loading infra changelog…" />;
  if (infra.error)
    return (
      <RouteError error={infra.error} onRetry={() => void infra.refetch()} />
    );
  if (!infra.data?.team?.id) return null;

  return (
    <InfraChrome infra={infra.data} section="Changelog">
      <ChangelogPanel
        backLabel={`${infra.data.name ?? `Infra #${infraId}`} changelog`}
        canRead={owner}
        deniedReason={INFRA_CHANGELOG_DENIED}
        source={{ kind: 'infra', id: infraId, teamId: infra.data.team.id }}
      />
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
            ? 'Changes affect every scope and configuration object under this infra.'
            : 'Use Edit to change infra ownership and execution settings.'
        }
        title="Infra settings"
      >
        <form
          noValidate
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
            if (Object.keys(payload).length > 0) update.mutate(payload);
            else setEditing(false);
          }}
        >
          <div className="grid gap-5 sm:grid-cols-2">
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
            <InfraDeduplicationFields
              defaultLength={infra.data.dedup_length}
              disabled={!owner || !editing}
            />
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
