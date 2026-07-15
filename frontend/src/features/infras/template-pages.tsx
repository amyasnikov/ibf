import { useId, useMemo, useRef, useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Pencil, Plus, Save, Trash2, X } from 'lucide-react';
import { Link, useNavigate, useParams } from 'react-router-dom';

import type { BlockTemplate, BlockTemplateCreate } from '../../api/types';
import {
  duplicateFieldNames,
  resourceTemplateFields,
  type ResourceTemplateField,
} from '../../api/template-fields';
import { ApiErrorBanner } from '../../components/api-error-banner';
import { DeletePreviewDialog } from '../../components/delete-preview-dialog';
import {
  ENTITY_PICKER_PAGE_SIZE,
  EntityPicker,
  toEntityPage,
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
} from '../../components/server-table';
import { StructuredEditor } from '../../components/structured-editor';
import {
  createBlockTemplate,
  getDataSource,
  getBlockTemplate,
  getInfra,
  infraKeys,
  createDataFile,
  listAllDataFiles,
  listBlockTemplates,
  listDataFiles,
  listTeamDataSourceOptions,
  listTemplateBlocks,
  updateBlockTemplate,
  type BlockTemplateUpdate,
} from './api';
import { InfraChrome, RequiredMark, RouteError, RouteLoading } from './shared';
import { useIsInfraOwner, useListParams } from './hooks';
import {
  TemplateFieldEditor,
  TemplateFieldsView,
} from './template-field-editor';

function routeId(value: string | undefined): number {
  const id = Number(value);
  return Number.isInteger(id) && id > 0 ? id : 0;
}

function isObject(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value);
}

function TemplateForm({
  infraId,
  teamId,
  initial,
  submitting,
  error,
  submitLabel,
  onCancel,
  onSubmit,
}: {
  infraId: number;
  teamId: number;
  initial?: BlockTemplate;
  submitting: boolean;
  error?: unknown;
  submitLabel: string;
  onCancel: () => void;
  onSubmit: (payload: BlockTemplateCreate | BlockTemplateUpdate) => void;
}) {
  const parsedFields = resourceTemplateFields(initial?.form_fields ?? []);
  const [formFields, setFormFields] = useState<ResourceTemplateField[]>(
    parsedFields ?? [],
  );
  const [validatorEnabled, setValidatorEnabled] = useState(
    Boolean(initial?.validator),
  );
  const [validatorContext, setValidatorContext] = useState<unknown>(
    initial?.validator?.user_context ?? {},
  );
  const [contextValid, setContextValid] = useState(true);
  const [iacSourceId, setIacSourceId] = useState(
    initial?.iac?.data_source?.id ?? 0,
  );
  const [validatorSourceId, setValidatorSourceId] = useState(
    initial?.validator?.data_source?.id ?? 0,
  );
  const [iacPath, setIacPath] = useState(initial?.iac?.path ?? '');
  const [validatorPath, setValidatorPath] = useState(
    initial?.validator?.path ?? '',
  );
  const [validatorFileId, setValidatorFileId] = useState<number>();
  const [newModulePath, setNewModulePath] = useState('');
  const [newValidatorPath, setNewValidatorPath] = useState('');
  const queryClient = useQueryClient();
  const moduleListId = useId();
  const validatorFilePaths = useRef(new Map<number, string>());
  const iacFiles = useQuery({
    queryKey: ['datasources', iacSourceId, 'files', 'path-picker'],
    queryFn: () => listAllDataFiles(iacSourceId),
    enabled: iacSourceId > 0,
  });
  const selectedValidatorFile = useQuery({
    queryKey: [
      'datasources',
      validatorSourceId,
      'files',
      'selected',
      validatorPath,
    ],
    queryFn: ({ signal }) =>
      listDataFiles(
        validatorSourceId,
        {
          page: 1,
          size: 1,
          q: '',
          sort: 'path',
          path: validatorPath,
        },
        signal,
      ),
    enabled:
      validatorSourceId > 0 &&
      validatorPath !== '' &&
      validatorFileId === undefined,
  });
  const iacSource = useQuery({
    queryKey: ['datasources', iacSourceId, 'detail'],
    queryFn: () => getDataSource(iacSourceId),
    enabled: iacSourceId > 0,
  });
  const validatorSource = useQuery({
    queryKey: ['datasources', validatorSourceId, 'detail'],
    queryFn: () => getDataSource(validatorSourceId),
    enabled: validatorSourceId > 0,
  });
  const moduleDirectories = useMemo(
    () =>
      [
        ...new Set(
          (iacFiles.data ?? []).flatMap((file) => {
            const path = file.path ?? '';
            const separator = path.lastIndexOf('/');
            return separator > 0 ? [path.slice(0, separator)] : [];
          }),
        ),
      ].sort(),
    [iacFiles.data],
  );
  const selectedValidatorFileId =
    validatorFileId ?? selectedValidatorFile.data?.items?.[0]?.id;
  const createFile = useMutation({
    mutationFn: async ({
      kind,
      sourceId,
      path,
    }: {
      kind: 'module' | 'validator';
      sourceId: number;
      path: string;
    }) => {
      const normalized = path.replace(/^\/+|\/+$/g, '');
      if (!normalized) throw new Error('Enter a path.');
      const filePath = kind === 'module' ? `${normalized}/main.tf` : normalized;
      const created = await createDataFile(sourceId, {
        path: filePath,
        data:
          kind === 'module'
            ? '# New IaCinator module\n'
            : 'function validate(block, context) {\n  return null;\n}\n',
      });
      return { fileId: created.id, kind, path: normalized, sourceId };
    },
    onSuccess: async ({ fileId, kind, path, sourceId }) => {
      await queryClient.invalidateQueries({
        queryKey: ['datasources', sourceId, 'files', 'path-picker'],
      });
      await queryClient.invalidateQueries({
        queryKey: [
          'entity-picker',
          'datasources',
          sourceId,
          'files',
          'validator',
        ],
      });
      if (kind === 'module') {
        setIacPath(path);
        setNewModulePath('');
      } else {
        setValidatorPath(path);
        setValidatorFileId(fileId);
        setNewValidatorPath('');
      }
    },
  });

  return (
    <form
      className="space-y-6 p-5"
      onSubmit={(event) => {
        event.preventDefault();
        if (
          parsedFields === null ||
          duplicateFieldNames(formFields).size > 0 ||
          (validatorEnabled && (!contextValid || !isObject(validatorContext)))
        ) {
          return;
        }
        const form = new FormData(event.currentTarget);
        const validator = validatorEnabled
          ? {
              type: 'javascript',
              data_source: validatorSourceId,
              path: validatorPath,
              user_context: validatorContext as Record<string, unknown>,
            }
          : initial
            ? null
            : undefined;
        const base = {
          name: String(form.get('name') ?? ''),
          form_fields: formFields,
          iac: {
            data_source: iacSourceId,
            path: iacPath,
          },
          validator,
        };
        onSubmit(base as BlockTemplateCreate | BlockTemplateUpdate);
      }}
    >
      <div className="grid gap-5 sm:grid-cols-2">
        <label className="sm:col-span-2">
          <span className="icn-label">
            Name
            <RequiredMark />
          </span>
          <input
            className="icn-input"
            defaultValue={initial?.name}
            name="name"
            required
          />
        </label>
        <label htmlFor="template-iac-data-source">
          <span className="icn-label">
            IaC data source
            <RequiredMark />
          </span>
          <EntityPicker
            id="template-iac-data-source"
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
            name="iac_data_source"
            onValueChange={(value) => {
              setIacSourceId(value ?? 0);
              setIacPath('');
            }}
            placeholder="Select a data source"
            queryKey={['teams', teamId, 'data-sources', 'template-iac']}
            required
            selectedOption={
              initial?.iac?.data_source?.id
                ? {
                    value: initial.iac.data_source.id,
                    label: initial.iac.data_source.name ?? '',
                  }
                : undefined
            }
            value={iacSourceId || undefined}
          />
        </label>
        <div>
          <label htmlFor="iac-module-path">
            <span className="icn-label">
              Module directory
              <RequiredMark />
            </span>
            <input
              className="icn-input font-mono"
              id="iac-module-path"
              list={moduleListId}
              name="iac_path"
              onChange={(event) => setIacPath(event.target.value)}
              placeholder="modules/network"
              required
              value={iacPath}
            />
          </label>
          <datalist id={moduleListId}>
            {moduleDirectories.map((path) => (
              <option key={path} value={path} />
            ))}
          </datalist>
          {iacFiles.isPending && iacSourceId ? (
            <p className="mt-1 text-xs text-slate-500">Loading module paths…</p>
          ) : null}
          {iacSource.data?.type === 'local' ? (
            <details className="mt-2 rounded-md border border-slate-200 p-2">
              <summary className="cursor-pointer text-sm font-medium text-blue-700">
                Create a module directory
              </summary>
              <div className="mt-2 flex gap-2">
                <input
                  aria-label="New module directory"
                  className="icn-input font-mono"
                  onChange={(event) => setNewModulePath(event.target.value)}
                  placeholder="modules/new-module"
                  value={newModulePath}
                />
                <button
                  className="icn-button-secondary"
                  disabled={!newModulePath || createFile.isPending}
                  onClick={() =>
                    createFile.mutate({
                      kind: 'module',
                      path: newModulePath,
                      sourceId: iacSourceId,
                    })
                  }
                  type="button"
                >
                  <Plus aria-hidden="true" className="size-4" />
                  Create
                </button>
              </div>
            </details>
          ) : iacSource.data?.type === 'git' ? (
            <p className="mt-1 text-xs text-slate-500">
              Git module directories come from synchronized files.
            </p>
          ) : null}
        </div>
      </div>
      {parsedFields === null ? (
        <p className="text-sm text-red-700" role="alert">
          This template contains an unsupported form field and cannot be edited
          visually.
        </p>
      ) : (
        <TemplateFieldEditor
          currentTemplateId={initial?.id}
          fields={formFields}
          infraId={infraId}
          onChange={setFormFields}
        />
      )}
      <section className="space-y-4 rounded-md border border-slate-200 p-4">
        <label className="flex items-center gap-3">
          <input
            checked={validatorEnabled}
            onChange={(event) =>
              setValidatorEnabled(event.currentTarget.checked)
            }
            type="checkbox"
          />
          <span className="text-sm font-semibold text-slate-900">
            Use JavaScript validator
          </span>
        </label>
        {validatorEnabled ? (
          <>
            <div className="grid gap-5 sm:grid-cols-2">
              <label htmlFor="template-validator-data-source">
                <span className="icn-label">Validator data source</span>
                <EntityPicker
                  id="template-validator-data-source"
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
                  name="validator_data_source"
                  onValueChange={(value) => {
                    setValidatorSourceId(value ?? 0);
                    setValidatorPath('');
                    setValidatorFileId(undefined);
                    validatorFilePaths.current.clear();
                  }}
                  placeholder="Select a data source"
                  queryKey={[
                    'teams',
                    teamId,
                    'data-sources',
                    'template-validator',
                  ]}
                  required
                  selectedOption={
                    initial?.validator?.data_source?.id
                      ? {
                          value: initial.validator.data_source.id,
                          label: initial.validator.data_source.name ?? '',
                        }
                      : undefined
                  }
                  value={validatorSourceId || undefined}
                />
              </label>
              <div>
                <label htmlFor="validator-file-path">
                  <span className="icn-label">Validator file path</span>
                  <EntityPicker
                    className="font-mono"
                    disabled={validatorSourceId <= 0}
                    id="validator-file-path"
                    loadOptions={async (query, page, signal) => {
                      const result = await listDataFiles(
                        validatorSourceId,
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
                          validatorFilePaths.current.set(file.id, file.path);
                        }
                      }
                      return toEntityPage(result, (file) => ({
                        value: file.id!,
                        label: file.path ?? `File #${file.id}`,
                      }));
                    }}
                    onValueChange={(value) => {
                      setValidatorFileId(value);
                      setValidatorPath(
                        value
                          ? (validatorFilePaths.current.get(value) ?? '')
                          : '',
                      );
                    }}
                    placeholder={
                      validatorSourceId > 0
                        ? 'Select a validator file'
                        : 'Select a data source first'
                    }
                    queryKey={[
                      'datasources',
                      validatorSourceId,
                      'files',
                      'validator',
                    ]}
                    required
                    selectedOption={
                      selectedValidatorFileId && validatorPath
                        ? {
                            value: selectedValidatorFileId,
                            label: validatorPath,
                          }
                        : undefined
                    }
                    value={selectedValidatorFileId}
                  />
                </label>
                <div className="mt-2 flex flex-wrap items-center gap-2">
                  {selectedValidatorFileId ? (
                    <Link
                      aria-label="Open validator editor in a new tab"
                      className="icn-link text-sm"
                      rel="noreferrer"
                      target="_blank"
                      to={`/files/${selectedValidatorFileId}?language=javascript`}
                    >
                      Open validator editor
                    </Link>
                  ) : null}
                  {validatorSource.data?.type === 'git' ? (
                    <span className="text-xs text-slate-500">
                      Git validator files come from sync.
                    </span>
                  ) : null}
                </div>
                {validatorSource.data?.type === 'local' ? (
                  <details className="mt-2 rounded-md border border-slate-200 p-2">
                    <summary className="cursor-pointer text-sm font-medium text-blue-700">
                      Create a validator file
                    </summary>
                    <div className="mt-2 flex gap-2">
                      <input
                        aria-label="New validator file path"
                        className="icn-input font-mono"
                        onChange={(event) =>
                          setNewValidatorPath(event.target.value)
                        }
                        placeholder="validators/new-validator.js"
                        value={newValidatorPath}
                      />
                      <button
                        className="icn-button-secondary"
                        disabled={!newValidatorPath || createFile.isPending}
                        onClick={() =>
                          createFile.mutate({
                            kind: 'validator',
                            path: newValidatorPath,
                            sourceId: validatorSourceId,
                          })
                        }
                        type="button"
                      >
                        <Plus aria-hidden="true" className="size-4" />
                        Create
                      </button>
                    </div>
                  </details>
                ) : null}
              </div>
            </div>
            <StructuredEditor
              label="Validator user context"
              minHeight="160px"
              onChange={setValidatorContext}
              onValidityChange={setContextValid}
              value={validatorContext}
            />
            {!isObject(validatorContext) ? (
              <p className="text-sm text-red-700" role="alert">
                Validator user context must be a YAML or JSON object.
              </p>
            ) : null}
          </>
        ) : null}
      </section>
      {error ? <ApiErrorBanner error={error} /> : null}
      {iacFiles.error ||
      selectedValidatorFile.error ||
      createFile.error ||
      iacSource.error ||
      validatorSource.error ? (
        <ApiErrorBanner
          error={
            iacFiles.error ||
            selectedValidatorFile.error ||
            createFile.error ||
            iacSource.error ||
            validatorSource.error
          }
        />
      ) : null}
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
          disabled={
            submitting ||
            parsedFields === null ||
            duplicateFieldNames(formFields).size > 0 ||
            (validatorEnabled &&
              (!contextValid || !isObject(validatorContext))) ||
            iacFiles.isPending ||
            Boolean(iacFiles.error)
          }
          type="submit"
        >
          <Save aria-hidden="true" className="size-4" />
          {submitting ? 'Saving…' : submitLabel}
        </button>
      </div>
    </form>
  );
}

export function InfraBlockTemplatesPage() {
  const infraId = routeId(useParams().infraId);
  const [creating, setCreating] = useState(false);
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const listState = useListParams('name');
  const infra = useQuery({
    queryKey: infraKeys.detail(infraId),
    queryFn: () => getInfra(infraId),
    enabled: infraId > 0,
  });
  const owner = useIsInfraOwner(infra.data);
  const templates = useQuery({
    queryKey: infraKeys.templates(infraId, listState.params),
    queryFn: () => listBlockTemplates(infraId, listState.params),
    enabled: infraId > 0,
    retry: false,
  });
  const create = useMutation({
    mutationFn: (payload: BlockTemplateCreate) =>
      createBlockTemplate(infraId, payload),
    onSuccess: async (created) => {
      await queryClient.invalidateQueries({
        queryKey: ['infras', infraId, 'block-templates'],
      });
      setCreating(false);
      if (created.id) navigate(`/block-templates/${created.id}`);
    },
  });

  if (!infraId) return <RouteError error={new Error('Invalid infra ID.')} />;
  if (infra.isPending)
    return <RouteLoading label="Loading resource templates…" />;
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
          title={
            owner ? undefined : 'Only the infra owner can create templates.'
          }
          type="button"
        >
          <Plus aria-hidden="true" className="size-4" />
          Create Resource Template
        </button>
      }
      infra={infra.data}
      section="Resource Templates"
    >
      {creating ? (
        <Panel title="Create resource template">
          <TemplateForm
            error={create.error}
            infraId={infraId}
            onCancel={() => setCreating(false)}
            onSubmit={(payload) =>
              create.mutate(payload as BlockTemplateCreate)
            }
            submitLabel="Create template"
            submitting={create.isPending}
            teamId={infra.data.team?.id ?? 0}
          />
        </Panel>
      ) : null}
      <Panel>
        <SearchForm
          onSearch={listState.setSearch}
          placeholder="Search resource templates"
          value={listState.params.q}
        />
        {templates.isPending ? (
          <p className="p-5 text-sm text-slate-600" role="status">
            Loading templates…
          </p>
        ) : null}
        {templates.error ? (
          <div className="p-5">
            <ApiErrorBanner
              error={templates.error}
              onRetry={() => void templates.refetch()}
            />
          </div>
        ) : null}
        {templates.data ? (
          <>
            <ServerTable
              columns={[
                {
                  key: 'name',
                  label: 'Name',
                  sortKey: 'name',
                  render: (template) => (
                    <Link
                      className="icn-link"
                      to={`/block-templates/${template.id}`}
                    >
                      {displayName(template.name)}
                    </Link>
                  ),
                },
                {
                  key: 'source',
                  label: 'IaC data source',
                  render: (template) =>
                    displayName(template.iac?.data_source?.name),
                },
                {
                  key: 'path',
                  label: 'IaC path',
                  render: (template) => (
                    <code className="text-xs">{template.iac?.path ?? '—'}</code>
                  ),
                },
                {
                  key: 'validator',
                  label: 'Validator',
                  render: (template) => template.validator?.type ?? 'None',
                },
                {
                  key: 'fields',
                  label: 'Form fields',
                  render: (template) => template.form_field_count ?? 0,
                },
              ]}
              emptyDescription="Templates define the resource forms available to tenants."
              emptyTitle="No resource templates found"
              items={templates.data.items ?? []}
              onSort={listState.setSort}
              rowKey={(template) => template.id ?? template.name ?? ''}
              sort={listState.params.sort}
            />
            <Pagination
              lastPage={Boolean(templates.data.last_page)}
              onPage={listState.setPage}
              page={listState.params.page}
              total={templates.data.total}
            />
          </>
        ) : null}
      </Panel>
    </InfraChrome>
  );
}

function BlockTemplateDetailLoaded({ template }: { template: BlockTemplate }) {
  const infraId = template.infra?.id ?? 0;
  const displayFields = resourceTemplateFields(template.form_fields ?? []);
  const [editing, setEditing] = useState(false);
  const [deleteOpen, setDeleteOpen] = useState(false);
  const listState = useListParams('name');
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const infra = useQuery({
    queryKey: infraKeys.detail(infraId),
    queryFn: () => getInfra(infraId),
    enabled: infraId > 0,
  });
  const owner = useIsInfraOwner(infra.data);
  const blocks = useQuery({
    queryKey: infraKeys.templateBlocks(template.id ?? 0, listState.params),
    queryFn: () => listTemplateBlocks(template.id ?? 0, listState.params),
    enabled: owner && Boolean(template.id),
    retry: false,
  });
  const update = useMutation({
    mutationFn: (payload: BlockTemplateUpdate) =>
      updateBlockTemplate(template.id ?? 0, payload),
    onSuccess: async () => {
      await queryClient.invalidateQueries({
        queryKey: infraKeys.template(template.id ?? 0),
      });
      await queryClient.invalidateQueries({
        queryKey: ['infras', infraId, 'block-templates'],
      });
      setEditing(false);
    },
  });

  return (
    <>
      <PageHeader
        actions={
          <>
            <button
              className="icn-button-secondary"
              disabled={!owner}
              onClick={() => setEditing((value) => !value)}
              title={
                owner ? undefined : 'Only the infra owner can edit templates.'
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
            label: template.infra?.name ?? `Infra #${infraId}`,
            to: `/infras/${infraId}/block-templates`,
          },
          { label: 'Resource Templates' },
        ]}
        metadata={`Created ${formatDate(template.created_at)} · Updated ${formatDate(template.updated_at)}`}
        title={template.name ?? `Resource Template #${template.id}`}
      />
      <PageContent>
        {infra.error ? <ApiErrorBanner error={infra.error} /> : null}
        {editing ? (
          <Panel title="Edit resource template">
            <TemplateForm
              error={update.error}
              infraId={infraId}
              initial={template}
              onCancel={() => setEditing(false)}
              onSubmit={(payload) =>
                update.mutate(payload as BlockTemplateUpdate)
              }
              submitLabel="Save template"
              submitting={update.isPending}
              teamId={infra.data?.team?.id ?? 0}
            />
          </Panel>
        ) : (
          <>
            <div className="max-w-5xl space-y-6">
              <Panel title="Summary">
                <DetailGrid
                  items={[
                    { label: 'Infra', value: template.infra?.name },
                    {
                      label: 'IaC data source',
                      value: template.iac?.data_source?.name,
                    },
                    { label: 'IaC path', value: template.iac?.path },
                    {
                      label: 'Validator',
                      value: template.validator?.type ?? 'None',
                    },
                    {
                      label: 'Validator path',
                      value: template.validator?.path,
                    },
                    {
                      label: 'Form field count',
                      value: template.form_fields?.length ?? 0,
                    },
                  ]}
                />
              </Panel>
              {template.validator?.error ? (
                <ApiErrorBanner error={new Error(template.validator.error)} />
              ) : null}
              <Panel title="Form fields">
                {displayFields ? (
                  <TemplateFieldsView fields={displayFields} />
                ) : (
                  <p className="p-5 text-sm text-red-700" role="alert">
                    This template contains an unsupported form field.
                  </p>
                )}
              </Panel>
            </div>
          </>
        )}
        <Panel title="Resource blocks using this template">
          {!owner ? (
            <EmptyState
              description="This relationship list is available only to the infra owner."
              title="Owner access required"
            />
          ) : null}
          {owner && blocks.isPending ? (
            <p className="p-5 text-sm text-slate-600" role="status">
              Loading resource blocks…
            </p>
          ) : null}
          {owner && blocks.error ? (
            <div className="p-5">
              <ApiErrorBanner
                error={blocks.error}
                onRetry={() => void blocks.refetch()}
              />
            </div>
          ) : null}
          {owner && blocks.data ? (
            <>
              <SearchForm
                onSearch={listState.setSearch}
                placeholder="Search resource blocks"
                value={listState.params.q}
              />
              <ServerTable
                columns={[
                  {
                    key: 'name',
                    label: 'Name',
                    sortKey: 'name',
                    render: (block) => displayName(block.name),
                  },
                  {
                    key: 'tenant',
                    label: 'Tenant',
                    render: (block) =>
                      block.tenant?.id ? (
                        <Link
                          className="icn-link"
                          to={`/tenants/${block.tenant.id}/blocks`}
                        >
                          {displayName(block.tenant.name)}
                        </Link>
                      ) : (
                        '—'
                      ),
                  },
                  {
                    key: 'status',
                    label: 'Status',
                    render: (block) => block.status ?? '—',
                  },
                ]}
                emptyTitle="No resource blocks use this template"
                items={blocks.data.items ?? []}
                onSort={listState.setSort}
                rowKey={(block) => block.id ?? block.name ?? ''}
                sort={listState.params.sort}
              />
              <Pagination
                lastPage={Boolean(blocks.data.last_page)}
                onPage={listState.setPage}
                page={listState.params.page}
                total={blocks.data.total}
              />
            </>
          ) : null}
        </Panel>
        <DeletePreviewDialog
          invalidate={[[...infraKeys.templates(infraId, listState.params)]]}
          onClose={() => setDeleteOpen(false)}
          onDeleted={() => navigate(`/infras/${infraId}/block-templates`)}
          open={deleteOpen}
          path={`/blocktemplates/${template.id}`}
        />
      </PageContent>
    </>
  );
}

export function BlockTemplateDetailPage() {
  const templateId = routeId(useParams().blockTemplateId);
  const template = useQuery({
    queryKey: infraKeys.template(templateId),
    queryFn: () => getBlockTemplate(templateId),
    enabled: templateId > 0,
  });
  if (!templateId)
    return <RouteError error={new Error('Invalid resource template ID.')} />;
  if (template.isPending)
    return <RouteLoading label="Loading resource template…" />;
  if (template.error)
    return (
      <RouteError
        error={template.error}
        onRetry={() => void template.refetch()}
      />
    );
  return template.data ? (
    <BlockTemplateDetailLoaded
      key={template.data.updated_at}
      template={template.data}
    />
  ) : null;
}
