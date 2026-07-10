import { useState, type FormEvent } from 'react';
import {
  useMutation,
  useQueries,
  useQuery,
  useQueryClient,
} from '@tanstack/react-query';
import { Pencil, Play, Plus, RefreshCw, Trash2 } from 'lucide-react';
import { useNavigate, useSearchParams } from 'react-router-dom';

import { ApiRequestError } from '../../api/client';
import type { Block, BlockCreate, BlockUpdate, Tenant } from '../../api/types';
import { ApiErrorBanner } from '../../components/api-error-banner';
import { DeletePreviewDialog } from '../../components/delete-preview-dialog';
import { Modal } from '../../components/modal';
import { Panel } from '../../components/page';
import {
  Pagination,
  SearchForm,
  ServerTable,
  type TableColumn,
} from '../../components/server-table';
import { StatusBadge } from '../../components/status-badge';
import {
  createBlock,
  getTemplate,
  listAllBlocks,
  listAllProviders,
  listAllTemplates,
  listBlocks,
  providerKeys,
  templateKeys,
  tenantKeys,
  updateBlock,
} from './api';
import type { TenantJobController, TenantJobKind } from './job-controller';
import {
  blockStatusTone,
  blockFieldValue,
  blockValuesFor,
  canOperate,
  formFields,
  positiveInteger,
  sameBlockValues,
  type FormField,
  type TenantRole,
} from './model';

type RelationOption = { id?: number; name?: string };

function SearchableSelect({
  disabled,
  id,
  label,
  onChange,
  options,
  required,
  value,
}: {
  disabled: boolean;
  id: string;
  label: string;
  onChange: (value: number | undefined) => void;
  options: RelationOption[];
  required: boolean;
  value: unknown;
}) {
  const [search, setSearch] = useState('');
  const selected =
    typeof value === 'number' ? value : Number(value) || undefined;
  const visible = options.filter(
    (option) =>
      option.id === selected ||
      (option.name ?? '').toLowerCase().includes(search.toLowerCase()),
  );

  return (
    <div className="space-y-2">
      <input
        aria-label={`Search ${label}`}
        className="icn-input"
        disabled={disabled}
        onChange={(event) => setSearch(event.target.value)}
        placeholder={`Search ${label.toLowerCase()}…`}
        type="search"
        value={search}
      />
      <select
        aria-label={label}
        className="icn-input"
        disabled={disabled}
        id={id}
        onChange={(event) =>
          onChange(event.target.value ? Number(event.target.value) : undefined)
        }
        required={required}
        value={selected ?? ''}
      >
        <option value="">Select {label.toLowerCase()}</option>
        {visible.map((option) => (
          <option key={option.id} value={option.id}>
            {option.name ?? `#${option.id}`}
          </option>
        ))}
      </select>
    </div>
  );
}

function ProviderControl({
  disabled,
  field,
  id,
  onChange,
  providers,
  value,
}: {
  disabled: boolean;
  field: FormField;
  id: string;
  onChange: (value: unknown) => void;
  providers: {
    data?: RelationOption[];
    error?: unknown;
    isPending: boolean;
  };
  value: unknown;
}) {
  return (
    <>
      <SearchableSelect
        disabled={disabled || providers.isPending || Boolean(providers.error)}
        id={id}
        label="Provider"
        onChange={onChange}
        options={providers.data ?? []}
        required={field.mode === 'required'}
        value={value}
      />
      {providers.error ? (
        <p className="mt-1 text-sm text-red-700" role="alert">
          Could not load providers.
        </p>
      ) : null}
    </>
  );
}

function FieldControl({
  allBlocks,
  currentBlockId,
  disabled,
  field,
  id,
  onChange,
  providerState,
  value,
}: {
  allBlocks: Block[];
  currentBlockId?: number;
  disabled: boolean;
  field: FormField;
  id: string;
  onChange: (value: unknown) => void;
  providerState?: {
    data?: RelationOption[];
    error?: unknown;
    isPending: boolean;
  };
  value: unknown;
}) {
  const required = field.mode === 'required';
  if (field.type === 'string') {
    return field.choices?.length ? (
      <select
        className="icn-input"
        disabled={disabled}
        id={id}
        onChange={(event) => onChange(event.target.value)}
        required={required}
        value={typeof value === 'string' ? value : ''}
      >
        <option value="">Select a value</option>
        {field.choices.map((choice) => (
          <option key={choice} value={choice}>
            {choice}
          </option>
        ))}
      </select>
    ) : (
      <input
        className="icn-input"
        disabled={disabled}
        id={id}
        onChange={(event) => onChange(event.target.value || undefined)}
        required={required}
        type="text"
        value={typeof value === 'string' ? value : ''}
      />
    );
  }
  if (field.type === 'number') {
    return (
      <input
        className="icn-input"
        disabled={disabled}
        id={id}
        max={field.max}
        min={field.min}
        onChange={(event) =>
          onChange(
            event.target.value === '' ? undefined : Number(event.target.value),
          )
        }
        required={required}
        step="any"
        type="number"
        value={typeof value === 'number' ? value : ''}
      />
    );
  }
  if (field.type === 'boolean') {
    return (
      <label className="inline-flex items-center gap-2 text-sm text-slate-700">
        <input
          aria-label={field.verbose_name || field.name}
          checked={value === true}
          className="size-4 rounded border-slate-300"
          disabled={disabled}
          id={id}
          onChange={(event) => onChange(event.target.checked)}
          type="checkbox"
        />
        Enabled
      </label>
    );
  }
  if (field.type === 'provider') {
    return (
      <ProviderControl
        disabled={disabled}
        field={field}
        id={id}
        onChange={onChange}
        providers={providerState ?? { data: [], isPending: false }}
        value={value}
      />
    );
  }
  const candidates = allBlocks.filter(
    (block) =>
      block.id !== currentBlockId &&
      block.block_template?.id === field.block_template,
  );
  return (
    <SearchableSelect
      disabled={disabled}
      id={id}
      label="Resource Block"
      onChange={onChange}
      options={candidates}
      required={required}
      value={value}
    />
  );
}

function validationMessage(
  error: unknown,
  fieldName: string,
): string | undefined {
  if (!(error instanceof ApiRequestError) || error.category !== 'validation') {
    return undefined;
  }
  if (typeof error.extra !== 'object' || error.extra === null) return undefined;
  const fieldErrors = (error.extra as { field_errors?: unknown[] })
    .field_errors;
  if (!Array.isArray(fieldErrors)) return undefined;
  for (const item of fieldErrors) {
    if (typeof item !== 'object' || item === null) continue;
    const current = item as {
      error_message?: string;
      field_name?: string;
      schema_errors?: { message?: string; path?: string }[];
    };
    if (current.field_name === fieldName) return current.error_message;
    if (current.field_name !== 'values') continue;
    const match = current.schema_errors?.find(
      (schemaError) =>
        schemaError.path === `$.${fieldName}` ||
        schemaError.path === `$["${fieldName}"]`,
    );
    if (match?.message) return match.message;
  }
  return undefined;
}

function BlockFormDialog({
  block,
  infraId,
  onClose,
  tenantId,
}: {
  block?: Block;
  infraId: number;
  onClose: () => void;
  tenantId: number;
}) {
  const queryClient = useQueryClient();
  const [templateId, setTemplateId] = useState<number | undefined>(
    block?.block_template?.id,
  );
  const [name, setName] = useState(block?.name ?? '');
  const [values, setValues] = useState<Record<string, unknown>>(
    block?.values ?? {},
  );
  const templates = useQuery({
    queryKey: templateKeys.list(infraId),
    queryFn: () => listAllTemplates(infraId),
  });
  const effectiveTemplateId =
    templateId ?? (block ? block.block_template?.id : templates.data?.[0]?.id);
  const template = useQuery({
    queryKey: templateKeys.detail(effectiveTemplateId ?? 0),
    queryFn: () => getTemplate(effectiveTemplateId!),
    enabled: effectiveTemplateId !== undefined,
  });
  const fields = formFields(template.data?.form_fields);
  const providerFields = fields.filter((field) => field.type === 'provider');
  const providerQueries = useQueries({
    queries: providerFields.map((field) => ({
      queryKey: providerKeys.list(infraId, field.provider_type),
      queryFn: () => listAllProviders(infraId, field.provider_type),
      enabled: field.provider_type !== undefined,
    })),
  });
  const providerStates = new Map(
    providerFields.map((field, index) => [field.name, providerQueries[index]]),
  );
  const providerError = providerQueries.find((query) => query.error)?.error;
  const providerPending = providerQueries.some((query) => query.isPending);
  const relatedBlocks = useQuery({
    queryKey: tenantKeys.blocks(tenantId),
    queryFn: () => listAllBlocks(tenantId),
    enabled: fields.some((field) => field.type === 'block'),
  });
  const nextValues = blockValuesFor(fields, values);
  const dirty =
    !block ||
    name !== (block.name ?? '') ||
    !sameBlockValues(nextValues, block.values ?? {});
  const save = useMutation({
    mutationFn: () => {
      if (!effectiveTemplateId) throw new Error('Select a Resource Template.');
      if (block?.id) {
        const body: BlockUpdate = {};
        if (name !== (block.name ?? '')) body.name = name;
        if (!sameBlockValues(nextValues, block.values ?? {})) {
          body.values = nextValues;
        }
        return updateBlock(block.id, body);
      }
      const body: BlockCreate = {
        name,
        block_template: effectiveTemplateId,
        values: nextValues,
      };
      return createBlock(tenantId, body);
    },
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: tenantKeys.all });
      onClose();
    },
  });

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!dirty) return;
    save.mutate();
  }

  return (
    <Modal
      description="Fields are generated from the selected Resource Template."
      onClose={onClose}
      open
      title={block ? 'Edit Resource Block' : 'Add Resource Block'}
    >
      <form onSubmit={submit}>
        <div className="max-h-[70vh] space-y-4 overflow-y-auto p-5">
          {save.error ? <ApiErrorBanner error={save.error} /> : null}
          {templates.error ? <ApiErrorBanner error={templates.error} /> : null}
          {template.error ? <ApiErrorBanner error={template.error} /> : null}
          {relatedBlocks.error ? (
            <ApiErrorBanner error={relatedBlocks.error} />
          ) : null}
          {providerError ? <ApiErrorBanner error={providerError} /> : null}
          <label>
            <span className="icn-label">Name</span>
            <input
              className="icn-input"
              disabled={save.isPending}
              onChange={(event) => setName(event.target.value)}
              required
              value={name}
            />
            {validationMessage(save.error, 'name') ? (
              <span className="mt-1 block text-sm text-red-700">
                {validationMessage(save.error, 'name')}
              </span>
            ) : null}
          </label>
          <label>
            <span className="icn-label">Resource Template</span>
            <select
              className="icn-input"
              disabled={
                block !== undefined || templates.isPending || save.isPending
              }
              onChange={(event) => setTemplateId(Number(event.target.value))}
              required
              value={effectiveTemplateId ?? ''}
            >
              <option value="">Select a template</option>
              {(templates.data ?? []).map((item) => (
                <option key={item.id} value={item.id}>
                  {item.name}
                </option>
              ))}
            </select>
          </label>
          {template.isPending && effectiveTemplateId ? (
            <p className="text-sm text-slate-600" role="status">
              Loading generated fields…
            </p>
          ) : null}
          {fields.map((field) => {
            const hidden = field.mode === 'hidden';
            const relationUnavailable =
              field.type === 'block' &&
              (relatedBlocks.isPending || Boolean(relatedBlocks.error));
            const value = blockFieldValue(field, values);
            const message = validationMessage(save.error, field.name);
            const fieldId = `block-field-${field.name}`;
            return (
              <div key={field.name}>
                <label className="icn-label" htmlFor={fieldId}>
                  {field.verbose_name || field.name}
                  {field.mode === 'required' ? ' *' : ''}
                  {hidden ? ' (locked)' : ''}
                </label>
                <div>
                  <FieldControl
                    allBlocks={relatedBlocks.data ?? []}
                    currentBlockId={block?.id}
                    disabled={hidden || relationUnavailable || save.isPending}
                    field={field}
                    id={fieldId}
                    onChange={(next) =>
                      setValues((current) => ({
                        ...current,
                        [field.name]: next,
                      }))
                    }
                    providerState={providerStates.get(field.name)}
                    value={value}
                  />
                </div>
                {field.description ? (
                  <p className="mt-1 text-xs text-slate-500">
                    {field.description}
                  </p>
                ) : null}
                {message ? (
                  <p className="mt-1 text-sm text-red-700" role="alert">
                    {message}
                  </p>
                ) : null}
              </div>
            );
          })}
          {template.data && fields.length === 0 ? (
            <p className="rounded-md bg-slate-50 p-3 text-sm text-slate-600">
              This template has no configurable fields.
            </p>
          ) : null}
        </div>
        <footer className="flex justify-end gap-2 border-t border-slate-200 px-5 py-4">
          <button
            className="icn-button-secondary"
            disabled={save.isPending}
            onClick={onClose}
            type="button"
          >
            Cancel
          </button>
          <button
            className="icn-button-primary"
            disabled={
              save.isPending ||
              !effectiveTemplateId ||
              template.isPending ||
              !dirty ||
              (fields.some((field) => field.type === 'block') &&
                (relatedBlocks.isPending || Boolean(relatedBlocks.error))) ||
              providerPending ||
              Boolean(providerError)
            }
            type="submit"
          >
            {save.isPending ? 'Saving…' : 'Save Resource Block'}
          </button>
        </footer>
      </form>
    </Modal>
  );
}

export function TenantBlocksPanel({
  infraId,
  job,
  role,
  tenant,
}: {
  infraId: number;
  job: TenantJobController;
  role: TenantRole;
  tenant: Tenant;
}) {
  const navigate = useNavigate();
  const [searchParams, setSearchParams] = useSearchParams();
  const [selected, setSelected] = useState<Set<number>>(new Set());
  const [formOpen, setFormOpen] = useState(false);
  const [editing, setEditing] = useState<Block>();
  const [deleting, setDeleting] = useState<Block>();
  const tenantId = tenant.id!;
  const page = positiveInteger(searchParams.get('page')) ?? 1;
  const size = positiveInteger(searchParams.get('size')) ?? 50;
  const q = searchParams.get('q') ?? '';
  const sort = searchParams.get('sort') ?? 'name';
  const params = { page, size, q, sort };
  const blocks = useQuery({
    queryKey: tenantKeys.blocks(tenantId, params),
    queryFn: () => listBlocks(tenantId, params),
    retry: false,
  });
  const permitted = canOperate(role);
  const selectedIds = [...selected];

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

  async function run(kind: TenantJobKind) {
    try {
      await job.start(kind, selectedIds.length > 0 ? selectedIds : undefined);
      navigate(`/tenants/${tenantId}/diff`);
    } catch {
      // TenantJobNotice renders the mutation error.
    }
  }

  const columns: TableColumn<Block>[] = [
    {
      key: 'select',
      label: 'Select',
      render: (block) => (
        <input
          aria-label={`Select ${block.name ?? `Resource Block #${block.id}`}`}
          checked={block.id !== undefined && selected.has(block.id)}
          className="size-4 rounded border-slate-300"
          disabled={!permitted || block.id === undefined}
          onChange={(event) => {
            if (!block.id) return;
            setSelected((current) => {
              const next = new Set(current);
              if (event.target.checked) next.add(block.id!);
              else next.delete(block.id!);
              return next;
            });
          }}
          type="checkbox"
        />
      ),
    },
    {
      key: 'name',
      label: 'Name',
      sortKey: 'name',
      render: (block) => (
        <span className="font-medium text-slate-950">{block.name}</span>
      ),
    },
    {
      key: 'status',
      label: 'Status',
      render: (block) => (
        <StatusBadge tone={blockStatusTone(block.status)}>
          {block.status ?? 'new'}
        </StatusBadge>
      ),
    },
    {
      key: 'template',
      label: 'Resource Template',
      render: (block) =>
        block.block_template?.name ?? `#${block.block_template?.id ?? '—'}`,
    },
    {
      key: 'validation',
      label: 'Validation',
      render: (block) =>
        block.requires_validation ? (
          <StatusBadge tone="warning">Required</StatusBadge>
        ) : (
          <StatusBadge tone="success">Ready</StatusBadge>
        ),
    },
    {
      key: 'actions',
      label: 'Actions',
      className: 'text-right',
      render: (block) => (
        <div className="flex justify-end gap-2">
          <button
            aria-label={`Edit ${block.name}`}
            className="icn-button-secondary"
            disabled={!permitted || job.isActive}
            onClick={() => {
              setEditing(block);
              setFormOpen(true);
            }}
            title={
              permitted
                ? job.isActive
                  ? 'A tenant job is running'
                  : 'Edit Resource Block'
                : 'Your role cannot edit Resource Blocks'
            }
            type="button"
          >
            <Pencil aria-hidden="true" className="size-4" />
          </button>
          <button
            aria-label={`Delete ${block.name}`}
            className="icn-button-secondary text-red-700"
            disabled={!permitted || job.isActive}
            onClick={() => setDeleting(block)}
            title={
              permitted
                ? job.isActive
                  ? 'A tenant job is running'
                  : 'Delete Resource Block'
                : 'Your role cannot delete Resource Blocks'
            }
            type="button"
          >
            <Trash2 aria-hidden="true" className="size-4" />
          </button>
        </div>
      ),
    },
  ];

  return (
    <>
      <Panel
        actions={
          <div className="flex flex-wrap gap-2">
            <button
              className="icn-button-secondary"
              disabled={!permitted || job.isActive}
              onClick={() => void run('calcdiff')}
              title={
                permitted
                  ? selectedIds.length
                    ? 'Calculate diff for selected Resource Blocks'
                    : 'Calculate diff for all Resource Blocks'
                  : 'Your role cannot calculate diffs'
              }
              type="button"
            >
              <RefreshCw aria-hidden="true" className="size-4" />
              {selectedIds.length
                ? `Diff selected (${selectedIds.length})`
                : 'Calculate diff'}
            </button>
            <button
              className="icn-button-secondary"
              disabled={!permitted || job.isActive}
              onClick={() => void run('apply')}
              title={
                permitted
                  ? selectedIds.length
                    ? 'Apply selected Resource Blocks'
                    : 'Apply all Resource Blocks'
                  : 'Your role cannot apply changes'
              }
              type="button"
            >
              <Play aria-hidden="true" className="size-4" />
              {selectedIds.length
                ? `Apply selected (${selectedIds.length})`
                : 'Apply'}
            </button>
            <button
              className="icn-button-primary"
              disabled={!permitted || job.isActive}
              onClick={() => {
                setEditing(undefined);
                setFormOpen(true);
              }}
              title={
                permitted
                  ? 'Add Resource Block'
                  : 'Your role cannot add Resource Blocks'
              }
              type="button"
            >
              <Plus aria-hidden="true" className="size-4" />
              Add Resource Block
            </button>
          </div>
        }
        description="With no selection, Calculate diff and Apply target every Resource Block."
        title="Resource Blocks"
      >
        <SearchForm
          onSearch={(value) => updateParams({ q: value, page: 1 })}
          placeholder="Search Resource Blocks"
          value={q}
        >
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
        {blocks.isPending ? (
          <p className="p-5 text-sm text-slate-600" role="status">
            Loading Resource Blocks…
          </p>
        ) : null}
        {blocks.error ? (
          <div className="p-5">
            <ApiErrorBanner
              error={blocks.error}
              onRetry={() => void blocks.refetch()}
            />
          </div>
        ) : null}
        {blocks.data ? (
          <>
            <ServerTable
              columns={columns}
              emptyDescription="Add a Resource Block to begin configuring this tenant."
              emptyTitle="No Resource Blocks"
              items={blocks.data.items ?? []}
              onSort={(value) => updateParams({ sort: value, page: 1 })}
              rowKey={(block) => block.id ?? block.name ?? 'block'}
              sort={sort}
            />
            <Pagination
              lastPage={blocks.data.last_page ?? true}
              onPage={(value) => updateParams({ page: value })}
              page={page}
              total={blocks.data.total}
            />
          </>
        ) : null}
      </Panel>
      {formOpen ? (
        <BlockFormDialog
          block={editing}
          infraId={infraId}
          onClose={() => {
            setFormOpen(false);
            setEditing(undefined);
          }}
          tenantId={tenantId}
        />
      ) : null}
      {deleting?.id ? (
        <DeletePreviewDialog
          invalidate={[tenantKeys.all]}
          onClose={() => setDeleting(undefined)}
          onDeleted={() => {
            setSelected((current) => {
              const next = new Set(current);
              next.delete(deleting.id!);
              return next;
            });
          }}
          open
          path={`/blocks/${deleting.id}`}
        />
      ) : null}
    </>
  );
}
