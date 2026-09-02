import { useState, type FormEvent } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Eye, EyeOff, Pencil, Plus, Trash2 } from 'lucide-react';
import { useSearchParams } from 'react-router-dom';

import { ApiRequestError } from '../../api/client';
import type {
  Block,
  BlockCreate,
  BlockBrief,
  BlockUpdate,
  Scope,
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
  scopeKeys,
  updateBlock,
} from './api';
import { DiffApplyButton } from './diff-apply-dialog';
import type { ScopeJobController } from './job-controller';
import {
  blockStatusTone,
  blockFieldValue,
  blockValuesFor,
  canOperate,
  formFields,
  positiveInteger,
  sameBlockValues,
  type FormField,
  type ScopeRole,
} from './model';

type RelationPickerProps = {
  currentBlockId?: number;
  disabled: boolean;
  field: FormField;
  id: string;
  infraId: number;
  onChange: (value: unknown) => void;
  required: boolean;
  scopeId: number;
  value: unknown;
};

function RequiredMark() {
  return <span className="text-red-600"> *</span>;
}

function secretPath(name: string) {
  return `/${name.replaceAll('~', '~0').replaceAll('/', '~1')}`;
}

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
    props.scopeId,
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
  const { disabled, field, id, infraId, onChange, required, scopeId, value } =
    props;
  const selected =
    typeof value === 'number' ? value : Number(value) || undefined;
  const providerType =
    field.type === 'provider' ? field.provider_type : undefined;
  const blockTemplate =
    field.type === 'block' ? field.block_template : undefined;
  const label = field.type === 'provider' ? 'Provider' : 'Block';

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
        field.type === 'provider' ? infraId : scopeId,
        providerType ?? blockTemplate ?? 0,
      ]}
      required={required}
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
  scopeId,
  secretEdit,
  secretDefined,
  value,
}: {
  currentBlockId?: number;
  disabled: boolean;
  field: FormField;
  id: string;
  infraId: number;
  onChange: (value: unknown) => void;
  scopeId: number;
  secretEdit: boolean;
  secretDefined: boolean;
  value: unknown;
}) {
  const [showSecret, setShowSecret] = useState(false);
  const required = field.mode === 'required' && !secretEdit;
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
    ) : field.secret ? (
      <div className="relative">
        <input
          autoComplete="new-password"
          className="icn-input pr-11"
          disabled={disabled}
          id={id}
          onChange={(event) => {
            if (!event.target.value) setShowSecret(false);
            onChange(event.target.value || undefined);
          }}
          placeholder={
            secretEdit
              ? secretDefined
                ? 'Enter a new value to overwrite; leave blank to keep existing'
                : 'Enter a value'
              : undefined
          }
          required={required}
          type={showSecret ? 'text' : 'password'}
          value={typeof value === 'string' ? value : ''}
        />
        <button
          aria-label={showSecret ? 'Hide secret value' : 'Reveal secret value'}
          className="absolute inset-y-0 right-0 flex w-11 items-center justify-center text-slate-500 hover:text-slate-800 disabled:cursor-not-allowed disabled:opacity-50"
          disabled={disabled}
          onClick={() => setShowSecret((current) => !current)}
          type="button"
        >
          {showSecret ? (
            <EyeOff aria-hidden="true" className="size-4" />
          ) : (
            <Eye aria-hidden="true" className="size-4" />
          )}
        </button>
      </div>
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
      required={required}
      scopeId={scopeId}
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
  scopeId,
}: {
  block?: Block;
  canEdit?: boolean;
  infraId: number;
  initialReadOnly?: boolean;
  onClose: () => void;
  scopeId: number;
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
  const nextValues = blockValuesFor(fields, values, block !== undefined);
  const dirty =
    !block ||
    name !== (block.name ?? '') ||
    !sameBlockValues(nextValues, block.values ?? {});
  const save = useMutation({
    mutationFn: () => {
      if (!effectiveTemplateId) throw new Error('Select a Block Template.');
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
      return createBlock(scopeId, body);
    },
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: scopeKeys.all });
      if (block?.id) {
        await queryClient.invalidateQueries({
          queryKey: scopeKeys.block(block.id),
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
      description="Fields are generated from the selected Block Template."
      onClose={onClose}
      open
      title={
        readOnly ? block?.name || 'Block' : block ? 'Edit Block' : 'Add Block'
      }
    >
      <form onSubmit={submit}>
        <div className="max-h-[70vh] space-y-4 overflow-y-auto p-5">
          {save.error ? <ApiErrorBanner error={save.error} /> : null}
          {template.error ? <ApiErrorBanner error={template.error} /> : null}
          <label>
            <span className="icn-label">
              Name
              <RequiredMark />
            </span>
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
            <span className="icn-label">
              Block Template
              <RequiredMark />
            </span>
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
            const internal = field.mode === 'internal';
            const secretEdit =
              block !== undefined &&
              field.type === 'string' &&
              field.secret === true;
            const value =
              secretEdit && values[field.name] === undefined
                ? undefined
                : blockFieldValue(field, values);
            const secretDefined = block?.defined_secrets?.includes(
              secretPath(field.name),
            );
            const message = validationMessage(save.error, field.name);
            const fieldId = `block-field-${field.name}`;
            return (
              <div key={field.name}>
                <label className="icn-label" htmlFor={fieldId}>
                  {field.verbose_name || field.name}
                  {field.mode === 'required' ? <RequiredMark /> : null}
                  {internal ? ' (locked)' : ''}
                  {field.type === 'string' && field.secret ? (
                    <span className="ml-2 rounded bg-amber-100 px-1.5 py-0.5 text-xs font-medium text-amber-800">
                      Secret
                    </span>
                  ) : null}
                </label>
                {readOnly && field.secret ? (
                  <input
                    className="icn-input text-amber-800"
                    disabled
                    id={fieldId}
                    value={secretDefined ? 'Defined' : 'Not set'}
                  />
                ) : (
                  <div>
                    <FieldControl
                      currentBlockId={block?.id}
                      disabled={internal || fieldsDisabled}
                      field={field}
                      id={fieldId}
                      infraId={infraId}
                      onChange={(next) =>
                        setValues((current) => ({
                          ...current,
                          [field.name]: next,
                        }))
                      }
                      scopeId={scopeId}
                      secretEdit={secretEdit}
                      secretDefined={secretDefined === true}
                      value={value}
                    />
                  </div>
                )}
                {secretEdit && field.mode === 'optional' && !internal ? (
                  <button
                    className="icn-button-secondary mt-2"
                    disabled={fieldsDisabled}
                    onClick={() =>
                      setValues((current) => ({
                        ...current,
                        [field.name]: value === null ? undefined : null,
                      }))
                    }
                    type="button"
                  >
                    {value === null ? 'Keep existing value' : 'Clear value'}
                  </button>
                ) : null}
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
                {save.isPending ? 'Saving…' : 'Save Block'}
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
  scopeId,
}: {
  blockId: number;
  canEdit: boolean;
  infraId: number;
  initialReadOnly?: boolean;
  onClose: () => void;
  scopeId: number;
}) {
  const block = useQuery({
    queryKey: scopeKeys.block(blockId),
    queryFn: () => getBlock(blockId),
    retry: false,
  });

  if (block.isPending) {
    return (
      <Modal
        description="Fields are generated from the selected Block Template."
        onClose={onClose}
        open
        title="Block"
      >
        <p className="p-5 text-sm text-slate-600" role="status">
          Loading Block…
        </p>
      </Modal>
    );
  }

  if (block.error) {
    return (
      <Modal
        description="Fields are generated from the selected Block Template."
        onClose={onClose}
        open
        title="Block"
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
      scopeId={scopeId}
    />
  );
}

type LocalBlockDialog = { type: 'create' } | { type: 'edit'; blockId: number };

export function ScopeBlocksPanel({
  infraId,
  job,
  role,
  scope,
}: {
  infraId: number;
  job: ScopeJobController;
  role: ScopeRole;
  scope: Scope;
}) {
  const [searchParams, setSearchParams] = useSearchParams();
  const [selected, setSelected] = useState<Map<number, string>>(new Map());
  const [localDialog, setLocalDialog] = useState<LocalBlockDialog | null>(null);
  const [deleting, setDeleting] = useState<BlockBrief>();
  const scopeId = scope.id!;
  const page = positiveInteger(searchParams.get('page')) ?? 1;
  const size = positiveInteger(searchParams.get('size')) ?? 50;
  const q = searchParams.get('q') ?? '';
  const sort = searchParams.get('sort') ?? 'name';
  const detailBlockId = positiveInteger(searchParams.get('block'));
  const params = { page, size, q, sort };
  const blocks = useQuery({
    queryKey: scopeKeys.blocks(scopeId, params),
    queryFn: () => listBlocks(scopeId, params),
    retry: false,
  });
  const permitted = canOperate(role);
  const selectedBlocks = [...selected.entries()].map(([id, name]) => ({
    id,
    name,
  }));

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

  function openBlockEdit(block: BlockBrief) {
    if (!block.id) return;
    setLocalDialog({ type: 'edit', blockId: block.id });
    if (detailBlockId !== undefined) updateParams({ block: undefined });
  }

  const columns: TableColumn<BlockBrief>[] = [
    {
      key: 'select',
      label: 'Select',
      render: (block) => (
        <input
          aria-label={`Select ${block.name ?? `Block #${block.id}`}`}
          checked={block.id !== undefined && selected.has(block.id)}
          className="size-4 rounded border-slate-300"
          disabled={!permitted || block.id === undefined}
          onChange={(event) => {
            if (!block.id) return;
            setSelected((current) => {
              const next = new Map(current);
              if (event.target.checked) {
                next.set(block.id!, block.name || `Block #${block.id}`);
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
      label: 'Block Template',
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
                  ? 'A scope job is running'
                  : 'Edit Block'
                : 'Your role cannot edit Blocks'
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
                  ? 'A scope job is running'
                  : 'Delete Block'
                : 'Your role cannot delete Blocks'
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
            <DiffApplyButton
              controller={job}
              disabled={!permitted}
              selectedBlocks={selectedBlocks}
            />
            <button
              className="icn-button-primary"
              disabled={!permitted || job.isActive}
              onClick={() => {
                if (detailBlockId !== undefined)
                  updateParams({ block: undefined });
                setLocalDialog({ type: 'create' });
              }}
              title={permitted ? 'Add Block' : 'Your role cannot add Blocks'}
              type="button"
            >
              <Plus aria-hidden="true" className="size-4" />
              Add Block
            </button>
          </div>
        }
        description="With no selection, Diff & apply targets every Block."
        title="Blocks"
      >
        <SearchForm
          onSearch={(value) => updateParams({ q: value, page: 1 })}
          placeholder="Search Blocks"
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
            Loading Blocks…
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
              emptyDescription="Add a Block to begin configuring this scope."
              emptyTitle="No Blocks"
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
          scopeId={scopeId}
        />
      ) : null}
      {localDialog?.type === 'edit' ? (
        <BlockDetailDialog
          blockId={localDialog.blockId}
          canEdit={permitted && !job.isActive}
          infraId={infraId}
          initialReadOnly={false}
          onClose={closeBlockDialog}
          scopeId={scopeId}
        />
      ) : null}
      {detailBlockId !== undefined && localDialog === null ? (
        <BlockDetailDialog
          blockId={detailBlockId}
          canEdit={permitted && !job.isActive}
          infraId={infraId}
          onClose={closeBlockDialog}
          scopeId={scopeId}
        />
      ) : null}
      {deleting?.id ? (
        <DeletePreviewDialog
          invalidate={[scopeKeys.all]}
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
    </>
  );
}
