import { useEffect, useRef, useState } from 'react';

import { ArrowDown, ArrowUp, ChevronDown, Plus, Trash2 } from 'lucide-react';

import type {
  FieldMode,
  FieldType,
  ResourceTemplateField,
} from '../../api/template-fields';
import {
  changeResourceTemplateFieldMode,
  changeResourceTemplateFieldType,
  duplicateFieldNames,
  newResourceTemplateField,
} from '../../api/template-fields';
import {
  ENTITY_PICKER_PAGE_SIZE,
  EntityPicker,
  toEntityPage,
} from '../../components/entity-picker';
import { listBlockTemplates, listProviderTypes } from './api';
import { RequiredMark } from './shared';

const fieldTypes: { label: string; value: FieldType }[] = [
  { label: 'String', value: 'string' },
  { label: 'Number', value: 'number' },
  { label: 'Boolean', value: 'boolean' },
  { label: 'Provider', value: 'provider' },
  { label: 'Resource block', value: 'block' },
];

const fieldModes: { label: string; value: FieldMode }[] = [
  { label: 'Required', value: 'required' },
  { label: 'Optional', value: 'optional' },
  { label: 'Hidden', value: 'hidden' },
];

type EditorProps = {
  currentTemplateId?: number;
  fields: ResourceTemplateField[];
  infraId: number;
  onChange: (fields: ResourceTemplateField[]) => void;
};

function optionalText(value: string): string | undefined {
  return value || undefined;
}

function optionalNumber(value: string): number | undefined {
  return value === '' ? undefined : Number(value);
}

export function TemplateFieldEditor(props: EditorProps) {
  const [addedIndex, setAddedIndex] = useState<number>();
  const duplicates = duplicateFieldNames(props.fields);

  function replace(index: number, field: ResourceTemplateField) {
    props.onChange(props.fields.map((item, i) => (i === index ? field : item)));
  }

  function move(index: number, offset: -1 | 1) {
    const next = [...props.fields];
    [next[index], next[index + offset]] = [next[index + offset], next[index]];
    props.onChange(next);
  }

  function add() {
    setAddedIndex(props.fields.length);
    props.onChange([...props.fields, newResourceTemplateField()]);
  }

  return (
    <section aria-labelledby="template-fields-heading" className="space-y-2">
      <EditorHeader />
      {props.fields.length === 0 ? (
        <p className="rounded-md border border-dashed border-slate-300 p-4 text-center text-sm text-slate-600">
          No form fields. Add one when this resource needs user-supplied values.
        </p>
      ) : null}
      {props.fields.map((field, index) => (
        <FieldCard
          currentTemplateId={props.currentTemplateId}
          duplicateName={duplicates.has(field.name)}
          field={field}
          focusOnMount={addedIndex === index}
          index={index}
          infraId={props.infraId}
          key={index}
          onChange={(next) => replace(index, next)}
          onDelete={() =>
            props.onChange(props.fields.filter((_, i) => i !== index))
          }
          onMove={(offset) => move(index, offset)}
          total={props.fields.length}
        />
      ))}
      <button
        className="icn-button-secondary w-full border-dashed py-2.5 text-blue-700"
        onClick={add}
        type="button"
      >
        <Plus aria-hidden="true" className="size-4" />
        {props.fields.length === 0 ? 'Add field' : 'Add another field'}
      </button>
      {duplicates.size > 0 ? (
        <p className="text-sm text-red-700" role="alert">
          Field names must be unique: {[...duplicates].join(', ')}.
        </p>
      ) : null}
    </section>
  );
}

function EditorHeader() {
  return (
    <div>
      <h3
        className="text-sm font-semibold text-slate-900"
        id="template-fields-heading"
      >
        Form fields
      </h3>
      <p className="mt-1 text-sm text-slate-600">
        Fields appear in this order when users configure a resource block.
      </p>
    </div>
  );
}

type FieldCardProps = {
  currentTemplateId?: number;
  duplicateName: boolean;
  field: ResourceTemplateField;
  focusOnMount: boolean;
  index: number;
  infraId: number;
  onChange: (field: ResourceTemplateField) => void;
  onDelete: () => void;
  onMove: (offset: -1 | 1) => void;
  total: number;
};

function FieldCard(props: FieldCardProps) {
  const cardRef = useRef<HTMLDetailsElement>(null);
  const { focusOnMount } = props;
  const patch = (value: Partial<ResourceTemplateField>) =>
    props.onChange({ ...props.field, ...value });

  useEffect(() => {
    if (!focusOnMount) return;
    if (cardRef.current) cardRef.current.open = true;
    cardRef.current?.scrollIntoView({ block: 'center' });
    cardRef.current?.querySelector<HTMLInputElement>('input')?.focus();
  }, [focusOnMount]);

  return (
    <details
      className="group overflow-hidden rounded-lg border-2 border-slate-300 bg-white shadow-sm open:border-blue-300 open:shadow-md"
      ref={cardRef}
    >
      <FieldCardHeader {...props} />
      <fieldset
        className="border-t-2 border-slate-200 p-3"
        onInvalid={() => {
          if (cardRef.current) cardRef.current.open = true;
        }}
      >
        <legend className="sr-only">Field {props.index + 1}</legend>
        <CommonFieldControls
          duplicateName={props.duplicateName}
          field={props.field}
          onChange={props.onChange}
          onPatch={patch}
        />
        <TypeOptions
          currentTemplateId={props.currentTemplateId}
          field={props.field}
          infraId={props.infraId}
          onPatch={patch}
        />
      </fieldset>
    </details>
  );
}

function FieldCardHeader(props: FieldCardProps) {
  return (
    <summary className="flex cursor-pointer list-none items-center justify-between gap-2 bg-slate-100 px-3 py-2.5 transition hover:bg-slate-200 [&::-webkit-details-marker]:hidden">
      <div className="flex min-w-0 flex-wrap items-center gap-2">
        <ChevronDown
          aria-hidden="true"
          className="size-4 shrink-0 text-slate-500 transition group-open:rotate-180"
        />
        <span className="rounded bg-blue-50 px-2 py-1 font-mono text-xs font-semibold text-blue-800">
          #{props.index + 1}
        </span>
        <code className="max-w-48 truncate rounded bg-white px-1.5 py-0.5 text-xs font-semibold text-slate-800 shadow-sm">
          {props.field.name || 'unnamed'}
        </code>
        <span className="rounded bg-blue-50 px-1.5 py-0.5 text-xs font-medium text-blue-800">
          {props.field.type}
        </span>
        <span className="rounded bg-white px-1.5 py-0.5 text-xs font-medium text-slate-600 shadow-sm">
          {props.field.mode}
        </span>
      </div>
      <FieldActions {...props} />
    </summary>
  );
}

function FieldActions(props: FieldCardProps) {
  return (
    <div
      className="flex shrink-0 items-center gap-1"
      onClick={(event) => event.stopPropagation()}
    >
      <button
        aria-label={`Move field ${props.index + 1} up`}
        className="icn-button-secondary size-8 p-0"
        disabled={props.index === 0}
        onClick={() => props.onMove(-1)}
        title="Move up"
        type="button"
      >
        <ArrowUp aria-hidden="true" className="size-4" />
      </button>
      <button
        aria-label={`Move field ${props.index + 1} down`}
        className="icn-button-secondary size-8 p-0"
        disabled={props.index === props.total - 1}
        onClick={() => props.onMove(1)}
        title="Move down"
        type="button"
      >
        <ArrowDown aria-hidden="true" className="size-4" />
      </button>
      <button
        aria-label={`Delete field ${props.index + 1}`}
        className="icn-button-secondary size-8 p-0 text-red-700 hover:bg-red-50 hover:text-red-800"
        onClick={props.onDelete}
        title="Delete field"
        type="button"
      >
        <Trash2 aria-hidden="true" className="size-4" />
      </button>
    </div>
  );
}

type CommonControlsProps = {
  duplicateName: boolean;
  field: ResourceTemplateField;
  onChange: (field: ResourceTemplateField) => void;
  onPatch: (value: Partial<ResourceTemplateField>) => void;
};

function CommonFieldControls(props: CommonControlsProps) {
  return (
    <>
      <div className="grid gap-3 md:grid-cols-3">
        <NameControl {...props} />
        <TypeControl {...props} />
        <ModeControl {...props} />
      </div>
      <MetadataControls {...props} />
    </>
  );
}

function NameControl(props: CommonControlsProps) {
  return (
    <label>
      <span className="icn-label">
        Name
        <RequiredMark />
      </span>
      <input
        aria-invalid={props.duplicateName}
        className="icn-input font-mono"
        onChange={(event) => props.onPatch({ name: event.target.value })}
        pattern="[A-Za-z_][A-Za-z0-9_]*"
        required
        title="Start with a letter or underscore; use only letters, digits, and underscores."
        value={props.field.name}
      />
    </label>
  );
}

function TypeControl(props: CommonControlsProps) {
  return (
    <label>
      <span className="icn-label">
        Type
        <RequiredMark />
      </span>
      <select
        className="icn-input"
        onChange={(event) =>
          props.onChange(
            changeResourceTemplateFieldType(
              props.field,
              event.target.value as FieldType,
            ),
          )
        }
        value={props.field.type}
      >
        {fieldTypes.map((option) => (
          <option key={option.value} value={option.value}>
            {option.label}
          </option>
        ))}
      </select>
    </label>
  );
}

function ModeControl(props: CommonControlsProps) {
  return (
    <label>
      <span className="icn-label">
        Mode
        <RequiredMark />
      </span>
      <select
        className="icn-input"
        onChange={(event) =>
          props.onChange(
            changeResourceTemplateFieldMode(
              props.field,
              event.target.value as FieldMode,
            ),
          )
        }
        value={props.field.mode}
      >
        {fieldModes.map((option) => (
          <option key={option.value} value={option.value}>
            {option.label}
          </option>
        ))}
      </select>
    </label>
  );
}

function MetadataControls(props: CommonControlsProps) {
  return (
    <div className="mt-3 grid gap-3 md:grid-cols-2">
      <label>
        <span className="icn-label">
          Verbose name{' '}
          <span className="font-normal text-slate-500">(optional)</span>
        </span>
        <input
          className="icn-input"
          onChange={(event) =>
            props.onPatch({ verbose_name: optionalText(event.target.value) })
          }
          placeholder="Shown to users instead of the field name"
          value={props.field.verbose_name ?? ''}
        />
      </label>
      <label>
        <span className="icn-label">
          Description{' '}
          <span className="font-normal text-slate-500">(optional)</span>
        </span>
        <textarea
          className="icn-input min-h-10 resize-y"
          onChange={(event) =>
            props.onPatch({ description: optionalText(event.target.value) })
          }
          placeholder="Help users understand what value to provide"
          rows={1}
          value={props.field.description ?? ''}
        />
      </label>
    </div>
  );
}

type TypeOptionsProps = {
  currentTemplateId?: number;
  field: ResourceTemplateField;
  infraId: number;
  onPatch: (value: Partial<ResourceTemplateField>) => void;
};

function TypeOptions(props: TypeOptionsProps) {
  const options = { field: props.field, onPatch: props.onPatch };
  if (props.field.type === 'string') return <StringOptions {...options} />;
  if (props.field.type === 'number') return <NumberOptions {...options} />;
  if (props.field.type === 'boolean') return <BooleanOptions {...options} />;
  if (props.field.type === 'provider') {
    return <ProviderOptions {...options} infraId={props.infraId} />;
  }
  return (
    <BlockOptions
      {...options}
      currentTemplateId={props.currentTemplateId}
      infraId={props.infraId}
    />
  );
}

type OptionsProps = Pick<TypeOptionsProps, 'field' | 'onPatch'>;

function StringOptions({ field, onPatch }: OptionsProps) {
  return (
    <div className="mt-4 space-y-4 border-t border-slate-200 pt-4">
      <StringDefault field={field} onPatch={onPatch} />
      {field.mode !== 'hidden' ? (
        <>
          <label>
            <span className="icn-label">
              Regular expression{' '}
              <span className="font-normal text-slate-500">(optional)</span>
            </span>
            <input
              className="icn-input font-mono"
              onChange={(event) =>
                onPatch({
                  choices: event.target.value ? undefined : field.choices,
                  regex: optionalText(event.target.value),
                })
              }
              placeholder="^[a-z]+$"
              value={field.regex ?? ''}
            />
          </label>
          {!field.regex ? (
            <ChoiceEditor field={field} onPatch={onPatch} />
          ) : null}
        </>
      ) : null}
    </div>
  );
}

function StringDefault({ field, onPatch }: OptionsProps) {
  const hasDefault = typeof field.default === 'string';
  return (
    <div className="grid gap-4 md:grid-cols-2">
      <label className="flex items-center gap-2 self-end pb-2 text-sm text-slate-700">
        <input
          checked={hasDefault}
          onChange={(event) =>
            onPatch({ default: event.target.checked ? '' : undefined })
          }
          type="checkbox"
        />
        Set a default value
      </label>
      <label>
        <span className="icn-label">Default value</span>
        <input
          className="icn-input"
          disabled={!hasDefault}
          onChange={(event) => onPatch({ default: event.target.value })}
          value={hasDefault ? (field.default as string) : ''}
        />
      </label>
    </div>
  );
}

function ChoiceEditor({ field, onPatch }: OptionsProps) {
  const choices = field.choices ?? [];
  const replace = (index: number, value: string) =>
    onPatch({
      choices: choices.map((choice, i) => (i === index ? value : choice)),
    });
  const remove = (index: number) => {
    const next = choices.filter((_, i) => i !== index);
    onPatch({ choices: next.length ? next : undefined });
  };
  return (
    <div>
      <div className="mb-2 flex items-center justify-between gap-3">
        <span className="text-sm font-medium text-slate-800">
          Choices <span className="font-normal text-slate-500">(optional)</span>
        </span>
        <button
          className="icn-button-secondary px-2 py-1"
          onClick={() =>
            onPatch({ choices: [...choices, ''], regex: undefined })
          }
          type="button"
        >
          <Plus aria-hidden="true" className="size-3.5" /> Add choice
        </button>
      </div>
      <div className="space-y-2">
        {choices.map((choice, index) => (
          <div className="flex gap-2" key={index}>
            <input
              aria-label={`Choice ${index + 1}`}
              className="icn-input"
              onChange={(event) => replace(index, event.target.value)}
              required
              value={choice}
            />
            <button
              aria-label={`Delete choice ${index + 1}`}
              className="icn-button-secondary p-2"
              onClick={() => remove(index)}
              type="button"
            >
              <Trash2 aria-hidden="true" className="size-4" />
            </button>
          </div>
        ))}
      </div>
    </div>
  );
}

function NumberOptions({ field, onPatch }: OptionsProps) {
  const input = (label: string, key: 'default' | 'max' | 'min') => (
    <label>
      <span className="icn-label">
        {label} <span className="font-normal text-slate-500">(optional)</span>
      </span>
      <input
        className="icn-input"
        onChange={(event) =>
          onPatch({ [key]: optionalNumber(event.target.value) })
        }
        step="any"
        type="number"
        value={typeof field[key] === 'number' ? field[key] : ''}
      />
    </label>
  );
  return (
    <div className="mt-4 grid gap-4 border-t border-slate-200 pt-4 md:grid-cols-3">
      {input('Default value', 'default')}
      {field.mode !== 'hidden' ? input('Minimum', 'min') : null}
      {field.mode !== 'hidden' ? input('Maximum', 'max') : null}
    </div>
  );
}

function BooleanOptions({ field, onPatch }: OptionsProps) {
  const value = typeof field.default === 'boolean' ? String(field.default) : '';
  return (
    <label className="mt-4 block border-t border-slate-200 pt-4 md:max-w-xs">
      <span className="icn-label">
        Default value{' '}
        <span className="font-normal text-slate-500">(optional)</span>
      </span>
      <select
        className="icn-input"
        onChange={(event) =>
          onPatch({
            default:
              event.target.value === ''
                ? undefined
                : event.target.value === 'true',
          })
        }
        value={value}
      >
        <option value="">No default</option>
        <option value="true">True</option>
        <option value="false">False</option>
      </select>
    </label>
  );
}

function ProviderOptions({
  field,
  infraId,
  onPatch,
}: OptionsProps & { infraId: number }) {
  return (
    <div className="mt-4 grid gap-4 border-t border-slate-200 pt-4 md:grid-cols-2">
      <RelationSelect
        label="Provider type"
        infraId={infraId}
        onChange={(value) => onPatch({ provider_type: value })}
        placeholder="Select a provider type"
        type="provider-type"
        value={field.provider_type}
      />
      <label>
        <span className="icn-label">
          Provider alias{' '}
          <span className="font-normal text-slate-500">(optional)</span>
        </span>
        <input
          className="icn-input font-mono"
          onChange={(event) => onPatch({ provider_alias: event.target.value })}
          pattern="[A-Za-z_][A-Za-z0-9_]*"
          placeholder="primary"
          value={field.provider_alias ?? ''}
        />
      </label>
    </div>
  );
}

function BlockOptions({
  currentTemplateId,
  field,
  infraId,
  onPatch,
}: OptionsProps & { currentTemplateId?: number; infraId: number }) {
  return (
    <div className="mt-4 grid gap-4 border-t border-slate-200 pt-4 md:grid-cols-2">
      <RelationSelect
        currentTemplateId={currentTemplateId}
        infraId={infraId}
        label="Resource template"
        onChange={(value) => onPatch({ block_template: value })}
        placeholder="Select a resource template"
        type="block-template"
        value={field.block_template}
      />
      <label>
        <span className="icn-label">
          Block accessor
          <RequiredMark />
        </span>
        <input
          className="icn-input font-mono"
          onChange={(event) => onPatch({ block_accessor: event.target.value })}
          pattern="[A-Za-z_][A-Za-z0-9_]*(\.[A-Za-z_][A-Za-z0-9_]*)*"
          placeholder="output.name"
          required
          value={field.block_accessor ?? ''}
        />
      </label>
    </div>
  );
}

type RelationSelectProps = {
  currentTemplateId?: number;
  infraId: number;
  label: string;
  onChange: (value: number | undefined) => void;
  placeholder: string;
  type: 'block-template' | 'provider-type';
  value?: number;
};

function RelationSelect(props: RelationSelectProps) {
  return (
    <label>
      <span className="icn-label">
        {props.label}
        <RequiredMark />
      </span>
      <EntityPicker
        aria-label={props.label}
        loadOptions={async (query, page, signal) => {
          const params = {
            page,
            size: ENTITY_PICKER_PAGE_SIZE,
            q: query,
            sort: 'name',
          };
          const result =
            props.type === 'provider-type'
              ? await listProviderTypes(props.infraId, params, signal)
              : await listBlockTemplates(props.infraId, params, signal);
          return {
            ...toEntityPage(result, (item) => ({
              value: item.id!,
              label: item.name ?? '',
            })),
            options: (result.items ?? [])
              .filter((item) => item.id !== props.currentTemplateId)
              .map((item) => ({ value: item.id!, label: item.name ?? '' })),
          };
        }}
        onValueChange={props.onChange}
        placeholder={props.placeholder}
        queryKey={[
          'infras',
          props.infraId,
          props.type,
          props.currentTemplateId ?? 0,
        ]}
        required
        selectedOption={
          props.value
            ? { value: props.value, label: `${props.label} #${props.value}` }
            : undefined
        }
        value={props.value}
      />
    </label>
  );
}

function fieldDetails(field: ResourceTemplateField): [string, string][] {
  const details: [string, string][] = [];
  if (field.type === 'string') {
    if (typeof field.default === 'string')
      details.push(['Default', field.default]);
    if (field.regex) details.push(['Regular expression', field.regex]);
    if (field.choices?.length)
      details.push(['Choices', field.choices.join(', ')]);
  } else if (field.type === 'number') {
    if (typeof field.default === 'number')
      details.push(['Default', String(field.default)]);
    if (field.min !== undefined) details.push(['Minimum', String(field.min)]);
    if (field.max !== undefined) details.push(['Maximum', String(field.max)]);
  } else if (field.type === 'boolean' && typeof field.default === 'boolean') {
    details.push(['Default', String(field.default)]);
  } else if (field.type === 'provider') {
    details.push(['Provider type', `#${field.provider_type}`]);
    if (field.provider_alias)
      details.push(['Provider alias', field.provider_alias]);
  } else if (field.type === 'block') {
    details.push(['Resource template', `#${field.block_template}`]);
    details.push(['Block accessor', field.block_accessor ?? '—']);
  }
  return details;
}

export function TemplateFieldsView({
  fields,
}: {
  fields: ResourceTemplateField[];
}) {
  if (fields.length === 0) {
    return (
      <p className="p-5 text-sm text-slate-600">
        This template has no form fields.
      </p>
    );
  }
  return (
    <div className="grid gap-4 p-5">
      {fields.map((field, index) => (
        <FieldSummary
          field={field}
          index={index}
          key={`${field.name}-${index}`}
        />
      ))}
    </div>
  );
}

function FieldSummary({
  field,
  index,
}: {
  field: ResourceTemplateField;
  index: number;
}) {
  const details = fieldDetails(field);
  return (
    <article className="relative rounded-lg border-2 border-blue-300 py-4 pr-4 pl-16">
      <span className="absolute top-4 left-4 rounded bg-blue-50 px-2 py-1 font-mono text-xs font-semibold text-blue-800">
        #{index + 1}
      </span>
      <div className="flex flex-wrap items-start justify-between gap-2">
        <div>
          <h3 className="font-semibold text-slate-900">
            {field.verbose_name || field.name}
          </h3>
          <code className="text-xs text-slate-500">{field.name}</code>
        </div>
        <div className="flex gap-1.5 text-xs font-medium">
          <span className="rounded bg-blue-50 px-2 py-1 text-blue-800">
            {field.type}
          </span>
          <span className="rounded bg-slate-100 px-2 py-1 text-slate-700">
            {field.mode}
          </span>
        </div>
      </div>
      {field.description ? (
        <p className="mt-3 text-sm text-slate-600">{field.description}</p>
      ) : null}
      {details.length ? <FieldDetailList details={details} /> : null}
    </article>
  );
}

function FieldDetailList({ details }: { details: [string, string][] }) {
  return (
    <dl className="mt-4 grid grid-cols-[max-content_1fr] gap-x-4 gap-y-2 text-sm">
      {details.map(([label, value]) => (
        <div className="contents" key={label}>
          <dt className="font-medium text-slate-600">{label}</dt>
          <dd className="break-all text-slate-900">{value}</dd>
        </div>
      ))}
    </dl>
  );
}
