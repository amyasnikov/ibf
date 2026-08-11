import { useState, type FormEvent } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Pencil, Play, Plus, RefreshCw, Trash2 } from 'lucide-react';
import { useNavigate, useSearchParams } from 'react-router-dom';

import { ApiRequestError } from '../../api/client';
import type {
  Block,
  BlockCreate,
  BlockListItem,
  BlockUpdate,
  Tenant,
} from '../../api/types';
import { ApiErrorBanner } from '../../components/api-error-banner';
import { DeletePreviewDialog } from '../../components/delete-preview-dialog';
import { EntityRefLink } from '../../components/entity-link';
import {
  ENTITY_PICKER_PAGE_SIZE,
  EntityPicker,
  toEntityPage,
} from '../../components/entity-picker';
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
  getBlock,
  getTemplate,
  listBlocks,
  listProviderOptions,
  listTemplateOptions,
  templateKeys,
  tenantKeys,
  updateBlock,
} from './api';
import { ApplyConfirmDialog } from './apply-confirm-dialog';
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

type RelationPickerProps = {
  currentBlockId?: number;
  disabled: boolean;
  field: FormField;
  id: string;
  infraId: number;
  onChange: (value: unknown) => void;
  tenantId: number;
  value: unknown;
};

async function loadRelationOptions(
  props: RelationPickerProps,
  query: string,
  page: number,
  signal: AbortSignal,
) {
  const params = {
    page,
    size: ENTITY_PICKER_PAGE_SIZE,
    q: query,
    sort: 'name',
  };
  if (props.field.type === 'provider') {
    const result = await listProviderOptions(
      props.infraId,
      { ...params, providerType: props.field.provider_type },
      signal,
    );
    return toEntityPage(result, (provider) => ({
      value: provider.id!,
      label: provider.name ?? '',
    }));
  }
  const result = await listBlocks(
    props.tenantId,
    { ...params, blockTemplate: props.field.block_template },
    signal,
  );
  return {
    lastPage: result.last_page !== false,
    options: (result.items ?? [])
      .filter((block) => block.id !== props.currentBlockId)
      .map((block) => ({ value: block.id!, label: block.name ?? '' })),
  };
}

function RelationPicker(props: RelationPickerProps) {
  const { disabled, field, id, infraId, onChange, tenantId, value } = props;
  const selected =
    typeof value === 'number' ? value : Number(value) || undefined;
  const providerType =
    field.type === 'provider' ? field.provider_type : undefined;
  const blockTemplate =
    field.type === 'block' ? field.block_template : undefined;
  const label = field.type === 'provider' ? 'Provider' : 'Resource Block';

  return (
    <EntityPicker
      aria-label={label}
      disabled={disabled || (!providerType && !blockTemplate)}
      id={id}
      loadOptions={(query, page, signal) =>
        loadRelationOptions(props, query, page, signal)
      }
      onValueChange={onChange}
      placeholder={`Select ${label.toLowerCase()}`}
      queryKey={[
        field.type === 'provider' ? 'providers' : 'blocks',
        field.type === 'provider' ? infraId : tenantId,
        providerType ?? blockTemplate ?? 0,
      ]}
      required={field.mode === 'required'}
      selectedOption={
        selected
          ? { value: selected, label: `${label} #${selected}` }
          : undefined
      }
      value={selected}
    />
  );
}

function FieldControl({
  currentBlockId,
  disabled,
  field,
  id,
  infraId,
  onChange,
  tenantId,
  value,
}: {
  currentBlockId?: number;
  disabled: boolean;
  field: FormField;
  id: string;
  infraId: number;
  onChange: (value: unknown) => void;
  tenantId: number;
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
  return (
    <RelationPicker
      currentBlockId={currentBlockId}
      disabled={disabled}
      field={field}
      id={id}
      infraId={infraId}
      onChange={onChange}
      tenantId={tenantId}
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
  canEdit = true,
  infraId,
  initialReadOnly = false,
  onClose,
  tenantId,
}: {
  block?: Block;
  canEdit?: boolean;
  infraId: number;
  initialReadOnly?: boolean;
  onClose: () => void;
  tenantId: number;
}) {
  const queryClient = useQueryClient();
  const [readOnly, setReadOnly] = useState(initialReadOnly);
  const [templateId, setTemplateId] = useState<number | undefined>(
    block?.block_template?.id,
  );
  const [name, setName] = useState(block?.name ?? '');
  const [values, setValues] = useState<Record<string, unknown>>(
    block?.values ?? {},
  );
  const effectiveTemplateId = templateId;
  const template = useQuery({
    queryKey: templateKeys.detail(effectiveTemplateId ?? 0),
    queryFn: () => getTemplate(effectiveTemplateId!),
    enabled: effectiveTemplateId !== undefined,
  });
  const fields = formFields(template.data?.form_fields);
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
      if (block?.id) {
        await queryClient.invalidateQueries({
          queryKey: tenantKeys.block(block.id),
        });
      }
      onClose();
    },
  });
  const fieldsDisabled = readOnly || save.isPending;

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (readOnly || !dirty) return;
    save.mutate();
  }

  return (
    <Modal
      description="Fields are generated from the selected Resource Template."
      onClose={onClose}
      open
      title={
        readOnly
          ? block?.name || 'Resource Block'
          : block
            ? 'Edit Resource Block'
            : 'Add Resource Block'
      }
    >
      <form onSubmit={submit}>
        <div className="max-h-[70vh] space-y-4 overflow-y-auto p-5">
          {save.error ? <ApiErrorBanner error={save.error} /> : null}
          {template.error ? <ApiErrorBanner error={template.error} /> : null}
          <label>
            <span className="icn-label">Name</span>
            <input
              className="icn-input"
              disabled={fieldsDisabled}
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
          <label htmlFor="block-template-picker">
            <span className="icn-label">Resource Template</span>
            <EntityPicker
              disabled={block !== undefined || fieldsDisabled}
              id="block-template-picker"
              loadOptions={async (query, page, signal) =>
                toEntityPage(
                  await listTemplateOptions(
                    infraId,
                    {
                      page,
                      size: ENTITY_PICKER_PAGE_SIZE,
                      q: query,
                      sort: 'name',
                    },
                    signal,
                  ),
                  (item) => ({ value: item.id!, label: item.name ?? '' }),
                )
              }
              onValueChange={(next) => {
                setTemplateId(next);
                setValues({});
              }}
              placeholder="Select a template"
              queryKey={['infras', infraId, 'block-templates', 'block-form']}
              required
              selectedOption={
                block?.block_template?.id
                  ? {
                      value: block.block_template.id,
                      label: block.block_template.name ?? '',
                    }
                  : undefined
              }
              value={effectiveTemplateId}
            />
          </label>
          {template.isPending && effectiveTemplateId ? (
            <p className="text-sm text-slate-600" role="status">
              Loading generated fields…
            </p>
          ) : null}
          {fields.map((field) => {
            const hidden = field.mode === 'hidden';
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
                    currentBlockId={block?.id}
                    disabled={hidden || fieldsDisabled}
                    field={field}
                    id={fieldId}
                    infraId={infraId}
                    onChange={(next) =>
                      setValues((current) => ({
                        ...current,
                        [field.name]: next,
                      }))
                    }
                    tenantId={tenantId}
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
          {readOnly ? (
            <>
              <button
                className="icn-button-secondary"
                onClick={onClose}
                type="button"
              >
                Close
              </button>
              {canEdit && block ? (
                <button
                  className="icn-button-primary"
                  onClick={() => setReadOnly(false)}
                  type="button"
                >
                  <Pencil aria-hidden="true" className="size-4" />
                  Edit
                </button>
              ) : null}
            </>
          ) : (
            <>
              <button
                className="icn-button-secondary"
                disabled={save.isPending}
                onClick={() => {
                  if (initialReadOnly && block) setReadOnly(true);
                  else onClose();
                }}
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
                  !dirty
                }
                type="submit"
              >
                {save.isPending ? 'Saving…' : 'Save Resource Block'}
              </button>
            </>
          )}
        </footer>
      </form>
    </Modal>
  );
}

function BlockDetailDialog({
  blockId,
  canEdit,
  infraId,
  initialReadOnly = true,
  onClose,
  tenantId,
}: {
  blockId: number;
  canEdit: boolean;
  infraId: number;
  initialReadOnly?: boolean;
  onClose: () => void;
  tenantId: number;
}) {
  const block = useQuery({
    queryKey: tenantKeys.block(blockId),
    queryFn: () => getBlock(blockId),
    retry: false,
  });

  if (block.isPending) {
    return (
      <Modal
        description="Fields are generated from the selected Resource Template."
        onClose={onClose}
        open
        title="Resource Block"
      >
        <p className="p-5 text-sm text-slate-600" role="status">
          Loading Resource Block…
        </p>
      </Modal>
    );
  }

  if (block.error) {
    return (
      <Modal
        description="Fields are generated from the selected Resource Template."
        onClose={onClose}
        open
        title="Resource Block"
      >
        <div className="p-5">
          <ApiErrorBanner
            error={block.error}
            onRetry={() => void block.refetch()}
          />
        </div>
      </Modal>
    );
  }

  return (
    <BlockFormDialog
      block={block.data}
      canEdit={canEdit}
      infraId={infraId}
      initialReadOnly={initialReadOnly}
      onClose={onClose}
      tenantId={tenantId}
    />
  );
}

type LocalBlockDialog = { type: 'create' } | { type: 'edit'; blockId: number };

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
  const [selected, setSelected] = useState<Map<number, string>>(new Map());
  const [confirmApply, setConfirmApply] = useState(false);
  const [localDialog, setLocalDialog] = useState<LocalBlockDialog | null>(null);
  const [deleting, setDeleting] = useState<BlockListItem>();
  const tenantId = tenant.id!;
  const page = positiveInteger(searchParams.get('page')) ?? 1;
  const size = positiveInteger(searchParams.get('size')) ?? 50;
  const q = searchParams.get('q') ?? '';
  const sort = searchParams.get('sort') ?? 'name';
  const detailBlockId = positiveInteger(searchParams.get('block'));
  const params = { page, size, q, sort };
  const blocks = useQuery({
    queryKey: tenantKeys.blocks(tenantId, params),
    queryFn: () => listBlocks(tenantId, params),
    retry: false,
  });
  const permitted = canOperate(role);
  const selectedBlocks = [...selected.entries()].map(([id, name]) => ({
    id,
    name,
  }));
  const selectedIds = selectedBlocks.map((block) => block.id);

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

  function closeBlockDialog() {
    setLocalDialog(null);
    if (detailBlockId !== undefined) updateParams({ block: undefined });
  }

  function openBlockDetail(blockId: number) {
    setLocalDialog(null);
    updateParams({ block: blockId });
  }

  function openBlockEdit(block: BlockListItem) {
    if (!block.id) return;
    setLocalDialog({ type: 'edit', blockId: block.id });
    if (detailBlockId !== undefined) updateParams({ block: undefined });
  }

  async function run(kind: TenantJobKind) {
    try {
      await job.start(kind, selectedIds.length > 0 ? selectedIds : undefined);
      setConfirmApply(false);
      navigate(`/tenants/${tenantId}/diff`);
    } catch {
      // TenantJobNotice renders the mutation error.
    }
  }

  const columns: TableColumn<BlockListItem>[] = [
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
              const next = new Map(current);
              if (event.target.checked) {
                next.set(
                  block.id!,
                  block.name || `Resource Block #${block.id}`,
                );
              } else {
                next.delete(block.id!);
              }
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
        <button
          className="icn-link text-left font-medium"
          onClick={() => block.id && openBlockDetail(block.id)}
          type="button"
        >
          {block.name}
        </button>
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
      render: (block) => (
        <EntityRefLink entity="block_template" item={block.block_template} />
      ),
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
            onClick={() => openBlockEdit(block)}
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
              {job.isActive && job.job?.workflow === 'calc_diff'
                ? 'Calculating…'
                : selectedIds.length
                  ? `Diff selected (${selectedIds.length})`
                  : 'Calculate diff'}
            </button>
            <button
              className="icn-button-primary"
              disabled={!permitted || job.isActive}
              onClick={() => setConfirmApply(true)}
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
              {job.isActive && job.job?.workflow === 'apply'
                ? 'Applying…'
                : selectedIds.length
                  ? `Apply selected (${selectedIds.length})`
                  : 'Apply'}
            </button>
            <button
              className="icn-button-primary"
              disabled={!permitted || job.isActive}
              onClick={() => {
                if (detailBlockId !== undefined)
                  updateParams({ block: undefined });
                setLocalDialog({ type: 'create' });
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
      {localDialog?.type === 'create' ? (
        <BlockFormDialog
          infraId={infraId}
          onClose={closeBlockDialog}
          tenantId={tenantId}
        />
      ) : null}
      {localDialog?.type === 'edit' ? (
        <BlockDetailDialog
          blockId={localDialog.blockId}
          canEdit={permitted && !job.isActive}
          infraId={infraId}
          initialReadOnly={false}
          onClose={closeBlockDialog}
          tenantId={tenantId}
        />
      ) : null}
      {detailBlockId !== undefined && localDialog === null ? (
        <BlockDetailDialog
          blockId={detailBlockId}
          canEdit={permitted && !job.isActive}
          infraId={infraId}
          onClose={closeBlockDialog}
          tenantId={tenantId}
        />
      ) : null}
      {deleting?.id ? (
        <DeletePreviewDialog
          invalidate={[tenantKeys.all]}
          onClose={() => setDeleting(undefined)}
          onDeleted={() => {
            setSelected((current) => {
              const next = new Map(current);
              next.delete(deleting.id!);
              return next;
            });
          }}
          open
          path={`/blocks/${deleting.id}`}
        />
      ) : null}
      {confirmApply ? (
        <ApplyConfirmDialog
          onClose={() => setConfirmApply(false)}
          onConfirm={() => void run('apply')}
          open
          pending={job.isActive}
          selectedBlocks={selectedBlocks}
          tenantId={tenantId}
          totalBlocks={blocks.data?.total}
        />
      ) : null}
    </>
  );
}
