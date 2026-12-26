import { useId, useRef, useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Pencil, Plus, RefreshCw, Save, Settings, Trash2 } from 'lucide-react';
import { Link, useParams } from 'react-router-dom';

import { getApiFieldError } from '../../api/client';
import { entityLabel } from '../../api/entity-links';
import type {
  DataFile,
  Infra,
  ProviderSyncConfig,
  ProviderSyncRule,
  ProviderTypeBrief,
} from '../../api/types';
import { ApiErrorBanner } from '../../components/api-error-banner';
import { DeletePreviewItemLink } from '../../components/delete-preview-dialog';
import {
  ENTITY_PICKER_PAGE_SIZE,
  EntityPicker,
  toEntityPage,
} from '../../components/entity-picker';
import { EntityRefLink } from '../../components/entity-link';
import { FormErrorBanner, FormFieldError } from '../../components/form-errors';
import { displayName } from '../../components/format';
import { DetailGrid, EmptyState, Panel } from '../../components/page';
import { ServerTable } from '../../components/server-table';
import { StatusBadge } from '../../components/status-badge';
import { JobProgress, useTrackedJob } from '../jobs';
import {
  getInfra,
  getProviderSync,
  getProviderType,
  findDataFileByPath,
  infraKeys,
  listAllProviderTypes,
  listDataFiles,
  listTeamDataSourceOptions,
  runProviderSync,
  updateProviderSync,
} from './api';
import { useIsInfraOwner } from './hooks';
import {
  providerSyncResults,
  ruleDraft,
  rulesWith,
  rulesWithout,
  unboundRequiredFields,
  type SyncRuleDraft,
  type SyncTypeResult,
} from './provider-sync';
import {
  providerConfigSchema,
  type ProviderValueSchema,
} from './provider-values-form';
import {
  InfraChrome,
  PROVIDER_SYNC_DENIED,
  RequiredMark,
  RouteError,
  RouteLoading,
} from './shared';

const SYNC_RUNNING = 'Provider sync is running.';
const SOURCE_REQUIRED = 'Select an inventory data source first.';

function routeId(value: string | undefined): number {
  const id = Number(value);
  return Number.isInteger(id) && id > 0 ? id : 0;
}

export function InfraProviderSyncPage() {
  const infraId = routeId(useParams().infraId);
  const infra = useQuery({
    queryKey: infraKeys.detail(infraId),
    queryFn: () => getInfra(infraId),
    enabled: infraId > 0,
  });
  const owner = useIsInfraOwner(infra.data);

  if (!infraId) return <RouteError error={new Error('Invalid infra ID.')} />;
  if (infra.isPending) return <RouteLoading label="Loading provider sync…" />;
  if (infra.error)
    return (
      <RouteError error={infra.error} onRetry={() => void infra.refetch()} />
    );
  if (!infra.data) return null;
  if (!owner) {
    return (
      <InfraChrome infra={infra.data} section="Provider sync">
        <Panel>
          <EmptyState
            description={`${PROVIDER_SYNC_DENIED}.`}
            title="Provider sync is restricted"
          />
        </Panel>
      </InfraChrome>
    );
  }
  return <ProviderSyncLoaded infra={infra.data} />;
}

function ProviderSyncLoaded({ infra }: { infra: Infra }) {
  const infraId = infra.id ?? 0;
  const queryClient = useQueryClient();
  const config = useQuery({
    queryKey: infraKeys.providerSync(infraId),
    queryFn: () => getProviderSync(infraId),
  });
  const types = useQuery({
    queryKey: infraKeys.allProviderTypes(infraId),
    queryFn: () => listAllProviderTypes(infraId),
  });
  const tracked = useTrackedJob(config.data?.locked_by_job, [
    infraKeys.providerSync(infraId),
    ['infras', infraId, 'providers'],
    ['infras', infraId, 'provider-types'],
    ['providers'],
    ['provider-types'],
  ]);
  const run = useMutation({
    mutationFn: (providerTypeIds?: number[]) =>
      runProviderSync(
        infraId,
        providerTypeIds ? { provider_type_ids: providerTypeIds } : {},
      ),
    onSuccess: (job) => {
      tracked.track(job);
      void queryClient.invalidateQueries({
        queryKey: infraKeys.providerSync(infraId),
      });
    },
  });
  const syncing = run.isPending || tracked.isActive;
  const locked = syncing || Boolean(config.data?.locked_by_job?.id);
  const hasSource = Boolean(config.data?.data_source?.id);
  const enabledRules = (config.data?.rules ?? []).filter(
    (rule) => rule.enabled,
  ).length;
  const syncBlocked = !config.data
    ? 'Provider sync configuration is unavailable.'
    : locked
      ? 'Provider sync is already running.'
      : !hasSource
        ? SOURCE_REQUIRED
        : enabledRules === 0
          ? 'Enable at least one rule first.'
          : undefined;
  const results = providerSyncResults(tracked.job);

  return (
    <InfraChrome
      actions={
        <button
          className="icn-button-job"
          disabled={Boolean(syncBlocked)}
          onClick={() => run.mutate(undefined)}
          title={syncBlocked ?? 'Sync providers of every enabled rule.'}
          type="button"
        >
          <RefreshCw
            aria-hidden="true"
            className={`size-4 ${syncing ? 'animate-spin' : ''}`}
          />
          {syncing ? 'Syncing providers…' : 'Sync providers'}
        </button>
      }
      infra={infra}
      section="Provider sync"
    >
      {run.error || tracked.error ? (
        <ApiErrorBanner error={run.error ?? tracked.error} />
      ) : null}
      {tracked.job ? (
        <JobProgress
          cancelPending={tracked.cancelPending}
          job={tracked.job}
          onCancel={() => void tracked.cancel()}
        />
      ) : null}
      {results ? (
        <SyncResultsPanel
          infraId={infraId}
          jobId={tracked.job?.id}
          results={results}
        />
      ) : null}
      {config.isPending ? (
        <p className="text-sm text-slate-600" role="status">
          Loading provider sync configuration…
        </p>
      ) : null}
      {config.error ? (
        <ApiErrorBanner
          error={config.error}
          onRetry={() => void config.refetch()}
        />
      ) : null}
      {config.data ? (
        <>
          <SyncSourcePanel config={config.data} infra={infra} locked={locked} />
          <SyncRulesPanel
            config={config.data}
            infraId={infraId}
            locked={locked}
            onSync={(providerTypeId) => run.mutate([providerTypeId])}
            types={types}
          />
        </>
      ) : null}
    </InfraChrome>
  );
}

function SyncSourcePanel({
  infra,
  config,
  locked,
}: {
  infra: Infra;
  config: ProviderSyncConfig;
  locked: boolean;
}) {
  const infraId = infra.id ?? 0;
  const teamId = infra.team?.id ?? 0;
  const queryClient = useQueryClient();
  const [editing, setEditing] = useState(false);
  const [sourceId, setSourceId] = useState<number>();
  const current = config.data_source?.id ? config.data_source : undefined;
  const update = useMutation({
    mutationFn: (dataSource: number | null) =>
      updateProviderSync(infraId, { data_source: dataSource }),
    onSuccess: async () => {
      await queryClient.invalidateQueries({
        queryKey: infraKeys.providerSync(infraId),
      });
      setEditing(false);
    },
  });
  const sourceError = getApiFieldError(update.error, 'data_source');

  return (
    <Panel
      actions={
        editing ? null : (
          <button
            className="icn-button-secondary"
            disabled={locked}
            onClick={() => {
              update.reset();
              setSourceId(current?.id);
              setEditing(true);
            }}
            title={locked ? SYNC_RUNNING : 'Change the inventory data source'}
            type="button"
          >
            <Settings aria-hidden="true" className="size-4" />
            Edit
          </button>
        )
      }
      description="A data source of the infra owner team. Every rule reads its inventory file from it."
      title="Inventory source"
    >
      {editing ? (
        <form
          noValidate
          className="space-y-4 p-5"
          onSubmit={(event) => {
            event.preventDefault();
            if (sourceId === current?.id) setEditing(false);
            else update.mutate(sourceId ?? null);
          }}
        >
          <label className="block max-w-xl" htmlFor="provider-sync-source">
            <span className="icn-label">Data source</span>
            <EntityPicker
              aria-describedby={
                sourceError ? 'provider-sync-source-error' : undefined
              }
              aria-invalid={Boolean(sourceError)}
              id="provider-sync-source"
              loadOptions={async (query, page, signal) =>
                toEntityPage(
                  await listTeamDataSourceOptions(
                    teamId,
                    {
                      page,
                      size: ENTITY_PICKER_PAGE_SIZE,
                      q: query,
                      sort: 'name',
                    },
                    signal,
                  ),
                  (source) => ({
                    value: source.id!,
                    label: `${source.name} (${source.type})`,
                  }),
                )
              }
              name="data_source"
              onValueChange={setSourceId}
              placeholder="Not configured"
              queryKey={['teams', teamId, 'data-sources', 'provider-sync']}
              selectedOption={
                current?.id
                  ? {
                      value: current.id,
                      label: current.name || `Data source #${current.id}`,
                    }
                  : undefined
              }
              value={sourceId}
            />
            <FormFieldError
              id="provider-sync-source-error"
              message={sourceError}
            />
          </label>
          <p className="text-sm text-slate-600">
            The source applies to every rule. Remove all rules before clearing
            it.
          </p>
          {update.error ? <FormErrorBanner error={update.error} /> : null}
          <div className="flex justify-end gap-2">
            <button
              className="icn-button-secondary"
              onClick={() => setEditing(false)}
              type="button"
            >
              Cancel
            </button>
            <button
              className="icn-button-primary"
              disabled={update.isPending || locked}
              type="submit"
            >
              <Save aria-hidden="true" className="size-4" />
              {update.isPending ? 'Saving…' : 'Save source'}
            </button>
          </div>
        </form>
      ) : (
        <DetailGrid
          items={[
            {
              label: 'Data source',
              value: current ? (
                <EntityRefLink entity="data_source" item={current} />
              ) : (
                'Not configured'
              ),
            },
            {
              label: 'Enabled rules',
              value: (config.rules ?? []).filter((rule) => rule.enabled).length,
            },
          ]}
        />
      )}
    </Panel>
  );
}

type RuleRow = { type: ProviderTypeBrief; rule?: ProviderSyncRule };

function SyncRulesPanel({
  infraId,
  config,
  types,
  locked,
  onSync,
}: {
  infraId: number;
  config: ProviderSyncConfig;
  types: {
    data?: ProviderTypeBrief[];
    error: unknown;
    isPending: boolean;
    refetch: () => unknown;
  };
  locked: boolean;
  onSync: (providerTypeId: number) => void;
}) {
  const queryClient = useQueryClient();
  const [editingTypeId, setEditingTypeId] = useState<number>();
  const hasSource = Boolean(config.data_source?.id);
  const remove = useMutation({
    mutationFn: (providerTypeId: number) =>
      updateProviderSync(infraId, {
        rules: rulesWithout(config.rules, providerTypeId),
      }),
    onSuccess: () =>
      queryClient.invalidateQueries({
        queryKey: infraKeys.providerSync(infraId),
      }),
  });
  const rows: RuleRow[] = (types.data ?? []).map((type) => ({
    type,
    rule: config.rules?.find((rule) => rule.provider_type?.id === type.id),
  }));

  return (
    <Panel
      description="Each provider type reads its providers from one JSON file: an array of objects, one per provider. Sync uses the saved rules."
      title="Rules"
    >
      {remove.error ? (
        <div className="px-5 pt-5">
          <ApiErrorBanner error={remove.error} />
        </div>
      ) : null}
      {types.isPending ? (
        <p className="p-5 text-sm text-slate-600" role="status">
          Loading provider types…
        </p>
      ) : null}
      {types.error ? (
        <div className="p-5">
          <ApiErrorBanner
            error={types.error}
            onRetry={() => void types.refetch()}
          />
        </div>
      ) : null}
      {types.data ? (
        <ServerTable
          columns={[
            {
              key: 'type',
              label: 'Provider type',
              render: ({ type }) => (
                <EntityRefLink entity="provider_type" item={type} />
              ),
            },
            {
              key: 'rule',
              label: 'Rule',
              render: ({ rule }) =>
                rule ? (
                  <StatusBadge tone={rule.enabled ? 'success' : 'neutral'}>
                    {rule.enabled ? 'Enabled' : 'Disabled'}
                  </StatusBadge>
                ) : (
                  <span className="text-slate-500">Not configured</span>
                ),
            },
            {
              key: 'file',
              label: 'Inventory file',
              render: ({ rule }) =>
                rule?.file ? <code className="text-xs">{rule.file}</code> : '—',
            },
            {
              key: 'name',
              label: 'Name path',
              render: ({ rule }) =>
                rule?.name_path ? (
                  <code className="text-xs">{rule.name_path}</code>
                ) : (
                  '—'
                ),
            },
            {
              key: 'fields',
              label: 'Bound fields',
              render: ({ rule }) => (rule ? (rule.fields?.length ?? 0) : '—'),
            },
            {
              key: 'actions',
              label: 'Actions',
              className: 'text-right',
              render: ({ type, rule }) => (
                <RuleActions
                  editing={editingTypeId === type.id}
                  hasSource={hasSource}
                  locked={locked}
                  onEdit={() => setEditingTypeId(type.id)}
                  onRemove={() => {
                    if (
                      type.id &&
                      window.confirm(
                        `Remove the sync rule of ${displayName(type.name)}? Its providers stop being managed by sync and keep their current values.`,
                      )
                    ) {
                      remove.mutate(type.id);
                    }
                  }}
                  onSync={() => type.id && onSync(type.id)}
                  removing={remove.isPending}
                  rule={rule}
                  typeName={displayName(type.name)}
                />
              ),
            },
          ]}
          emptyDescription="Create a provider type before configuring provider sync."
          emptyTitle="No provider types found"
          expandedRowId={({ type }) => `provider-sync-rule-${type.id}`}
          isExpanded={({ type }) => editingTypeId === type.id}
          items={rows}
          renderExpandedRow={({ type, rule }) => (
            <SyncRuleEditor
              config={config}
              infraId={infraId}
              locked={locked}
              onClose={() => setEditingTypeId(undefined)}
              providerType={type}
              rule={rule}
            />
          )}
          rowKey={({ type }) => type.id ?? type.name ?? ''}
        />
      ) : null}
    </Panel>
  );
}

function RuleActions({
  rule,
  typeName,
  hasSource,
  locked,
  editing,
  removing,
  onEdit,
  onSync,
  onRemove,
}: {
  rule?: ProviderSyncRule;
  typeName: string;
  hasSource: boolean;
  locked: boolean;
  editing: boolean;
  removing: boolean;
  onEdit: () => void;
  onSync: () => void;
  onRemove: () => void;
}) {
  const editBlocked = locked
    ? SYNC_RUNNING
    : !hasSource
      ? SOURCE_REQUIRED
      : editing
        ? 'The rule is open below.'
        : undefined;
  const syncBlocked = !rule?.enabled
    ? 'Only enabled rules can sync.'
    : locked
      ? 'Provider sync is already running.'
      : undefined;
  const removeBlocked = !rule
    ? 'This provider type has no rule.'
    : locked
      ? SYNC_RUNNING
      : undefined;
  const EditIcon = rule ? Pencil : Plus;
  const editLabel = rule
    ? `Edit sync rule of ${typeName}`
    : `Configure sync rule for ${typeName}`;

  return (
    <div className="inline-flex gap-2">
      <button
        aria-label={editLabel}
        className="icn-button-secondary"
        disabled={Boolean(editBlocked)}
        onClick={onEdit}
        title={editBlocked ?? editLabel}
        type="button"
      >
        <EditIcon aria-hidden="true" className="size-4" />
      </button>
      <button
        aria-label={`Sync providers of ${typeName}`}
        className="icn-button-secondary"
        disabled={Boolean(syncBlocked)}
        onClick={onSync}
        title={syncBlocked ?? `Sync providers of ${typeName}`}
        type="button"
      >
        <RefreshCw aria-hidden="true" className="size-4" />
      </button>
      <button
        aria-label={`Remove sync rule of ${typeName}`}
        className="icn-button-secondary hover:text-red-700"
        disabled={Boolean(removeBlocked) || removing}
        onClick={onRemove}
        title={removeBlocked ?? `Remove sync rule of ${typeName}`}
        type="button"
      >
        <Trash2 aria-hidden="true" className="size-4" />
      </button>
    </div>
  );
}

type RuleEditorProps = {
  infraId: number;
  config: ProviderSyncConfig;
  providerType: ProviderTypeBrief;
  rule?: ProviderSyncRule;
  locked: boolean;
  onClose: () => void;
};

// Loads the schema and defaults first, so a new rule can start with bindings
// for required fields. A saved rule stores a path, which the file picker
// selects by its ID.
function SyncRuleEditor(props: RuleEditorProps) {
  const typeId = props.providerType.id ?? 0;
  const sourceId = props.config.data_source?.id ?? 0;
  const savedPath = props.rule?.file ?? '';
  const detail = useQuery({
    queryKey: infraKeys.providerType(typeId),
    queryFn: () => getProviderType(typeId),
    enabled: typeId > 0,
    retry: false,
  });
  const lookupFile = sourceId > 0 && savedPath !== '';
  const savedFile = useQuery({
    queryKey: ['datasources', sourceId, 'files', 'by-path', savedPath],
    queryFn: ({ signal }) => findDataFileByPath(sourceId, savedPath, signal),
    enabled: lookupFile,
    retry: false,
  });
  if (detail.isPending || (lookupFile && savedFile.isPending)) {
    return (
      <p className="p-5 text-sm text-slate-600" role="status">
        Loading sync rule…
      </p>
    );
  }
  const error =
    detail.error ??
    (lookupFile ? savedFile.error : null) ??
    (detail.data ? null : new Error('Provider type is unavailable.'));
  if (error || !detail.data) {
    return (
      <div className="p-5">
        <ApiErrorBanner
          error={error}
          onRetry={() => {
            void detail.refetch();
            if (lookupFile) void savedFile.refetch();
          }}
        />
      </div>
    );
  }
  return (
    <SyncRuleForm
      {...props}
      defaults={detail.data.default_values}
      savedFile={(lookupFile && savedFile.data) || undefined}
      schema={providerConfigSchema(detail.data.schema)}
    />
  );
}

function SyncRuleForm({
  infraId,
  config,
  providerType,
  rule,
  locked,
  onClose,
  schema,
  defaults,
  savedFile,
}: RuleEditorProps & {
  schema?: ProviderValueSchema;
  defaults?: Record<string, unknown>;
  savedFile?: DataFile;
}) {
  const id = useId();
  const typeId = providerType.id ?? 0;
  const sourceId = config.data_source?.id ?? 0;
  const queryClient = useQueryClient();
  const [draft, setDraft] = useState<SyncRuleDraft>(() =>
    ruleDraft(rule, schema, defaults),
  );
  const [fileId, setFileId] = useState(savedFile?.id);
  const filePaths = useRef(
    new Map(savedFile?.id ? [[savedFile.id, savedFile.path ?? '']] : []),
  );
  const missingFile =
    rule?.file && !savedFile && fileId === undefined ? rule.file : undefined;
  const save = useMutation({
    mutationFn: () =>
      updateProviderSync(infraId, {
        rules: rulesWith(config.rules, typeId, draft),
      }),
    onSuccess: async () => {
      await queryClient.invalidateQueries({
        queryKey: infraKeys.providerSync(infraId),
      });
      onClose();
    },
  });
  const error = (field: string) => getApiFieldError(save.error, field);
  const ruleErrors = ['rules', 'data_source'].flatMap((field) => {
    const message = error(field);
    return message ? [`${field.replace('_', ' ')}: ${message}`] : [];
  });
  const unbound = unboundRequiredFields(schema, defaults, draft.fields);
  const typeName = displayName(providerType.name);
  const setField = (
    index: number,
    patch: Partial<SyncRuleDraft['fields'][0]>,
  ) =>
    setDraft((current) => ({
      ...current,
      fields: current.fields.map((field, position) =>
        position === index ? { ...field, ...patch } : field,
      ),
    }));

  return (
    <form
      aria-labelledby={`${id}-title`}
      noValidate
      className="space-y-5 border-l-4 border-blue-300 bg-white p-5"
      onSubmit={(event) => {
        event.preventDefault();
        save.mutate();
      }}
    >
      <h3 className="font-semibold text-slate-950" id={`${id}-title`}>
        {rule ? 'Edit' : 'Configure'} sync rule for {typeName}
      </h3>
      {!schema ? (
        <div className="rounded-md border border-amber-200 bg-amber-50 p-4 text-sm text-amber-950">
          <p className="font-semibold">Provider schema is unavailable</p>
          <p className="mt-1">
            Enabled rules are checked against the schema. Save the rule disabled
            or{' '}
            <Link className="icn-link" to={`/provider-types/${typeId}`}>
              synchronize the schema
            </Link>{' '}
            first.
          </p>
        </div>
      ) : null}
      <label className="flex items-start gap-2 text-sm text-slate-800">
        <input
          checked={draft.enabled}
          className="mt-0.5 size-4 rounded border-slate-300"
          name="enabled"
          onChange={(event) => {
            const enabled = event.currentTarget.checked;
            setDraft((current) => ({ ...current, enabled }));
          }}
          type="checkbox"
        />
        <span>
          <span className="font-medium">Enabled</span>
          <span className="block text-slate-600">
            Enabled rules take part in sync and are validated against the
            provider schema on save. A disabled rule is a draft.
          </span>
        </span>
      </label>
      <div className="grid gap-5 sm:grid-cols-2">
        <div>
          <label className="icn-label" htmlFor={`${id}-file`}>
            Inventory file
            <RequiredMark />
          </label>
          <EntityPicker
            aria-describedby={`${id}-file-hint${error('file') ? ` ${id}-file-error` : ''}`}
            aria-invalid={Boolean(error('file'))}
            className="font-mono"
            id={`${id}-file`}
            loadOptions={async (query, page, signal) => {
              const result = await listDataFiles(
                sourceId,
                {
                  page,
                  size: ENTITY_PICKER_PAGE_SIZE,
                  q: query,
                  sort: 'path',
                },
                signal,
              );
              for (const file of result.items ?? []) {
                if (file.id && file.path) {
                  filePaths.current.set(file.id, file.path);
                }
              }
              return toEntityPage(result, (file) => ({
                value: file.id!,
                label: file.path ?? `File #${file.id}`,
              }));
            }}
            name="file"
            onValueChange={(value) => {
              setFileId(value);
              const file = value ? (filePaths.current.get(value) ?? '') : '';
              setDraft((current) => ({ ...current, file }));
            }}
            placeholder="Select an inventory file"
            queryKey={['datasources', sourceId, 'files', 'provider-sync']}
            required
            selectedOption={
              savedFile?.id
                ? {
                    value: savedFile.id,
                    label: savedFile.path ?? `File #${savedFile.id}`,
                  }
                : undefined
            }
            value={fileId}
          />
          <span
            className="mt-1 block text-xs text-slate-500"
            id={`${id}-file-hint`}
          >
            A JSON file in {config.data_source?.name || 'the inventory source'}.
          </span>
          {missingFile ? (
            <p
              className="mt-2 rounded-md border border-amber-200 bg-amber-50 p-3 text-sm text-amber-950"
              role="status"
            >
              The saved file <code>{missingFile}</code> is not in the inventory
              source. Select another file, or save to keep the saved path.
            </p>
          ) : null}
          <FormFieldError id={`${id}-file-error`} message={error('file')} />
        </div>
        <label htmlFor={`${id}-name-path`}>
          <span className="icn-label">
            Name path
            <RequiredMark />
          </span>
          <input
            aria-describedby={`${id}-name-path-hint${error('name_path') ? ` ${id}-name-path-error` : ''}`}
            aria-invalid={Boolean(error('name_path'))}
            className="icn-input font-mono"
            id={`${id}-name-path`}
            name="name_path"
            onChange={(event) => {
              const namePath = event.currentTarget.value;
              setDraft((current) => ({ ...current, name_path: namePath }));
            }}
            placeholder="/name"
            required
            value={draft.name_path}
          />
          <span
            className="mt-1 block text-xs text-slate-500"
            id={`${id}-name-path-hint`}
          >
            JSON Pointer to each record&apos;s provider name.
          </span>
          <FormFieldError
            id={`${id}-name-path-error`}
            message={error('name_path')}
          />
        </label>
      </div>
      <fieldset className="space-y-3">
        <legend className="text-sm font-semibold text-slate-900">
          Field bindings
        </legend>
        <p className="text-sm text-slate-600">
          Each binding copies a record value, found by a JSON Pointer, into a
          provider field. A value missing from the record stays unset, so a
          provider-type default can apply.
        </p>
        {draft.fields.length === 0 ? (
          <p className="text-sm text-slate-500">No fields are bound.</p>
        ) : (
          <ul className="space-y-3">
            {draft.fields.map((field, index) => (
              <FieldBindingRow
                field={field}
                fields={draft.fields}
                id={`${id}-field-${index}`}
                index={index}
                key={index}
                nameError={error(`fields[${index}].field_name`)}
                onChange={(patch) => setField(index, patch)}
                onRemove={() =>
                  setDraft((current) => ({
                    ...current,
                    fields: current.fields.filter(
                      (_, position) => position !== index,
                    ),
                  }))
                }
                pathError={error(`fields[${index}].path`)}
                schema={schema}
              />
            ))}
          </ul>
        )}
        <button
          className="icn-button-secondary"
          onClick={() =>
            setDraft((current) => ({
              ...current,
              fields: [...current.fields, { field_name: '', path: '' }],
            }))
          }
          type="button"
        >
          <Plus aria-hidden="true" className="size-4" />
          Add field
        </button>
        <FormFieldError id={`${id}-fields-error`} message={error('fields')} />
        {unbound.length > 0 ? (
          <p className="rounded-md border border-amber-200 bg-amber-50 p-3 text-sm text-amber-950">
            Required fields without a provider-type default need a binding:{' '}
            <span className="font-mono">{unbound.join(', ')}</span>
          </p>
        ) : null}
      </fieldset>
      {ruleErrors.length > 0 ? (
        <ul
          className="list-disc space-y-1 pl-5 text-sm text-red-700"
          role="alert"
        >
          {ruleErrors.map((message) => (
            <li key={message}>{message}</li>
          ))}
        </ul>
      ) : null}
      {save.error ? <FormErrorBanner error={save.error} /> : null}
      <div className="flex justify-end gap-2 border-t border-slate-200 pt-5">
        <button
          className="icn-button-secondary"
          onClick={onClose}
          type="button"
        >
          Cancel
        </button>
        <button
          className="icn-button-primary"
          disabled={save.isPending || locked}
          title={locked ? SYNC_RUNNING : undefined}
          type="submit"
        >
          <Save aria-hidden="true" className="size-4" />
          {save.isPending ? 'Saving…' : 'Save rule'}
        </button>
      </div>
    </form>
  );
}

function FieldBindingRow({
  id,
  index,
  field,
  fields,
  schema,
  nameError,
  pathError,
  onChange,
  onRemove,
}: {
  id: string;
  index: number;
  field: SyncRuleDraft['fields'][0];
  fields: SyncRuleDraft['fields'];
  schema?: ProviderValueSchema;
  nameError?: string;
  pathError?: string;
  onChange: (patch: Partial<SyncRuleDraft['fields'][0]>) => void;
  onRemove: () => void;
}) {
  const required = new Set(schema?.required ?? []);
  const properties = Object.keys(schema?.properties ?? {}).sort();
  if (field.field_name && !properties.includes(field.field_name)) {
    properties.unshift(field.field_name);
  }
  const taken = new Set(
    fields
      .filter((_, position) => position !== index)
      .map((item) => item.field_name),
  );
  const nameProps = {
    'aria-describedby': nameError ? `${id}-name-error` : undefined,
    'aria-invalid': Boolean(nameError),
    className: 'icn-input font-mono',
    id: `${id}-name`,
    value: field.field_name,
  };

  return (
    <li className="grid items-start gap-3 sm:grid-cols-[1fr_1fr_auto]">
      <label htmlFor={`${id}-name`}>
        <span className="icn-label">Provider field</span>
        {schema ? (
          <select
            {...nameProps}
            onChange={(event) =>
              onChange({ field_name: event.currentTarget.value })
            }
          >
            <option value="">Select a field</option>
            {properties.map((name) => (
              <option disabled={taken.has(name)} key={name} value={name}>
                {required.has(name) ? `${name} (required)` : name}
              </option>
            ))}
          </select>
        ) : (
          <input
            {...nameProps}
            onChange={(event) =>
              onChange({ field_name: event.currentTarget.value })
            }
            placeholder="host"
          />
        )}
        <FormFieldError id={`${id}-name-error`} message={nameError} />
      </label>
      <label htmlFor={`${id}-path`}>
        <span className="icn-label">Record path</span>
        <input
          aria-describedby={pathError ? `${id}-path-error` : undefined}
          aria-invalid={Boolean(pathError)}
          className="icn-input font-mono"
          id={`${id}-path`}
          onChange={(event) => onChange({ path: event.currentTarget.value })}
          placeholder="/address"
          value={field.path}
        />
        <FormFieldError id={`${id}-path-error`} message={pathError} />
      </label>
      <button
        aria-label={`Remove binding ${index + 1}`}
        className="icn-button-secondary mt-7"
        onClick={onRemove}
        title="Remove binding"
        type="button"
      >
        <Trash2 aria-hidden="true" className="size-4" />
      </button>
    </li>
  );
}

function SyncCount({ label, value }: { label: string; value: number }) {
  return (
    <div>
      <dt className="text-xs uppercase tracking-wide text-slate-500">
        {label}
      </dt>
      <dd className="font-semibold text-slate-900">{value}</dd>
    </div>
  );
}

function SyncResultsPanel({
  infraId,
  jobId,
  results,
}: {
  infraId: number;
  jobId?: number;
  results: SyncTypeResult[];
}) {
  return (
    <Panel
      description={
        jobId
          ? `Results of job #${jobId}. Each provider type is synced on its own.`
          : undefined
      }
      title="Sync results"
    >
      {results.length === 0 ? (
        <EmptyState
          description="The job did not report any provider types."
          title="No results"
        />
      ) : (
        <ul className="divide-y divide-slate-100">
          {results.map((result, index) => (
            <li
              className="space-y-3 px-5 py-4"
              key={result.provider_type?.id ?? index}
            >
              <div className="flex flex-wrap items-center justify-between gap-3">
                <div className="flex items-center gap-2">
                  <EntityRefLink
                    entity="provider_type"
                    item={result.provider_type}
                  />
                  <SyncResultBadge result={result} />
                </div>
                {result.error ? null : (
                  <dl className="flex gap-6 text-sm">
                    <SyncCount label="Created" value={result.created} />
                    <SyncCount label="Updated" value={result.updated} />
                    <SyncCount label="Unchanged" value={result.unchanged} />
                    <SyncCount label="Deleted" value={result.deleted} />
                  </dl>
                )}
              </div>
              {result.error ? (
                <p className="text-sm text-red-700">{result.error}</p>
              ) : null}
              {result.conflicts.length > 0 ? (
                <div className="text-sm text-slate-700">
                  <p className="font-medium text-slate-900">
                    Skipped names used by manual providers or other types
                  </p>
                  <p className="mt-1">
                    {result.conflicts.map((name, position) => (
                      <span key={name}>
                        {position > 0 ? ', ' : null}
                        <Link
                          className="icn-link font-mono"
                          to={`/infras/${infraId}/providers?q=${encodeURIComponent(name)}`}
                        >
                          {name}
                        </Link>
                      </span>
                    ))}
                  </p>
                </div>
              ) : null}
              {result.retained.length > 0 ? (
                <div className="text-sm text-slate-700">
                  <p className="font-medium text-slate-900">
                    Kept because they are still in use
                  </p>
                  <ul className="mt-1 space-y-1">
                    {result.retained.map((item, position) => (
                      <li key={item.provider?.id ?? position}>
                        <EntityRefLink entity="provider" item={item.provider} />
                        {' — '}
                        <RetainedBlockers blockers={item.blockers} />
                      </li>
                    ))}
                  </ul>
                </div>
              ) : null}
            </li>
          ))}
        </ul>
      )}
    </Panel>
  );
}

function SyncResultBadge({ result }: { result: SyncTypeResult }) {
  if (result.error) return <StatusBadge tone="danger">Failed</StatusBadge>;
  if (result.conflicts.length > 0 || result.retained.length > 0) {
    return <StatusBadge tone="warning">Needs attention</StatusBadge>;
  }
  return <StatusBadge tone="success">Synced</StatusBadge>;
}

function RetainedBlockers({
  blockers,
}: {
  blockers: SyncTypeResult['retained'][0]['blockers'];
}) {
  const groups = blockers.filter((blocker) => blocker.items?.length);
  if (groups.length === 0) return <span>still referenced</span>;
  return (
    <span>
      {groups.map((blocker, group) => (
        <span key={blocker.entity ?? group}>
          {group > 0 ? '; ' : null}
          {entityLabel(blocker.entity)}:{' '}
          {(blocker.items ?? []).map((item, position) => (
            <span key={item.id ?? position}>
              {position > 0 ? ', ' : null}
              <DeletePreviewItemLink
                entity={blocker.entity}
                id={item.id}
                label={item.name || `#${item.id}`}
              />
            </span>
          ))}
          {(blocker.total ?? 0) > (blocker.items?.length ?? 0)
            ? ` and ${(blocker.total ?? 0) - (blocker.items?.length ?? 0)} more`
            : null}
        </span>
      ))}
    </span>
  );
}
