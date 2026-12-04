import { useState, type FormEvent } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import {
  ArrowDown,
  ArrowUp,
  ChevronDown,
  Pencil,
  Plus,
  SlidersHorizontal,
  Trash2,
} from 'lucide-react';
import { useSearchParams } from 'react-router-dom';

import { getApiFieldError } from '../../api/client';
import type {
  Block,
  BlockCreate,
  BlockBrief,
  BlockUpdate,
  Scope,
} from '../../api/types';
import { ApiErrorBanner } from '../../components/api-error-banner';
import { DeletePreviewDialog } from '../../components/delete-preview-dialog';
import { FilterDialog } from '../../components/filter-dialog';
import { SavedFilterTabs } from '../../components/saved-filter-tabs';
import { StructuredEditor } from '../../components/structured-editor';
import { EntityRefLink } from '../../components/entity-link';
import {
  ENTITY_PICKER_PAGE_SIZE,
  EntityPicker,
  toEntityPage,
} from '../../components/entity-picker';
import { Modal } from '../../components/modal';
import { SecretInput } from '../../components/secret-input';
import { Panel } from '../../components/page';
import { FormFieldError } from '../../components/form-errors';
import {
  Pagination,
  SearchForm,
  ServerTable,
  type TableColumn,
} from '../../components/server-table';
import { StatusBadge } from '../../components/status-badge';
import {
  createBlock,
  listSavedFilters,
  findBlockOption,
  findProviderOption,
  getBlock,
  getTemplate,
  listBlocks,
  listProviderOptions,
  listTemplateOptions,
  templateKeys,
  scopeKeys,
  updateBlock,
} from './api';
import { ImportBlocksButton } from './block-import-dialog';
import { BlockChangelog } from '../audit';
import { DiffApplyButton } from './diff-apply-dialog';
import { BlockFilterFields } from './block-filter-fields';
import {
  blockCriteria,
  blockFilterDraft,
  blockFilterParams,
  blockFilterKeys,
  emptyBlockFilter,
  savedBlockParams,
} from './block-filters';
import { arrayItemSchema } from '../../api/template-fields';
import { SaveBlockFilterDialog } from './save-block-filter-dialog';
import type { ScopeJobController } from './job-controller';
import {
  blockStatusTone,
  blockFieldValue,
  blockValuesFor,
  canOperate,
  canManage,
  canEditBlock,
  formFields,
  positiveInteger,
  sameBlockValues,
  type FormField,
  type ScopeRole,
} from './model';

type RelationPickerProps = {
  'aria-describedby'?: string;
  'aria-invalid'?: boolean;
  currentBlockId?: number;
  disabled: boolean;
  field: FormField;
  id: string;
  infraId: number;
  onChange: (value: unknown) => void;
  onlyOwnerManaged: boolean;
  scopeId: number;
  value: unknown;
};

function RequiredMark() {
  return <span className="text-red-600"> *</span>;
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value);
}

function controlId(path: string) {
  const relativePath = path.startsWith('$.') ? path.slice(2) : path;
  return `block-field-${relativePath.replaceAll(/[^A-Za-z0-9_-]/g, '-')}`;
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
    props.infraId,
    {
      ...params,
      scope: props.scopeId,
      blockTemplate: props.field.block_template,
      ownerManaged: props.onlyOwnerManaged || undefined,
    },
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
  const {
    disabled,
    field,
    id,
    infraId,
    onChange,
    onlyOwnerManaged,
    scopeId,
    value,
  } = props;
  const selected =
    typeof value === 'number' ? value : Number(value) || undefined;
  const providerType =
    field.type === 'provider' ? field.provider_type : undefined;
  const blockTemplate =
    field.type === 'block' ? field.block_template : undefined;
  const label = field.type === 'provider' ? 'Provider' : 'Block';
  const selectedEntity = useQuery({
    queryKey:
      field.type === 'provider'
        ? ['infras', infraId, 'providers', 'brief', selected, providerType]
        : [
            'infras',
            infraId,
            'blocks',
            'brief',
            selected,
            scopeId,
            blockTemplate,
            onlyOwnerManaged,
          ],
    queryFn: ({ signal }) =>
      field.type === 'provider'
        ? findProviderOption(infraId, selected!, providerType, signal)
        : findBlockOption(
            infraId,
            selected!,
            {
              scope: scopeId,
              blockTemplate,
              ownerManaged: onlyOwnerManaged || undefined,
            },
            signal,
          ),
    enabled: selected !== undefined && Boolean(providerType ?? blockTemplate),
    retry: false,
  });
  const selectedName = selectedEntity.data
    ? (selectedEntity.data.name ?? 'Unnamed')
    : selectedEntity.isPending
      ? 'Loading…'
      : 'Unavailable';

  return (
    <EntityPicker
      aria-describedby={props['aria-describedby']}
      aria-invalid={props['aria-invalid']}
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
        onlyOwnerManaged,
      ]}
      selectedOption={
        selected ? { value: selected, label: selectedName } : undefined
      }
      value={selected}
    />
  );
}

function FieldControl({
  ariaLabel,
  currentBlockId,
  disabled,
  field,
  getSchemaError,
  id,
  infraId,
  invalid,
  errorId,
  onChange,
  onlyOwnerManaged = false,
  scopeId,
  secretEdit,
  secretDefined,
  schemaPath,
  value,
}: {
  ariaLabel?: string;
  currentBlockId?: number;
  disabled: boolean;
  field: FormField;
  getSchemaError: (path: string) => string | undefined;
  id: string;
  infraId: number;
  invalid: boolean;
  errorId?: string;
  onChange: (value: unknown) => void;
  onlyOwnerManaged?: boolean;
  scopeId: number;
  secretEdit: boolean;
  secretDefined: boolean;
  schemaPath: string;
  value: unknown;
}) {
  if (field.type === 'string') {
    return field.choices?.length ? (
      <select
        aria-describedby={errorId}
        aria-invalid={invalid}
        className="icn-input"
        disabled={disabled}
        id={id}
        onChange={(event) => onChange(event.target.value)}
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
      <SecretInput
        aria-describedby={errorId}
        aria-invalid={invalid}
        autoComplete="new-password"
        disabled={disabled}
        id={id}
        onChange={(event) => onChange(event.target.value || undefined)}
        placeholder={
          secretEdit
            ? secretDefined
              ? 'Enter a new value to overwrite; leave blank to keep existing'
              : 'Enter a value'
            : undefined
        }
        revealLabel="secret value"
        value={typeof value === 'string' ? value : ''}
      />
    ) : (
      <input
        aria-describedby={errorId}
        aria-invalid={invalid}
        className="icn-input"
        disabled={disabled}
        id={id}
        onChange={(event) => onChange(event.target.value || undefined)}
        type="text"
        value={typeof value === 'string' ? value : ''}
      />
    );
  }
  if (field.type === 'number') {
    return (
      <input
        aria-describedby={errorId}
        aria-invalid={invalid}
        className="icn-input"
        disabled={disabled}
        id={id}
        onChange={(event) =>
          onChange(
            event.target.value === '' ? undefined : Number(event.target.value),
          )
        }
        step={field.float ? 'any' : 1}
        type="number"
        value={typeof value === 'number' ? value : ''}
      />
    );
  }
  if (field.type === 'boolean') {
    return (
      <select
        aria-describedby={errorId}
        aria-invalid={invalid}
        className="icn-input"
        disabled={disabled}
        id={id}
        onChange={(event) =>
          onChange(
            event.target.value === ''
              ? undefined
              : event.target.value === 'true',
          )
        }
        value={value === true ? 'true' : value === false ? 'false' : ''}
      >
        <option value="">Select a value</option>
        <option value="true">True</option>
        <option value="false">False</option>
      </select>
    );
  }
  if (field.type === 'object') {
    return (
      <ObjectFieldControl
        disabled={disabled}
        field={field}
        getSchemaError={getSchemaError}
        id={id}
        infraId={infraId}
        invalid={invalid}
        label={ariaLabel ?? field.verbose_name ?? field.name}
        onChange={onChange}
        errorId={errorId}
        scopeId={scopeId}
        schemaPath={schemaPath}
        value={value}
      />
    );
  }
  if (field.type === 'array') {
    return (
      <ArrayFieldControl
        currentBlockId={currentBlockId}
        disabled={disabled}
        field={field}
        getSchemaError={getSchemaError}
        id={id}
        infraId={infraId}
        invalid={invalid}
        label={ariaLabel ?? field.verbose_name ?? field.name}
        onChange={onChange}
        errorId={errorId}
        scopeId={scopeId}
        schemaPath={schemaPath}
        value={value}
      />
    );
  }
  return (
    <RelationPicker
      aria-describedby={errorId}
      aria-invalid={invalid}
      currentBlockId={currentBlockId}
      disabled={disabled}
      field={field}
      id={id}
      infraId={infraId}
      onChange={onChange}
      onlyOwnerManaged={onlyOwnerManaged}
      scopeId={scopeId}
      value={value}
    />
  );
}

function SchemaValueControl({
  currentBlockId,
  disabled,
  field,
  getSchemaError,
  infraId,
  onChange,
  scopeId,
  schemaPath,
  value,
}: {
  currentBlockId?: number;
  disabled: boolean;
  field: FormField;
  getSchemaError: (path: string) => string | undefined;
  infraId: number;
  onChange: (value: unknown) => void;
  scopeId: number;
  schemaPath: string;
  value: unknown;
}) {
  const id = controlId(schemaPath);
  const error = getSchemaError(schemaPath);
  const errorId = `${id}-error`;
  return (
    <div>
      <label className="icn-label" htmlFor={id}>
        {field.verbose_name || field.name}
        {field.mode === 'required' ? <RequiredMark /> : null}
      </label>
      <FieldControl
        currentBlockId={currentBlockId}
        disabled={disabled}
        errorId={error ? errorId : undefined}
        field={field}
        getSchemaError={getSchemaError}
        id={id}
        infraId={infraId}
        invalid={Boolean(error)}
        onChange={onChange}
        scopeId={scopeId}
        schemaPath={schemaPath}
        secretDefined={false}
        secretEdit={false}
        value={value}
      />
      {field.description ? (
        <p className="mt-1 text-xs text-slate-500">{field.description}</p>
      ) : null}
      <FormFieldError id={errorId} message={error} />
    </div>
  );
}

function ObjectFieldControl({
  disabled,
  field,
  getSchemaError,
  id,
  infraId,
  invalid,
  label,
  onChange,
  errorId,
  scopeId,
  schemaPath,
  value,
}: {
  disabled: boolean;
  field: FormField;
  getSchemaError: (path: string) => string | undefined;
  id: string;
  infraId: number;
  invalid: boolean;
  label: string;
  onChange: (value: unknown) => void;
  errorId?: string;
  scopeId: number;
  schemaPath: string;
  value: unknown;
}) {
  const schema = field.schema ?? [];
  const objectValue = isRecord(value) ? value : {};
  const configured = isRecord(value);
  if (!configured && field.mode !== 'required') {
    return (
      <div
        aria-describedby={errorId}
        aria-invalid={invalid}
        aria-label={label}
        className="space-y-2"
        id={id}
        role="group"
      >
        {disabled ? (
          <p className="text-sm text-slate-500">Not set</p>
        ) : (
          <button
            className="icn-button-secondary"
            onClick={() => onChange({})}
            type="button"
          >
            Configure object
          </button>
        )}
      </div>
    );
  }
  return (
    <div
      aria-describedby={errorId}
      aria-invalid={invalid}
      aria-label={label}
      className="space-y-3 rounded-md border border-slate-200 bg-slate-50 p-3"
      id={id}
      role="group"
    >
      <div className="flex items-center justify-between gap-2">
        <span className="text-xs font-medium uppercase tracking-wide text-slate-500">
          Object values
        </span>
        {!disabled && field.mode !== 'required' ? (
          <button
            className="icn-button-secondary px-2 py-1 text-xs"
            onClick={() => onChange(undefined)}
            type="button"
          >
            Leave unset
          </button>
        ) : null}
      </div>
      {schema.map((child) => {
        const path = `${schemaPath}.${child.name}`;
        const childValue = blockFieldValue(child, objectValue);
        return (
          <SchemaValueControl
            currentBlockId={undefined}
            disabled={disabled || field.mode === 'internal'}
            field={child}
            getSchemaError={getSchemaError}
            infraId={infraId}
            key={child.name}
            onChange={(next) => {
              const updated = { ...objectValue };
              if (next === undefined) delete updated[child.name];
              else updated[child.name] = next;
              onChange(updated);
            }}
            scopeId={scopeId}
            schemaPath={path}
            value={childValue}
          />
        );
      })}
    </div>
  );
}

function ArrayFieldControl({
  currentBlockId,
  disabled,
  field,
  getSchemaError,
  id,
  infraId,
  invalid,
  label,
  onChange,
  errorId,
  scopeId,
  schemaPath,
  value,
}: {
  currentBlockId?: number;
  disabled: boolean;
  field: FormField;
  getSchemaError: (path: string) => string | undefined;
  id: string;
  infraId: number;
  invalid: boolean;
  label: string;
  onChange: (value: unknown) => void;
  errorId?: string;
  scopeId: number;
  schemaPath: string;
  value: unknown;
}) {
  const items = Array.isArray(value) ? value : [];
  const isSet = Array.isArray(value);
  const itemSchema = arrayItemSchema(field);
  const itemType = itemSchema.type;
  if (!isSet && field.mode !== 'required') {
    return (
      <div
        aria-describedby={errorId}
        aria-invalid={invalid}
        aria-label={label}
        className="space-y-2"
        id={id}
        role="group"
      >
        {disabled ? (
          <p className="text-sm text-slate-500">Not set</p>
        ) : (
          <div className="flex flex-wrap gap-2">
            <button
              className="icn-button-secondary"
              onClick={() => onChange([])}
              type="button"
            >
              Set empty array
            </button>
            <button
              className="icn-button-secondary"
              onClick={() => onChange([newArrayItem(itemType)])}
              type="button"
            >
              Add first item
            </button>
          </div>
        )}
      </div>
    );
  }
  function replace(index: number, next: unknown) {
    onChange(items.map((item, i) => (i === index ? next : item)));
  }
  function move(index: number, offset: -1 | 1) {
    const next = [...items];
    [next[index], next[index + offset]] = [next[index + offset], next[index]];
    onChange(next);
  }
  return (
    <div
      aria-describedby={errorId}
      aria-invalid={invalid}
      aria-label={label}
      className="space-y-3 rounded-md border border-slate-200 bg-slate-50 p-3"
      id={id}
      role="group"
    >
      {items.length === 0 ? (
        <p className="text-sm text-slate-500">Empty array</p>
      ) : null}
      {items.map((item, index) => {
        const path = `${schemaPath}[${index}]`;
        const objectItem = itemType === 'object';
        const itemField: FormField = {
          ...itemSchema,
          name: `${field.name}_${index}`,
          mode: 'required',
        };
        return (
          <div
            className="space-y-3 rounded-md border border-slate-200 bg-white p-3"
            key={index}
          >
            <div className="flex items-center justify-between gap-2">
              <span className="text-sm font-medium text-slate-800">
                Item {index + 1}
              </span>
              {!disabled ? (
                <div className="flex gap-1">
                  <button
                    aria-label={`Move item ${index + 1} up`}
                    className="icn-button-secondary size-8 p-0"
                    disabled={index === 0}
                    onClick={() => move(index, -1)}
                    type="button"
                  >
                    <ArrowUp aria-hidden="true" className="size-4" />
                  </button>
                  <button
                    aria-label={`Move item ${index + 1} down`}
                    className="icn-button-secondary size-8 p-0"
                    disabled={index === items.length - 1}
                    onClick={() => move(index, 1)}
                    type="button"
                  >
                    <ArrowDown aria-hidden="true" className="size-4" />
                  </button>
                  <button
                    aria-label={`Remove item ${index + 1}`}
                    className="icn-button-secondary size-8 p-0 text-red-700"
                    onClick={() =>
                      onChange(items.filter((_, i) => i !== index))
                    }
                    type="button"
                  >
                    <Trash2 aria-hidden="true" className="size-4" />
                  </button>
                </div>
              ) : null}
            </div>
            {objectItem ? (
              <>
                <FieldControl
                  ariaLabel={`Item ${index + 1}`}
                  currentBlockId={currentBlockId}
                  disabled={disabled}
                  errorId={`${controlId(path)}-error`}
                  field={itemField}
                  getSchemaError={getSchemaError}
                  id={controlId(path)}
                  infraId={infraId}
                  invalid={Boolean(getSchemaError(path))}
                  onChange={(next) => replace(index, next)}
                  scopeId={scopeId}
                  schemaPath={path}
                  secretDefined={false}
                  secretEdit={false}
                  value={item}
                />
                <FormFieldError
                  id={`${controlId(path)}-error`}
                  message={getSchemaError(path)}
                />
              </>
            ) : (
              <SchemaValueControl
                currentBlockId={currentBlockId}
                disabled={disabled}
                field={itemField}
                getSchemaError={getSchemaError}
                infraId={infraId}
                onChange={(next) => replace(index, next)}
                scopeId={scopeId}
                schemaPath={path}
                value={item}
              />
            )}
          </div>
        );
      })}
      {!disabled ? (
        <div className="flex flex-wrap gap-2">
          <button
            className="icn-button-secondary"
            onClick={() => onChange([...items, newArrayItem(itemType)])}
            type="button"
          >
            <Plus aria-hidden="true" className="size-4" /> Add item
          </button>
          {field.mode !== 'required' ? (
            <button
              className="icn-button-secondary"
              onClick={() => onChange(undefined)}
              type="button"
            >
              Leave unset
            </button>
          ) : null}
        </div>
      ) : null}
    </div>
  );
}

function newArrayItem(itemType: string): unknown {
  if (itemType === 'object') return {};
  return undefined;
}

function BlockFormDialog({
  block,
  canEdit = true,
  canOwn = false,
  infraId,
  initialReadOnly = false,
  onClose,
  scopeId,
}: {
  block?: Block;
  canEdit?: boolean;
  canOwn?: boolean;
  infraId: number;
  initialReadOnly?: boolean;
  onClose: () => void;
  scopeId: number;
}) {
  const queryClient = useQueryClient();
  const [readOnly, setReadOnly] = useState(initialReadOnly);
  const [tab, setTab] = useState<'block' | 'outputs' | 'changelog'>('block');
  const [templateId, setTemplateId] = useState<number | undefined>(
    block?.block_template?.id,
  );
  const [name, setName] = useState(block?.name ?? '');
  const [ownerManaged, setOwnerManaged] = useState(
    block?.owner_managed ?? false,
  );
  const [values, setValues] = useState<Record<string, unknown>>(
    block?.values ?? {},
  );
  const effectiveTemplateId = templateId;
  const template = useQuery({
    queryKey: templateKeys.detail(effectiveTemplateId ?? 0),
    queryFn: () => getTemplate(effectiveTemplateId!),
    enabled: effectiveTemplateId !== undefined,
  });
  const parsedFields = formFields(template.data?.form_fields);
  const fields = (parsedFields ?? []).filter(
    (field) => field.type !== 'context',
  );
  const configurableFields = fields.filter(
    (field) => field.mode !== 'internal',
  );
  const internalFields = block
    ? fields.filter((field) => field.mode === 'internal')
    : [];
  const unsupportedTemplateSchema = Boolean(template.data && !parsedFields);
  const nextValues = blockValuesFor(fields, values, block !== undefined);
  const dirty =
    !block ||
    name !== (block.name ?? '') ||
    !sameBlockValues(nextValues, block.values ?? {});
  const save = useMutation({
    mutationFn: () => {
      if (effectiveTemplateId !== undefined && !parsedFields) {
        throw new Error(
          'This Block Template contains unsupported form fields.',
        );
      }
      if (block?.id) {
        const body: BlockUpdate = {};
        if (name !== (block.name ?? '')) body.name = name;
        if (!sameBlockValues(nextValues, block.values ?? {})) {
          body.values = nextValues;
        }
        return updateBlock(block.id, body);
      }
      const body: Partial<BlockCreate> = {
        name,
        owner_managed: ownerManaged,
        ...(effectiveTemplateId === undefined
          ? {}
          : { block_template: effectiveTemplateId }),
        values: nextValues,
        scope: scopeId,
      };
      return createBlock(body);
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
  const nameError = getApiFieldError(save.error, 'name');
  const templateError = getApiFieldError(save.error, 'block_template');

  function renderField(field: FormField) {
    const internal = field.mode === 'internal';
    const secretEdit =
      block !== undefined && field.type === 'string' && field.secret === true;
    const value =
      secretEdit && values[field.name] === undefined
        ? undefined
        : blockFieldValue(field, values);
    const secretDefined = block?.defined_secrets?.includes(
      secretPath(field.name),
    );
    const schemaPath = `$.${field.name}`;
    const getSchemaError = (path: string) =>
      getApiFieldError(save.error, 'values', path);
    const message = getSchemaError(schemaPath);
    const fieldId = controlId(schemaPath);
    const errorId = `${fieldId}-error`;
    return (
      <div key={field.name}>
        <label
          className={
            internal
              ? 'icn-label text-sm font-medium text-slate-600'
              : 'icn-label text-base font-semibold text-slate-950'
          }
          htmlFor={fieldId}
        >
          {field.verbose_name || field.name}
          {field.mode === 'required' ? <RequiredMark /> : null}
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
              getSchemaError={getSchemaError}
              id={fieldId}
              infraId={infraId}
              invalid={Boolean(message)}
              errorId={message ? errorId : undefined}
              onChange={(next) =>
                setValues((current) => ({
                  ...current,
                  [field.name]: next,
                }))
              }
              onlyOwnerManaged={ownerManaged}
              scopeId={scopeId}
              schemaPath={schemaPath}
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
          <p className="mt-1 text-xs text-slate-500">{field.description}</p>
        ) : null}
        <FormFieldError id={errorId} message={message} />
      </div>
    );
  }

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (readOnly || !dirty) return;
    save.mutate();
  }

  return (
    <Modal
      onClose={onClose}
      open
      title={
        readOnly ? block?.name || 'Block' : block ? 'Edit Block' : 'Add Block'
      }
    >
      {block?.id ? (
        <div
          aria-label="Block sections"
          className="flex gap-1 border-b border-slate-200 px-5"
          role="tablist"
        >
          {(['block', 'outputs', 'changelog'] as const).map((item) => (
            <button
              aria-controls={`block-${item}-panel`}
              aria-selected={tab === item}
              className={`border-b-2 px-3 py-3 text-sm font-medium capitalize transition ${
                tab === item
                  ? 'border-blue-600 text-blue-700'
                  : 'border-transparent text-slate-600 hover:border-slate-300 hover:text-slate-950'
              }`}
              id={`block-${item}-tab`}
              key={item}
              onClick={() => setTab(item)}
              role="tab"
              type="button"
            >
              {item}
            </button>
          ))}
        </div>
      ) : null}
      {block?.id && tab === 'outputs' ? (
        <div
          aria-labelledby="block-outputs-tab"
          id="block-outputs-panel"
          role="tabpanel"
        >
          <div className="max-h-[70vh] overflow-y-auto p-5">
            {Object.keys(block.outputs ?? {}).length > 0 ? (
              <StructuredEditor
                disabled
                hideLabel
                label="Block outputs"
                onChange={() => undefined}
                value={block.outputs}
              />
            ) : (
              <p className="text-sm text-slate-600">
                No outputs yet. They appear after a successful apply of this
                Block.
              </p>
            )}
          </div>
          <footer className="flex justify-end gap-2 border-t border-slate-200 px-5 py-4">
            <button
              className="icn-button-secondary"
              onClick={onClose}
              type="button"
            >
              Close
            </button>
          </footer>
        </div>
      ) : null}
      {block?.id && tab === 'changelog' ? (
        <div
          aria-labelledby="block-changelog-tab"
          id="block-changelog-panel"
          role="tabpanel"
        >
          <BlockChangelog blockId={block.id} scopeId={scopeId} />
          <footer className="flex justify-end gap-2 border-t border-slate-200 px-5 py-4">
            <button
              className="icn-button-secondary"
              onClick={onClose}
              type="button"
            >
              Close
            </button>
          </footer>
        </div>
      ) : null}
      {/* Hidden rather than unmounted so unsaved edits survive tab switches. */}
      <form
        noValidate
        aria-labelledby={block?.id ? 'block-block-tab' : undefined}
        hidden={tab !== 'block'}
        id="block-block-panel"
        onSubmit={submit}
        role={block?.id ? 'tabpanel' : undefined}
      >
        <div className="max-h-[70vh] space-y-4 overflow-y-auto p-5">
          {save.error ? <ApiErrorBanner error={save.error} /> : null}
          {template.error ? <ApiErrorBanner error={template.error} /> : null}
          <label className="block">
            <span className="icn-label text-base font-semibold text-slate-950">
              Name
              <RequiredMark />
            </span>
            <input
              aria-describedby={nameError ? 'block-name-error' : undefined}
              aria-invalid={Boolean(nameError)}
              className="icn-input"
              disabled={fieldsDisabled}
              onChange={(event) => setName(event.target.value)}
              value={name}
            />
            <FormFieldError id="block-name-error" message={nameError} />
          </label>
          <label className="block" htmlFor="block-template-picker">
            <span className="icn-label text-base font-semibold text-slate-950">
              Block Template
              <RequiredMark />
            </span>
            <EntityPicker
              aria-describedby={
                templateError ? 'block-template-error' : undefined
              }
              aria-invalid={Boolean(templateError)}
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
            <FormFieldError id="block-template-error" message={templateError} />
          </label>
          {block || canOwn ? (
            <div className="pt-3">
              <label className="flex items-center gap-2 text-sm font-medium">
                <input
                  checked={ownerManaged}
                  className="size-4 rounded border-slate-300"
                  disabled={block !== undefined || fieldsDisabled}
                  onChange={(event) => setOwnerManaged(event.target.checked)}
                  type="checkbox"
                />
                Owner managed
              </label>
              <p className="mt-1 text-xs text-slate-500">
                When enabled, only infra owners can edit or delete this Block
              </p>
            </div>
          ) : null}
          {template.isPending && effectiveTemplateId ? (
            <p className="text-sm text-slate-600" role="status">
              Loading generated fields…
            </p>
          ) : null}
          {unsupportedTemplateSchema ? (
            <p
              className="rounded-md bg-red-50 p-3 text-sm text-red-800"
              role="alert"
            >
              This Block Template contains unsupported form fields. Block values
              cannot be safely edited with this version of InfraBuffet.
            </p>
          ) : null}
          {configurableFields.map(renderField)}
          {template.data && parsedFields && configurableFields.length === 0 ? (
            <p className="rounded-md bg-slate-50 p-3 text-sm text-slate-600">
              This template has no configurable fields.
            </p>
          ) : null}
          {internalFields.length > 0 ? (
            <details className="group mt-6" id="block-internal-fields">
              <summary className="flex cursor-pointer list-none items-center gap-2 py-2 text-sm font-medium text-slate-500 transition hover:text-slate-700 [&::-webkit-details-marker]:hidden">
                <ChevronDown
                  aria-hidden="true"
                  className="size-4 text-slate-500 transition group-open:rotate-180"
                />
                Internal fields
              </summary>
              <div className="space-y-4 border-t border-slate-200 px-3 py-4">
                <p className="text-xs text-slate-500">
                  Values managed by InfraBuffet, shown for reference.
                </p>
                {internalFields.map(renderField)}
              </div>
            </details>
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
                  (effectiveTemplateId !== undefined && template.isPending) ||
                  (effectiveTemplateId !== undefined && !parsedFields) ||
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
  canOwn,
  infraId,
  initialReadOnly = true,
  onClose,
  scopeId,
}: {
  blockId: number;
  canEdit: boolean;
  canOwn: boolean;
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
      <Modal onClose={onClose} open title="Block">
        <p className="p-5 text-sm text-slate-600" role="status">
          Loading Block…
        </p>
      </Modal>
    );
  }

  if (block.error) {
    return (
      <Modal onClose={onClose} open title="Block">
        <div className="p-5">
          <ApiErrorBanner
            error={block.error}
            onRetry={() => void block.refetch()}
          />
        </div>
      </Modal>
    );
  }

  const editable = canEdit && (!block.data.owner_managed || canOwn);
  return (
    <BlockFormDialog
      block={block.data}
      canEdit={editable}
      infraId={infraId}
      initialReadOnly={initialReadOnly || !editable}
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
  const [selected, setSelected] = useState<
    Map<number, { name: string; status?: string }>
  >(new Map());
  const [localDialog, setLocalDialog] = useState<LocalBlockDialog | null>(null);
  const [deleting, setDeleting] = useState<BlockBrief>();
  const [deletingFilter, setDeletingFilter] = useState<number>();
  const [filtersOpen, setFiltersOpen] = useState(false);
  const [saveOpen, setSaveOpen] = useState(false);
  const [editingFilterId, setEditingFilterId] = useState<number>();
  const scopeId = scope.id!;
  const page = positiveInteger(searchParams.get('page')) ?? 1;
  const size = positiveInteger(searchParams.get('size')) ?? 50;
  const savedFilterId = positiveInteger(searchParams.get('saved_filter'));
  const savedFilters = useQuery({
    queryKey: scopeKeys.savedFilters(scopeId),
    queryFn: () => listSavedFilters(scopeId),
    retry: false,
  });
  const editingFilter = savedFilters.data?.find(
    (item) => item.id === editingFilterId,
  );
  const activeSaved = savedFilters.data?.find(
    (filter) => filter.id === savedFilterId,
  );
  const criteria = activeSaved
    ? savedBlockParams(activeSaved.filters ?? {})
    : blockCriteria(searchParams);
  criteria.delete('q');
  criteria.delete('page');
  criteria.delete('size');
  criteria.delete('sort');
  const q = activeSaved
    ? (savedBlockParams(activeSaved.filters ?? {}).get('q') ?? '')
    : (searchParams.get('q') ?? '');
  const sort = searchParams.get('sort') ?? 'name';
  const detailBlockId = positiveInteger(searchParams.get('block'));
  const params = activeSaved
    ? { page, size, sort, savedFilter: activeSaved.id }
    : { page, size, q, sort, filters: criteria };
  const blocks = useQuery({
    queryKey: scopeKeys.blocks(scopeId, {
      page,
      size,
      sort,
      savedFilter: activeSaved?.id,
      updated: activeSaved?.updated_at,
      q: activeSaved ? undefined : q,
      filters: activeSaved ? undefined : criteria.toString(),
    }),
    queryFn: () => listBlocks(infraId, { ...params, scope: scopeId }),
    enabled: !savedFilterId || Boolean(activeSaved),
    retry: false,
  });
  const activeTab = activeSaved?.id ?? (criteria.size || q ? 'custom' : 'all');
  const permitted = canOperate(role);
  const selectedBlocks = [...selected.entries()].map(([id, block]) => ({
    id,
    ...block,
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

  function setCustom(nextCriteria: URLSearchParams, nextQ: string) {
    setSearchParams((current) => {
      const next = new URLSearchParams(current);
      next.delete('saved_filter');
      next.delete('q');
      next.delete('page');
      for (const key of blockFilterKeys) next.delete(key);
      for (const key of [...next.keys()]) {
        if (key.startsWith('values__')) next.delete(key);
      }
      if (nextQ) next.set('q', nextQ);
      for (const [key, value] of nextCriteria) next.append(key, value);
      return next;
    });
    setSelected(new Map());
  }

  function selectFilterTab(id: number | 'all' | 'custom') {
    if (id === 'custom') return;
    setSearchParams((current) => {
      const next = new URLSearchParams(current);
      next.delete('saved_filter');
      next.delete('q');
      next.delete('page');
      for (const key of blockFilterKeys) next.delete(key);
      for (const key of [...next.keys()]) {
        if (key.startsWith('values__')) next.delete(key);
      }
      if (typeof id === 'number') next.set('saved_filter', String(id));
      return next;
    });
    setSelected(new Map());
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
                next.set(block.id!, {
                  name: block.name || `Block #${block.id}`,
                  status: block.status,
                });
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
      key: 'owner_managed',
      label: 'Owner managed',
      render: (block) => (
        <StatusBadge tone={block.owner_managed ? 'info' : 'neutral'}>
          {block.owner_managed ? 'Yes' : 'No'}
        </StatusBadge>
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
            disabled={!canEditBlock(role, block) || job.isActive}
            onClick={() => openBlockEdit(block)}
            title={
              canEditBlock(role, block)
                ? job.isActive
                  ? 'A scope job is running'
                  : 'Edit Block'
                : 'Your role cannot edit this Block'
            }
            type="button"
          >
            <Pencil aria-hidden="true" className="size-4" />
          </button>
          <button
            aria-label={`Delete ${block.name}`}
            className="icn-button-secondary text-red-700"
            disabled={!canEditBlock(role, block) || job.isActive}
            onClick={() => setDeleting(block)}
            title={
              canEditBlock(role, block)
                ? job.isActive
                  ? 'A scope job is running'
                  : 'Delete Block'
                : 'Your role cannot delete this Block'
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
            <ImportBlocksButton
              controller={job}
              disabled={!canManage(role)}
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
        description="Select new Blocks to import. With no selection, Diff & apply targets every Block."
        title="Blocks"
      >
        {savedFilters.isPending ? (
          <p className="p-4 text-sm text-slate-600" role="status">
            Loading saved filters…
          </p>
        ) : null}
        {savedFilters.error ? (
          <div className="p-4">
            <ApiErrorBanner
              error={savedFilters.error}
              onRetry={() => void savedFilters.refetch()}
            />
          </div>
        ) : null}
        {savedFilterId && savedFilters.data && !activeSaved ? (
          <p className="p-4 text-sm text-red-700" role="alert">
            Saved filter unavailable. Select All to continue.
          </p>
        ) : null}
        <SavedFilterTabs
          active={activeTab}
          label="Block filters"
          items={(savedFilters.data ?? []).flatMap((item) =>
            item.id === undefined
              ? []
              : [
                  {
                    id: item.id,
                    name: item.name ?? `Filter #${item.id}`,
                    canDelete: !item.belongs_to_owner || canManage(role),
                  },
                ],
          )}
          onAdd={() => setSaveOpen(true)}
          onSaveCustom={() => setSaveOpen(true)}
          onDelete={setDeletingFilter}
          onEdit={setEditingFilterId}
          onSelect={selectFilterTab}
        />
        <SearchForm
          onSearch={(value) => setCustom(criteria, value)}
          placeholder="Search Blocks"
          value={q}
        >
          <button
            className="icn-button-secondary"
            onClick={() => setFiltersOpen(true)}
            type="button"
          >
            <SlidersHorizontal aria-hidden="true" className="size-4" /> Filters
          </button>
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
        {blocks.isPending && (!savedFilterId || activeSaved) ? (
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
      {filtersOpen ? (
        <FilterDialog
          empty={emptyBlockFilter}
          fields={(draft, setDraft) => (
            <BlockFilterFields
              draft={draft}
              infraId={infraId}
              onChange={setDraft}
            />
          )}
          initial={blockFilterDraft(criteria, q)}
          onApply={(draft) => {
            setCustom(blockFilterParams(draft), draft.search);
            setFiltersOpen(false);
          }}
          onClose={() => setFiltersOpen(false)}
          title="Filter blocks"
        />
      ) : null}
      {saveOpen || editingFilter ? (
        <SaveBlockFilterDialog
          canOwn={canManage(role)}
          canEdit={!editingFilter?.belongs_to_owner || canManage(role)}
          filter={editingFilter}
          criteria={criteria}
          infraId={infraId}
          onClose={() => {
            setSaveOpen(false);
            setEditingFilterId(undefined);
          }}
          onSaved={(id) => {
            setSaveOpen(false);
            setEditingFilterId(undefined);
            if (!editingFilter) selectFilterTab(id);
          }}
          q={q}
          scopeId={scopeId}
        />
      ) : null}
      {deletingFilter ? (
        <DeletePreviewDialog
          invalidate={[scopeKeys.savedFilters(scopeId)]}
          onClose={() => setDeletingFilter(undefined)}
          onDeleted={() => {
            if (savedFilterId === deletingFilter) selectFilterTab('all');
          }}
          open
          path={`/savedfilters/${deletingFilter}`}
          preview={false}
          target={{
            entity: 'saved_filter',
            id: deletingFilter,
            name: savedFilters.data?.find((item) => item.id === deletingFilter)
              ?.name,
          }}
        />
      ) : null}
      {localDialog?.type === 'create' ? (
        <BlockFormDialog
          canOwn={canManage(role)}
          infraId={infraId}
          onClose={closeBlockDialog}
          scopeId={scopeId}
        />
      ) : null}
      {localDialog?.type === 'edit' ? (
        <BlockDetailDialog
          blockId={localDialog.blockId}
          canEdit={permitted && !job.isActive}
          canOwn={canManage(role)}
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
          canOwn={canManage(role)}
          infraId={infraId}
          onClose={closeBlockDialog}
          scopeId={scopeId}
        />
      ) : null}
      {deleting?.id ? (
        <DeletePreviewDialog
          invalidate={[scopeKeys.all]}
          onClose={() => setDeleting(undefined)}
          onDeleted={(preview) => {
            const cascades = preview?.cascade_deleted?.entities ?? [];
            setSelected((current) => {
              const next = new Map(current);
              next.delete(deleting.id!);
              for (const { entity, items } of cascades) {
                if (entity !== 'block') continue;
                for (const { id } of items ?? []) {
                  if (id !== undefined) next.delete(id);
                }
              }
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
