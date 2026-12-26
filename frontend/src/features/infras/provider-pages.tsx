import { useEffect, useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Pencil, Plug, Plus, RefreshCw, Save, Trash2, X } from 'lucide-react';
import {
  Link,
  useNavigate,
  useParams,
  useSearchParams,
} from 'react-router-dom';

import { getApiFieldError } from '../../api/client';
import type { Provider, ProviderTypeCreate } from '../../api/types';
import { ApiErrorBanner } from '../../components/api-error-banner';
import { DeletePreviewDialog } from '../../components/delete-preview-dialog';
import { FormErrorBanner, FormFieldError } from '../../components/form-errors';
import {
  ENTITY_PICKER_PAGE_SIZE,
  EntityPicker,
  toEntityPage,
} from '../../components/entity-picker';
import { EntityRefLink } from '../../components/entity-link';
import { displayName, formatDate } from '../../components/format';
import { DetailGrid, PageContent, Panel } from '../../components/page';
import { PageHeader } from '../../components/page-header';
import { Prerequisites } from '../../components/prerequisites';
import {
  Pagination,
  SearchForm,
  ServerTable,
} from '../../components/server-table';
import { StatusBadge } from '../../components/status-badge';
import { StructuredEditor } from '../../components/structured-editor';
import { JobProgress, useTrackedJob } from '../jobs';
import {
  createProvider,
  createProviderType,
  getInfra,
  getProvider,
  getProviderSync,
  getProviderType,
  infraKeys,
  listProviders,
  listProviderTypes,
  syncProviderType,
  updateProvider,
  updateProviderType,
  type ProviderCreate,
  type ProviderTypeUpdate,
  type ProviderUpdate,
} from './api';
import {
  EntityChangelogTabs,
  InfraChrome,
  RequiredMark,
  RouteError,
  RouteLoading,
} from './shared';
import { useIsInfraOwner, useListParams } from './hooks';
import {
  ProviderValuesForm,
  localProviderValues,
  providerConfigSchema,
} from './provider-values-form';
import { FieldHint } from './deduplication-hint-ui';
import { InfraEntitySubPage } from './entity-subpage';
import { parseSecretOverrides } from './secret-overrides';

const SECRET_OVERRIDES_HINT =
  'JSON Pointers to provider configuration values that should be treated as secrets. Use * to traverse one collection level. Enter one pointer per line.';

function routeId(value: string | undefined): number {
  const id = Number(value);
  return Number.isInteger(id) && id > 0 ? id : 0;
}

export function InfraProviderTypesPage() {
  const infraId = routeId(useParams().infraId);
  const [searchParams, setSearchParams] = useSearchParams();
  const providerCreation = useProviderCreation();
  const listState = useListParams('-created_at');
  const queryClient = useQueryClient();
  const navigate = useNavigate();
  const infra = useQuery({
    queryKey: infraKeys.detail(infraId),
    queryFn: () => getInfra(infraId),
    enabled: infraId > 0,
  });
  const owner = useIsInfraOwner(infra.data);
  const creating = searchParams.get('create') === 'true' && owner;
  const setCreating = (open: boolean) => {
    setSearchParams(
      (current) => {
        const next = new URLSearchParams(current);
        if (open) next.set('create', 'true');
        else next.delete('create');
        return next;
      },
      { replace: true },
    );
  };
  const providerTypes = useQuery({
    queryKey: infraKeys.providerTypes(infraId, listState.params),
    queryFn: () => listProviderTypes(infraId, listState.params),
    enabled: infraId > 0,
    retry: false,
    refetchInterval: (query) =>
      query.state.data?.items?.some((item) => item.locked_by_job?.id)
        ? 2000
        : false,
  });
  const create = useMutation({
    mutationFn: (payload: ProviderTypeCreate) =>
      createProviderType(infraId, payload),
    onSuccess: async (created) => {
      await queryClient.invalidateQueries({
        queryKey: ['infras', infraId, 'provider-types'],
      });
      setCreating(false);
      if (created.id) navigate(`/provider-types/${created.id}`);
    },
  });

  if (!infraId) return <RouteError error={new Error('Invalid infra ID.')} />;
  if (infra.isPending) return <RouteLoading label="Loading provider types…" />;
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
          form={creating ? 'create-provider-type-form' : undefined}
          onClick={(event) => {
            if (creating) return;
            // Opening changes this button into a submit button during the click.
            event.preventDefault();
            setCreating(true);
          }}
          title={
            owner
              ? undefined
              : 'Only the infra owner can create provider types.'
          }
          type={creating ? 'submit' : 'button'}
        >
          {creating ? (
            <Save aria-hidden="true" className="size-4" />
          ) : (
            <Plus aria-hidden="true" className="size-4" />
          )}
          Create Provider Type
        </button>
      }
      infra={infra.data}
      section="Provider Types"
    >
      {creating ? (
        <Panel title="Create provider type">
          <form
            noValidate
            className="space-y-5 p-5"
            id="create-provider-type-form"
            onSubmit={(event) => {
              event.preventDefault();
              const form = new FormData(event.currentTarget);
              create.mutate({
                name: String(form.get('name') ?? ''),
                link: String(form.get('link') ?? ''),
                version: String(form.get('version') ?? ''),
                secret_overrides: parseSecretOverrides(
                  form.get('secret_overrides'),
                ),
              });
            }}
          >
            <div className="grid gap-5 sm:grid-cols-3">
              <label>
                <span className="icn-label">
                  Name
                  <RequiredMark />
                </span>
                <input
                  className="icn-input"
                  name="name"
                  placeholder="aws"
                  required
                />
              </label>
              <label>
                <span className="icn-label">
                  Source
                  <RequiredMark />
                </span>
                <input
                  className="icn-input"
                  name="link"
                  placeholder="hashicorp/aws"
                  required
                />
              </label>
              <label>
                <span className="icn-label">
                  Version
                  <RequiredMark />
                </span>
                <input
                  className="icn-input"
                  name="version"
                  placeholder="5.0.0"
                  required
                />
              </label>
            </div>
            <label className="block max-w-2xl">
              <span className="icn-label inline-flex items-center gap-1.5">
                Secret overrides
                <FieldHint text={SECRET_OVERRIDES_HINT} />
              </span>
              <textarea
                className="icn-input min-h-28 font-mono"
                name="secret_overrides"
                placeholder={'/access_key\n/credentials/*/secret_key'}
              />
            </label>
            <p className="text-sm text-slate-600">
              Schema sync starts automatically after creation.
            </p>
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
                {create.isPending ? 'Creating…' : 'Create Provider Type'}
              </button>
            </div>
          </form>
        </Panel>
      ) : null}
      {providerCreation.panel(infraId)}
      <Panel>
        <SearchForm
          onSearch={listState.setSearch}
          placeholder="Search provider types"
          value={listState.params.q}
        />
        {providerTypes.isPending ? (
          <p className="p-5 text-sm text-slate-600" role="status">
            Loading provider types…
          </p>
        ) : null}
        {providerTypes.error ? (
          <div className="p-5">
            <ApiErrorBanner
              error={providerTypes.error}
              onRetry={() => void providerTypes.refetch()}
            />
          </div>
        ) : null}
        {providerTypes.data ? (
          <>
            <ServerTable
              columns={[
                {
                  key: 'name',
                  label: 'Name',
                  sortKey: 'name',
                  render: (type) => (
                    <Link
                      className="icn-link"
                      to={`/provider-types/${type.id}`}
                    >
                      {displayName(type.name)}
                    </Link>
                  ),
                },
                {
                  key: 'link',
                  label: 'Source',
                  sortKey: 'link',
                  render: (type) => type.link ?? '—',
                },
                {
                  key: 'version',
                  label: 'Version',
                  render: (type) => type.version ?? '—',
                },
                {
                  key: 'providers',
                  label: 'Providers',
                  render: (type) =>
                    type.id && (type.provider_count ?? 0) > 0 ? (
                      <Link
                        className="icn-link"
                        to={`/infras/${infraId}/providers?provider_type=${type.id}`}
                      >
                        {type.provider_count}
                      </Link>
                    ) : (
                      (type.provider_count ?? 0)
                    ),
                },
                {
                  key: 'sync',
                  label: 'Schema sync',
                  render: (type) => (
                    <StatusBadge
                      tone={type.locked_by_job?.id ? 'info' : 'success'}
                    >
                      {type.locked_by_job?.id ? 'Syncing' : 'Ready'}
                    </StatusBadge>
                  ),
                },
                {
                  key: 'actions',
                  label: 'Actions',
                  className: 'text-right',
                  render: ({ id, name }) =>
                    id ? (
                      <button
                        aria-label={`Create provider for ${displayName(name)}`}
                        className="icn-button-secondary gap-0.5"
                        disabled={!owner || !providerCreation.canOpen}
                        onClick={() => providerCreation.open(id)}
                        title={
                          owner ? 'Create provider' : CREATE_PROVIDER_OWNER_ONLY
                        }
                        type="button"
                      >
                        <Plug aria-hidden="true" className="size-4" />
                        <Plus aria-hidden="true" className="size-3" />
                      </button>
                    ) : null,
                },
              ]}
              emptyDescription="Create a provider type before configuring providers."
              emptyTitle="No provider types found"
              items={providerTypes.data.items ?? []}
              onSort={listState.setSort}
              rowKey={(type) => type.id ?? type.name ?? ''}
              sort={listState.params.sort}
            />
            <Pagination
              lastPage={Boolean(providerTypes.data.last_page)}
              onPage={listState.setPage}
              page={listState.params.page}
              total={providerTypes.data.total}
            />
          </>
        ) : null}
      </Panel>
    </InfraChrome>
  );
}

export function ProviderTypeDetailPage() {
  const providerTypeId = routeId(useParams().providerTypeId);
  const [editing, setEditing] = useState(false);
  const [deleteOpen, setDeleteOpen] = useState(false);
  const [defaultValues, setDefaultValues] = useState<Record<string, unknown>>();
  const [defaultsValid, setDefaultsValid] = useState(true);
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const providerType = useQuery({
    queryKey: infraKeys.providerType(providerTypeId),
    queryFn: () => getProviderType(providerTypeId),
    enabled: providerTypeId > 0,
    refetchInterval: (query) =>
      query.state.data?.locked_by_job?.id ? 2000 : false,
  });
  const infraId = providerType.data?.infra?.id ?? 0;
  const infra = useQuery({
    queryKey: infraKeys.detail(infraId),
    queryFn: () => getInfra(infraId),
    enabled: infraId > 0,
  });
  const owner = useIsInfraOwner(infra.data);
  const tracked = useTrackedJob(providerType.data?.locked_by_job, [
    infraKeys.providerType(providerTypeId),
    ['infras', infraId, 'provider-types'],
  ]);
  const update = useMutation({
    mutationFn: (payload: ProviderTypeUpdate) =>
      updateProviderType(providerTypeId, payload),
    onSuccess: async () => {
      await queryClient.invalidateQueries({
        queryKey: infraKeys.providerType(providerTypeId),
      });
      await queryClient.invalidateQueries({
        queryKey: ['infras', infraId, 'provider-types'],
      });
      await queryClient.invalidateQueries({ queryKey: ['providers'] });
      setEditing(false);
    },
  });
  const sync = useMutation({
    mutationFn: () => syncProviderType(providerTypeId),
    onSuccess: async (job) => {
      tracked.track(job);
      await queryClient.invalidateQueries({
        queryKey: infraKeys.providerType(providerTypeId),
      });
      await queryClient.invalidateQueries({
        queryKey: ['infras', infraId, 'provider-types'],
      });
    },
  });

  if (!providerTypeId)
    return <RouteError error={new Error('Invalid provider type ID.')} />;
  if (providerType.isPending)
    return <RouteLoading label="Loading provider type…" />;
  if (providerType.error)
    return (
      <RouteError
        error={providerType.error}
        onRetry={() => void providerType.refetch()}
      />
    );
  if (!providerType.data) return null;
  const item = providerType.data;
  const syncing = sync.isPending || tracked.isActive;
  const providerSchema = providerConfigSchema(item.schema);
  const saveDisabled =
    syncing ||
    update.isPending ||
    (providerSchema !== undefined && !defaultsValid);
  return (
    <>
      <PageHeader
        actions={
          <>
            {editing ? (
              <button
                className="icn-button-primary"
                disabled={saveDisabled}
                form="edit-provider-type-form"
                type="submit"
              >
                <Save aria-hidden="true" className="size-4" />
                {update.isPending ? 'Saving…' : 'Save'}
              </button>
            ) : null}
            <button
              className="icn-button-secondary"
              disabled={!owner || (syncing && !editing)}
              onClick={() => {
                if (!editing) {
                  setDefaultValues(undefined);
                  setDefaultsValid(true);
                }
                setEditing((value) => !value);
              }}
              title={
                !owner
                  ? 'Only the infra owner can edit provider types.'
                  : syncing
                    ? editing
                      ? undefined
                      : 'Editing is disabled while schema sync is running.'
                    : undefined
              }
              type="button"
            >
              {editing ? (
                <X aria-hidden="true" className="size-4" />
              ) : (
                <Pencil aria-hidden="true" className="size-4" />
              )}
              {editing ? 'Cancel edit' : 'Edit'}
            </button>
            <button
              className="icn-button-job"
              disabled={!owner || editing || syncing || sync.isPending}
              onClick={() => sync.mutate()}
              title={
                editing
                  ? 'Finish or cancel editing before syncing.'
                  : syncing
                    ? 'Schema sync is already running.'
                    : undefined
              }
              type="button"
            >
              <RefreshCw
                aria-hidden="true"
                className={`size-4 ${syncing ? 'animate-spin' : ''}`}
              />
              {syncing ? 'Syncing schema…' : 'Sync schema'}
            </button>
            <button
              className="icn-button-danger"
              disabled={!owner || syncing}
              onClick={() => setDeleteOpen(true)}
              type="button"
            >
              <Trash2 aria-hidden="true" className="size-4" />
              Delete
            </button>
          </>
        }
        badge={{
          label: syncing ? 'Schema syncing' : owner ? 'Owner' : 'Read-only',
          tone: syncing ? 'info' : owner ? 'success' : 'neutral',
        }}
        breadcrumbs={[
          { label: 'Infras', to: '/infras' },
          {
            label: item.infra?.name ?? `Infra #${infraId}`,
            to: `/infras/${infraId}/provider-types`,
          },
          { label: 'Provider Types' },
        ]}
        metadata={`Created ${formatDate(item.created_at)} · Updated ${formatDate(item.updated_at)}`}
        title={item.name ?? `Provider Type #${item.id}`}
      />
      <EntityChangelogTabs
        base={`/provider-types/${item.id}`}
        childTabs={[
          {
            label: 'Providers',
            segment: 'providers',
            count: item.provider_count ?? 0,
          },
        ]}
        entityLabel="Provider Type"
        owner={owner}
      />
      <PageContent>
        {infra.error ? <ApiErrorBanner error={infra.error} /> : null}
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
        {editing ? (
          <Panel title="Edit provider type">
            <form
              noValidate
              className="space-y-5 p-5"
              id="edit-provider-type-form"
              onSubmit={(event) => {
                event.preventDefault();
                if (saveDisabled) return;
                const form = new FormData(event.currentTarget);
                update.mutate({
                  version: String(form.get('version') ?? ''),
                  default_values: providerSchema ? defaultValues : undefined,
                  secret_overrides: parseSecretOverrides(
                    form.get('secret_overrides'),
                  ),
                });
              }}
            >
              <label className="block max-w-md">
                <span className="icn-label">Version</span>
                <input
                  className="icn-input"
                  defaultValue={item.version}
                  name="version"
                  required
                />
              </label>
              <label className="block max-w-2xl">
                <span className="icn-label inline-flex items-center gap-1.5">
                  Secret overrides
                  <FieldHint text={SECRET_OVERRIDES_HINT} />
                </span>
                <textarea
                  className="icn-input min-h-28 font-mono"
                  defaultValue={item.secret_overrides?.join('\n')}
                  name="secret_overrides"
                  placeholder={'/access_key\n/credentials/*/secret_key'}
                />
              </label>
              <section aria-labelledby="default-values-heading">
                <h3
                  className="mb-3 text-sm font-semibold text-slate-900"
                  id="default-values-heading"
                >
                  Default values
                </h3>
                {providerSchema ? (
                  <ProviderValuesForm
                    mode="edit"
                    onChange={setDefaultValues}
                    onValidityChange={setDefaultsValid}
                    partial
                    schema={providerSchema}
                    value={item.default_values ?? {}}
                    valueMeta={item.default_value_meta}
                  />
                ) : (
                  <p className="rounded-md border border-amber-200 bg-amber-50 p-4 text-sm text-amber-950">
                    Synchronize the provider schema before editing default
                    values.
                  </p>
                )}
              </section>
              <p className="text-sm text-slate-600">
                Changing the version immediately starts schema synchronization.
                Saving only default values does not.
              </p>
              {update.error ? <ApiErrorBanner error={update.error} /> : null}
              <button
                className="icn-button-primary"
                disabled={saveDisabled}
                type="submit"
              >
                <Save aria-hidden="true" className="size-4" />
                {update.isPending ? 'Saving…' : 'Save changes'}
              </button>
            </form>
          </Panel>
        ) : (
          <>
            <Panel title="Summary">
              <DetailGrid
                items={[
                  {
                    label: 'Infra',
                    value: <EntityRefLink entity="infra" item={item.infra} />,
                  },
                  { label: 'Source', value: item.link },
                  { label: 'Version', value: item.version },
                  {
                    label: 'Secret overrides',
                    value: item.secret_overrides?.length ? (
                      <span className="whitespace-pre-line font-mono text-xs">
                        {item.secret_overrides.join('\n')}
                      </span>
                    ) : (
                      '—'
                    ),
                  },
                  {
                    label: 'Schema state',
                    value: syncing ? 'Syncing' : 'Ready',
                  },
                  {
                    label: 'Active sync job',
                    value: item.locked_by_job?.id ? (
                      <Link
                        className="icn-link"
                        to={`/jobs/${item.locked_by_job.id}`}
                      >
                        Job #{item.locked_by_job.id}
                      </Link>
                    ) : (
                      '—'
                    ),
                  },
                  { label: 'Provider type ID', value: item.id },
                ]}
              />
            </Panel>
            <Panel
              description="Shared values inherited by providers unless they supply a top-level override."
              title="Default values"
            >
              <div className="p-5">
                {!providerSchema ? (
                  <p className="text-sm text-slate-600">
                    Default values are unavailable until the provider schema is
                    synchronized.
                  </p>
                ) : (
                  <ProviderValuesForm
                    mode="read"
                    schema={providerSchema}
                    showUnset={false}
                    value={item.default_values ?? {}}
                    valueMeta={item.default_value_meta}
                  />
                )}
              </div>
            </Panel>
            <Panel
              description="Provider configuration schema returned by the IaC executable."
              title="Schema inspector"
            >
              <div className="p-5">
                <StructuredEditor
                  disabled
                  label="Provider schema"
                  minHeight="360px"
                  onChange={() => undefined}
                  value={item.schema ?? {}}
                />
              </div>
            </Panel>
          </>
        )}
        <DeletePreviewDialog
          invalidate={[[...infraKeys.all]]}
          onClose={() => setDeleteOpen(false)}
          onDeleted={() => navigate(`/infras/${infraId}/provider-types`)}
          open={deleteOpen}
          path={`/providertypes/${providerTypeId}`}
        />
      </PageContent>
    </>
  );
}

export function ProviderTypeProvidersPage() {
  const { button, panel } = useProviderCreation();
  return (
    <InfraEntitySubPage
      config={{
        label: 'Provider Type',
        plural: 'Provider Types',
        segment: 'provider-types',
        listSegment: 'provider-types',
        param: 'providerTypeId',
        queryKey: infraKeys.providerType,
        get: getProviderType,
        actions: ({ owner }) => button(owner),
        childTabs: (providerType) => [
          {
            label: 'Providers',
            segment: 'providers',
            count: providerType.provider_count ?? 0,
          },
        ],
      }}
    >
      {({ id, infraId, infraError }) => (
        <>
          {infraError ? <ApiErrorBanner error={infraError} /> : null}
          {panel(infraId, id)}
          <ProvidersPanel fixedProviderTypeId={id} infraId={infraId} />
        </>
      )}
    </InfraEntitySubPage>
  );
}

function ProviderEditor({
  initial,
  infraId,
  fixedProviderTypeId,
  formId = 'provider-form',
  onValidityChange,
  submitting,
  syncDisabledReason,
  error,
  onCancel,
  onSubmit,
}: {
  initial?: Provider;
  infraId: number;
  fixedProviderTypeId?: number;
  formId?: string;
  onValidityChange?: (valid: boolean) => void;
  submitting: boolean;
  syncDisabledReason?: string;
  error?: unknown;
  onCancel: () => void;
  onSubmit: (payload: ProviderCreate | ProviderUpdate) => void;
}) {
  const [values, setValues] = useState<Record<string, unknown>>(() =>
    localProviderValues(initial?.effective_values, initial?.value_meta),
  );
  const [valid, setValid] = useState(false);
  const [managedBySync, setManagedBySync] = useState(
    Boolean(initial?.managed_by_sync),
  );
  const [providerTypeId, setProviderTypeId] = useState(
    initial?.provider_type?.id ?? fixedProviderTypeId,
  );
  const selectedProviderTypeId =
    initial?.provider_type?.id ?? fixedProviderTypeId;
  const providerType = useQuery({
    queryKey: infraKeys.providerType(providerTypeId ?? 0),
    queryFn: () => getProviderType(providerTypeId ?? 0),
    enabled: Boolean(providerTypeId),
    retry: false,
  });
  const schema = providerConfigSchema(providerType.data?.schema);
  const ready = !providerTypeId || (valid && Boolean(schema));
  const nameError = getApiFieldError(error, 'name');
  useEffect(() => {
    onValidityChange?.(ready);
  }, [onValidityChange, ready]);
  return (
    <form
      noValidate
      className="space-y-6 p-5"
      id={formId}
      onSubmit={(event) => {
        event.preventDefault();
        if (submitting || !ready) return;
        const form = new FormData(event.currentTarget);
        onSubmit(
          initial
            ? {
                values,
                ...(managedBySync !== Boolean(initial.managed_by_sync)
                  ? { managed_by_sync: managedBySync }
                  : {}),
              }
            : {
                name: String(form.get('name') ?? ''),
                provider_type: providerTypeId ?? 0,
                values,
              },
        );
      }}
    >
      <div className="grid gap-5 sm:grid-cols-2">
        <label>
          <span className="icn-label">
            Name
            <RequiredMark />
          </span>
          <input
            aria-describedby={nameError ? `${formId}-name-error` : undefined}
            aria-invalid={Boolean(nameError)}
            autoFocus={!initial}
            className="icn-input"
            defaultValue={initial?.name}
            disabled={Boolean(initial)}
            name="name"
            required
          />
          <FormFieldError id={`${formId}-name-error`} message={nameError} />
        </label>
        <label>
          <span className="icn-label">
            Provider type
            <RequiredMark />
          </span>
          <EntityPicker
            defaultValue={selectedProviderTypeId}
            disabled={selectedProviderTypeId !== undefined}
            id="provider-type-picker"
            loadOptions={async (query, page, signal) =>
              toEntityPage(
                await listProviderTypes(
                  infraId,
                  {
                    page,
                    size: ENTITY_PICKER_PAGE_SIZE,
                    q: query,
                    sort: 'name',
                  },
                  signal,
                ),
                (type) => ({ value: type.id!, label: type.name ?? '' }),
              )
            }
            name="provider_type"
            onValueChange={(next) => {
              if (selectedProviderTypeId !== undefined) return;
              setProviderTypeId(next);
              setValues({});
              setValid(false);
            }}
            placeholder="Select provider type"
            queryKey={['infras', infraId, 'provider-types', 'provider-form']}
            required
            selectedOption={
              selectedProviderTypeId
                ? {
                    value: selectedProviderTypeId,
                    label:
                      initial?.provider_type?.name ??
                      providerType.data?.name ??
                      `Provider type #${selectedProviderTypeId}`,
                  }
                : undefined
            }
            value={selectedProviderTypeId}
          />
        </label>
      </div>
      {initial ? (
        <div>
          <label className="flex items-center gap-2">
            <input
              aria-describedby={`${formId}-sync-help`}
              checked={managedBySync}
              className="size-4 rounded border-slate-300 text-blue-600 focus:ring-blue-600"
              disabled={!initial.managed_by_sync && Boolean(syncDisabledReason)}
              name="managed_by_sync"
              onChange={(event) =>
                setManagedBySync(event.currentTarget.checked)
              }
              title={!initial.managed_by_sync ? syncDisabledReason : undefined}
              type="checkbox"
            />
            <span className="text-sm font-medium text-slate-800">
              Manage by provider sync
            </span>
          </label>
          <p
            className="ml-6 mt-1 text-sm text-slate-600"
            id={`${formId}-sync-help`}
          >
            {MANAGED_BY_SYNC_HINT} (see{' '}
            <Link
              className="icn-link"
              rel="noreferrer"
              target="_blank"
              to={`/infras/${infraId}/provider-sync`}
            >
              rules
            </Link>
            ).
          </p>
        </div>
      ) : null}
      <section aria-labelledby="provider-values-heading">
        <h3
          className="mb-3 text-sm font-semibold text-slate-900"
          id="provider-values-heading"
        >
          Provider values
        </h3>
        {!providerTypeId ? (
          <p className="rounded-md border border-slate-200 bg-slate-50 p-4 text-sm text-slate-600">
            Select a provider type to load its configuration fields.
          </p>
        ) : null}
        {providerType.isPending && providerTypeId ? (
          <p className="text-sm text-slate-600" role="status">
            Loading provider schema…
          </p>
        ) : null}
        {providerType.error ? (
          <ApiErrorBanner error={providerType.error} />
        ) : null}
        {providerType.data && !schema ? (
          <div className="rounded-md border border-amber-200 bg-amber-50 p-4 text-sm text-amber-950">
            <p className="font-semibold">Provider schema is unavailable</p>
            <p className="mt-1">
              Synchronize the schema before configuring provider values.{' '}
              <Link
                className="icn-link"
                to={`/provider-types/${providerTypeId}`}
              >
                Open provider type
              </Link>
            </p>
          </div>
        ) : null}
        {schema ? (
          <ProviderValuesForm
            error={error}
            inheritedValues={providerType.data?.default_values}
            inheritedValueMeta={providerType.data?.default_value_meta}
            key={providerTypeId}
            mode={initial ? 'edit' : 'create'}
            onChange={setValues}
            onValidityChange={setValid}
            schema={schema}
            value={initial?.effective_values}
            valueMeta={initial?.value_meta}
          />
        ) : null}
      </section>
      {error ? <FormErrorBanner error={error} /> : null}
      <div className="flex justify-end gap-2 border-t border-slate-200 pt-5">
        <button
          className="icn-button-secondary"
          onClick={onCancel}
          type="button"
        >
          Cancel
        </button>
        <button
          className="icn-button-primary"
          disabled={submitting || !ready}
          type="submit"
        >
          <Save aria-hidden="true" className="size-4" />
          {submitting
            ? 'Saving…'
            : initial
              ? 'Save provider'
              : 'Create provider'}
        </button>
      </div>
    </form>
  );
}

const CREATE_PROVIDER_OWNER_ONLY = 'Only the infra owner can create providers.';
const MANAGED_BY_SYNC_HINT =
  'Keep this provider synced with an external source';

function useProviderCreation() {
  const [creating, setCreating] = useState<{ fixedProviderTypeId?: number }>();
  const [valid, setValid] = useState(false);
  const queryClient = useQueryClient();
  const navigate = useNavigate();
  const create = useMutation({
    mutationFn: ({
      infraId,
      payload,
    }: {
      infraId: number;
      payload: ProviderCreate;
    }) => createProvider(infraId, payload),
    onSuccess: async (created, { infraId, payload }) => {
      await queryClient.invalidateQueries({
        queryKey: ['infras', infraId, 'providers'],
      });
      await queryClient.invalidateQueries({
        queryKey: ['infras', infraId, 'provider-types'],
      });
      await queryClient.invalidateQueries({
        queryKey: infraKeys.providerType(payload.provider_type),
      });
      setCreating(undefined);
      if (created.id) navigate(`/providers/${created.id}`);
    },
  });
  const open = (fixedProviderTypeId?: number) => {
    create.reset();
    setValid(false);
    setCreating({ fixedProviderTypeId });
  };

  return {
    open,
    canOpen: !creating && !create.isPending,
    button: (owner: boolean) => (
      <button
        className="icn-button-primary"
        disabled={!owner || create.isPending || (creating && !valid)}
        form={creating ? 'create-provider-form' : undefined}
        onClick={creating ? undefined : () => open()}
        title={owner ? undefined : CREATE_PROVIDER_OWNER_ONLY}
        type={creating ? 'submit' : 'button'}
      >
        {creating ? (
          <Save aria-hidden="true" className="size-4" />
        ) : (
          <Plus aria-hidden="true" className="size-4" />
        )}
        Create Provider
      </button>
    ),
    panel: (
      infraId: number,
      fixedProviderTypeId = creating?.fixedProviderTypeId,
    ) =>
      creating ? (
        <Panel title="Create provider">
          <ProviderEditor
            error={create.error}
            fixedProviderTypeId={fixedProviderTypeId}
            formId="create-provider-form"
            infraId={infraId}
            onCancel={() => setCreating(undefined)}
            onSubmit={(payload) =>
              create.mutate({ infraId, payload: payload as ProviderCreate })
            }
            onValidityChange={setValid}
            submitting={create.isPending}
          />
        </Panel>
      ) : null,
  };
}

function ProvidersPanel({
  infraId,
  fixedProviderTypeId,
  canCreateProviderType = false,
}: {
  infraId: number;
  fixedProviderTypeId?: number;
  canCreateProviderType?: boolean;
}) {
  const listState = useListParams('name');
  const selectedTypeId = routeId(listState.value('provider_type'));
  const providerTypeId = fixedProviderTypeId ?? selectedTypeId;
  const params = {
    ...listState.params,
    provider_type: providerTypeId || undefined,
  };
  const selectedProviderType = useQuery({
    queryKey: infraKeys.providerType(providerTypeId),
    queryFn: () => getProviderType(providerTypeId),
    enabled: fixedProviderTypeId === undefined && providerTypeId > 0,
    retry: false,
  });
  const providers = useQuery({
    queryKey: infraKeys.providers(infraId, params),
    queryFn: () => listProviders(infraId, params),
    enabled: infraId > 0,
    retry: false,
  });
  const defaultList =
    fixedProviderTypeId === undefined && !params.q && !params.provider_type;
  const emptyProviders = providers.data
    ? (providers.data.total ?? providers.data.items?.length ?? 0) === 0
    : false;
  const prerequisiteParams = { page: 1, size: 1, q: '', sort: 'name' };
  const providerTypes = useQuery({
    queryKey: infraKeys.providerTypes(infraId, prerequisiteParams),
    queryFn: () => listProviderTypes(infraId, prerequisiteParams),
    enabled: infraId > 0 && defaultList && emptyProviders,
    retry: false,
  });
  const checkingPrerequisites =
    defaultList && emptyProviders && providerTypes.isPending;
  const showPrerequisites =
    defaultList &&
    emptyProviders &&
    Boolean(providerTypes.data) &&
    (providerTypes.data?.total ?? providerTypes.data?.items?.length ?? 0) === 0;

  return (
    <Panel>
      <SearchForm
        onSearch={listState.setSearch}
        placeholder="Search providers"
        value={listState.params.q}
      >
        {fixedProviderTypeId === undefined ? (
          <label>
            <span className="icn-label">Provider type</span>
            <EntityPicker
              aria-label="Filter by provider type"
              className="min-w-52"
              loadOptions={async (query, page, signal) =>
                toEntityPage(
                  await listProviderTypes(
                    infraId,
                    {
                      page,
                      size: ENTITY_PICKER_PAGE_SIZE,
                      q: query,
                      sort: 'name',
                    },
                    signal,
                  ),
                  (type) => ({ value: type.id!, label: type.name ?? '' }),
                )
              }
              onValueChange={(value) =>
                listState.setValue('provider_type', value?.toString() ?? '')
              }
              placeholder="All provider types"
              queryKey={[
                'infras',
                infraId,
                'provider-types',
                'provider-filter',
              ]}
              selectedOption={
                providerTypeId
                  ? {
                      value: providerTypeId,
                      label:
                        selectedProviderType.data?.name ??
                        `Provider type #${providerTypeId}`,
                    }
                  : undefined
              }
              value={providerTypeId || undefined}
            />
          </label>
        ) : null}
      </SearchForm>
      {providers.isPending ? (
        <p className="p-5 text-sm text-slate-600" role="status">
          Loading providers…
        </p>
      ) : null}
      {providers.error ? (
        <div className="p-5">
          <ApiErrorBanner
            error={providers.error}
            onRetry={() => void providers.refetch()}
          />
        </div>
      ) : null}
      {providerTypes.error ? (
        <div className="p-5">
          <ApiErrorBanner
            error={providerTypes.error}
            onRetry={() => void providerTypes.refetch()}
          />
        </div>
      ) : null}
      {checkingPrerequisites ? (
        <p className="p-5 text-sm text-slate-600" role="status">
          Checking prerequisites…
        </p>
      ) : null}
      {providers.data && !checkingPrerequisites ? (
        showPrerequisites ? (
          <Prerequisites
            items={[
              {
                id: 'provider-type',
                satisfied: !showPrerequisites,
                description:
                  'Create a provider type before creating a provider.',
                action: canCreateProviderType ? (
                  <Link
                    className="icn-button-primary"
                    to={`/infras/${infraId}/provider-types?create=true`}
                  >
                    <Plus aria-hidden="true" className="size-4" />
                    Create Provider Type
                  </Link>
                ) : (
                  <button
                    className="icn-button-primary"
                    disabled
                    title="Only the infra owner can create provider types."
                    type="button"
                  >
                    <Plus aria-hidden="true" className="size-4" />
                    Create Provider Type
                  </button>
                ),
              },
            ]}
          />
        ) : (
          <>
            <ServerTable
              columns={[
                {
                  key: 'name',
                  label: 'Name',
                  sortKey: 'name',
                  render: (provider) => (
                    <Link className="icn-link" to={`/providers/${provider.id}`}>
                      {displayName(provider.name)}
                    </Link>
                  ),
                },
                {
                  key: 'type',
                  label: 'Provider type',
                  sortKey: 'provider_type',
                  render: (provider) =>
                    provider.provider_type?.id ? (
                      <Link
                        className="icn-link"
                        to={`/provider-types/${provider.provider_type.id}`}
                      >
                        {displayName(provider.provider_type.name)}
                      </Link>
                    ) : (
                      '—'
                    ),
                },
                {
                  key: 'managed',
                  label: 'Managed by',
                  render: (provider) =>
                    provider.managed_by_sync ? (
                      <StatusBadge tone="info">Sync</StatusBadge>
                    ) : (
                      <span className="text-slate-600">Manual</span>
                    ),
                },
                {
                  key: 'updated',
                  label: 'Updated',
                  sortKey: 'updated_at',
                  render: (provider) => formatDate(provider.updated_at),
                },
              ]}
              emptyDescription="Create a provider to supply values to block templates and scopes."
              emptyTitle="No providers found"
              items={providers.data.items ?? []}
              onSort={listState.setSort}
              rowKey={(provider) => provider.id ?? provider.name ?? ''}
              sort={listState.params.sort}
            />
            <Pagination
              lastPage={Boolean(providers.data.last_page)}
              onPage={listState.setPage}
              page={listState.params.page}
              total={providers.data.total}
            />
          </>
        )
      ) : null}
    </Panel>
  );
}

export function InfraProvidersPage() {
  const infraId = routeId(useParams().infraId);
  const { button, panel } = useProviderCreation();
  const infra = useQuery({
    queryKey: infraKeys.detail(infraId),
    queryFn: () => getInfra(infraId),
    enabled: infraId > 0,
  });
  const owner = useIsInfraOwner(infra.data);

  if (!infraId) return <RouteError error={new Error('Invalid infra ID.')} />;
  if (infra.isPending) return <RouteLoading label="Loading providers…" />;
  if (infra.error)
    return (
      <RouteError error={infra.error} onRetry={() => void infra.refetch()} />
    );
  if (!infra.data) return null;

  return (
    <InfraChrome actions={button(owner)} infra={infra.data} section="Providers">
      {panel(infraId)}
      <ProvidersPanel canCreateProviderType={owner} infraId={infraId} />
    </InfraChrome>
  );
}

function ProviderDetailLoaded({ provider }: { provider: Provider }) {
  const infraId = provider.infra?.id ?? 0;
  const [editing, setEditing] = useState(false);
  const [editValid, setEditValid] = useState(false);
  const [deleteOpen, setDeleteOpen] = useState(false);
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const infra = useQuery({
    queryKey: infraKeys.detail(infraId),
    queryFn: () => getInfra(infraId),
    enabled: infraId > 0,
  });
  const owner = useIsInfraOwner(infra.data);
  const providerTypeId = provider.provider_type?.id ?? 0;
  const providerType = useQuery({
    queryKey: infraKeys.providerType(providerTypeId),
    queryFn: () => getProviderType(providerTypeId),
    enabled: providerTypeId > 0,
    retry: false,
  });
  const providerSchema = providerConfigSchema(providerType.data?.schema);
  const managed = Boolean(provider.managed_by_sync);
  // Only owners read the sync rules, which decide whether sync can take over.
  const syncConfig = useQuery({
    queryKey: infraKeys.providerSync(infraId),
    queryFn: () => getProviderSync(infraId),
    enabled: owner && infraId > 0 && editing && !managed,
    retry: false,
  });
  const invalidateProvider = async () => {
    await queryClient.invalidateQueries({
      queryKey: infraKeys.provider(provider.id ?? 0),
    });
    await queryClient.invalidateQueries({
      queryKey: ['infras', infraId, 'providers'],
    });
  };
  const update = useMutation({
    mutationFn: (payload: ProviderUpdate) =>
      updateProvider(provider.id ?? 0, payload),
    onSuccess: async () => {
      await invalidateProvider();
      setEditing(false);
    },
  });
  const hasSyncRule = syncConfig.data?.rules?.some(
    (rule) => rule.provider_type?.id === providerTypeId,
  );
  const syncDisabledReason =
    !managed && hasSyncRule === false
      ? 'No sync rule for this provider type.'
      : undefined;

  return (
    <>
      <PageHeader
        actions={
          <>
            {editing ? (
              <button
                className="icn-button-primary"
                disabled={update.isPending || !editValid}
                form="edit-provider-form"
                type="submit"
              >
                <Save aria-hidden="true" className="size-4" />
                {update.isPending ? 'Saving…' : 'Save'}
              </button>
            ) : null}
            <button
              className="icn-button-secondary"
              disabled={!owner}
              onClick={() => {
                if (!editing) setEditValid(false);
                setEditing((value) => !value);
              }}
              title={
                owner ? undefined : 'Only the infra owner can edit providers.'
              }
              type="button"
            >
              {editing ? (
                <X aria-hidden="true" className="size-4" />
              ) : (
                <Pencil aria-hidden="true" className="size-4" />
              )}
              {editing ? 'Cancel edit' : 'Edit'}
            </button>
            <button
              className="icn-button-danger"
              disabled={!owner}
              onClick={() => setDeleteOpen(true)}
              type="button"
            >
              <Trash2 aria-hidden="true" className="size-4" />
              Delete
            </button>
          </>
        }
        badge={{
          label: owner ? 'Owner' : 'Read-only',
          tone: owner ? 'success' : 'neutral',
        }}
        breadcrumbs={[
          { label: 'Infras', to: '/infras' },
          {
            label: provider.infra?.name ?? `Infra #${infraId}`,
            to: `/infras/${infraId}/providers`,
          },
          { label: 'Providers' },
        ]}
        metadata={`Created ${formatDate(provider.created_at)} · Updated ${formatDate(provider.updated_at)}`}
        title={provider.name ?? `Provider #${provider.id}`}
      />
      <EntityChangelogTabs
        base={`/providers/${provider.id}`}
        entityLabel="Provider"
        owner={owner}
      />
      <PageContent>
        {infra.error ? <ApiErrorBanner error={infra.error} /> : null}
        {editing ? (
          <Panel title="Edit provider">
            <ProviderEditor
              error={update.error}
              formId="edit-provider-form"
              infraId={infraId}
              initial={provider}
              onCancel={() => setEditing(false)}
              onSubmit={(payload) => update.mutate(payload as ProviderUpdate)}
              onValidityChange={setEditValid}
              submitting={update.isPending}
              syncDisabledReason={syncDisabledReason}
            />
          </Panel>
        ) : (
          <>
            <Panel title="Summary">
              <DetailGrid
                items={[
                  {
                    label: 'Infra',
                    value: (
                      <EntityRefLink entity="infra" item={provider.infra} />
                    ),
                  },
                  {
                    label: 'Provider type',
                    value: provider.provider_type?.id ? (
                      <Link
                        className="icn-link"
                        to={`/provider-types/${provider.provider_type.id}`}
                      >
                        {displayName(provider.provider_type.name)}
                      </Link>
                    ) : (
                      '—'
                    ),
                  },
                  {
                    label: 'Managed by',
                    value: managed ? (
                      <Link
                        className="icn-link"
                        to={`/infras/${infraId}/provider-sync`}
                      >
                        Provider sync
                      </Link>
                    ) : (
                      'Manual'
                    ),
                  },
                  { label: 'Provider ID', value: provider.id },
                  { label: 'Updated', value: formatDate(provider.updated_at) },
                ]}
              />
            </Panel>
            <Panel title="Provider values">
              <div className="p-5">
                {providerType.isPending && providerTypeId ? (
                  <p className="text-sm text-slate-600" role="status">
                    Loading provider schema…
                  </p>
                ) : null}
                {providerType.error ? (
                  <ApiErrorBanner
                    error={providerType.error}
                    onRetry={() => void providerType.refetch()}
                  />
                ) : null}
                {providerType.data && !providerSchema ? (
                  <p className="text-sm text-slate-600">
                    Provider schema is unavailable.{' '}
                    <Link
                      className="icn-link"
                      to={`/provider-types/${providerTypeId}`}
                    >
                      Open provider type
                    </Link>
                  </p>
                ) : null}
                {providerSchema ? (
                  <ProviderValuesForm
                    mode="read"
                    schema={providerSchema}
                    value={provider.effective_values ?? {}}
                    valueMeta={provider.value_meta}
                  />
                ) : null}
              </div>
            </Panel>
          </>
        )}
        <DeletePreviewDialog
          invalidate={[[...infraKeys.all]]}
          onClose={() => setDeleteOpen(false)}
          onDeleted={() => navigate(`/infras/${infraId}/providers`)}
          open={deleteOpen}
          path={`/providers/${provider.id}`}
        />
      </PageContent>
    </>
  );
}

export function ProviderDetailPage() {
  const providerId = routeId(useParams().providerId);
  const provider = useQuery({
    queryKey: infraKeys.provider(providerId),
    queryFn: () => getProvider(providerId),
    enabled: providerId > 0,
  });
  if (!providerId)
    return <RouteError error={new Error('Invalid provider ID.')} />;
  if (provider.isPending) return <RouteLoading label="Loading provider…" />;
  if (provider.error)
    return (
      <RouteError
        error={provider.error}
        onRetry={() => void provider.refetch()}
      />
    );
  return provider.data ? (
    <ProviderDetailLoaded
      key={provider.data.updated_at}
      provider={provider.data}
    />
  ) : null;
}
