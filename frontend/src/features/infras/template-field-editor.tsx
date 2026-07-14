import { ArrowDown, ArrowUp, Plus, Trash2 } from 'lucide-react';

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
import type { BlockTemplate, ProviderType } from '../../api/types';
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
  blockTemplates: BlockTemplate[];
  fields: ResourceTemplateField[];
  onChange: (fields: ResourceTemplateField[]) => void;
  providerTypes: ProviderType[];
};

function optionalText(value: string): string | undefined {
  return value || undefined;
}

function optionalNumber(value: string): number | undefined {
  return value === '' ? undefined : Number(value);
}

export function TemplateFieldEditor(props: EditorProps) {
  const duplicates = duplicateFieldNames(props.fields);

  function replace(index: number, field: ResourceTemplateField) {
    props.onChange(props.fields.map((item, i) => (i === index ? field : item)));
  }

  function move(index: number, offset: -1 | 1) {
    const next = [...props.fields];
    [next[index], next[index + offset]] = [next[index + offset], next[index]];
    props.onChange(next);
  }

  return (
    <section aria-labelledby="template-fields-heading" className="space-y-3">
      <EditorHeader
        onAdd={() =>
          props.onChange([...props.fields, newResourceTemplateField()])
        }
      />
      {props.fields.length === 0 ? (
        <p className="rounded-md border border-dashed border-slate-300 p-5 text-center text-sm text-slate-600">
          No form fields. Add one when this resource needs user-supplied values.
        </p>
      ) : null}
      {props.fields.map((field, index) => (
        <FieldCard
          blockTemplates={props.blockTemplates}
          duplicateName={duplicates.has(field.name)}
          field={field}
          index={index}
          key={index}
          onChange={(next) => replace(index, next)}
          onDelete={() =>
            props.onChange(props.fields.filter((_, i) => i !== index))
          }
          onMove={(offset) => move(index, offset)}
          providerTypes={props.providerTypes}
          total={props.fields.length}
        />
      ))}
      {duplicates.size > 0 ? (
        <p className="text-sm text-red-700" role="alert">
          Field names must be unique: {[...duplicates].join(', ')}.
        </p>
      ) : null}
    </section>
  );
}

function EditorHeader({ onAdd }: { onAdd: () => void }) {
  return (
    <div className="flex flex-wrap items-center justify-between gap-3">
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
      <button className="icn-button-secondary" onClick={onAdd} type="button">
        <Plus aria-hidden="true" className="size-4" />
        Add field
      </button>
    </div>
  );
}

type FieldCardProps = {
  blockTemplates: BlockTemplate[];
  duplicateName: boolean;
  field: ResourceTemplateField;
  index: number;
  onChange: (field: ResourceTemplateField) => void;
  onDelete: () => void;
  onMove: (offset: -1 | 1) => void;
  providerTypes: ProviderType[];
  total: number;
};

function FieldCard(props: FieldCardProps) {
  const patch = (value: Partial<ResourceTemplateField>) =>
    props.onChange({ ...props.field, ...value });
  return (
    <fieldset className="rounded-lg border border-slate-300 bg-slate-50/60 p-4">
      <legend className="sr-only">Field {props.index + 1}</legend>
      <div className="mb-4 flex items-center justify-between gap-3">
        <div className="flex items-center gap-2">
          <span className="font-semibold text-slate-900">
            Field {props.index + 1}
          </span>
          <code className="rounded bg-slate-200 px-1.5 py-0.5 text-xs">
            {props.field.name || 'unnamed'}
          </code>
        </div>
        <FieldActions {...props} />
      </div>
      <CommonFieldControls
        duplicateName={props.duplicateName}
        field={props.field}
        onChange={props.onChange}
        onPatch={patch}
      />
      <TypeOptions
        blockTemplates={props.blockTemplates}
        field={props.field}
        onPatch={patch}
        providerTypes={props.providerTypes}
      />
    </fieldset>
  );
}

function FieldActions(props: FieldCardProps) {
  return (
    <div className="flex items-center gap-1">
      <button
        aria-label={`Move field ${props.index + 1} up`}
        className="icn-button-secondary p-2"
        disabled={props.index === 0}
        onClick={() => props.onMove(-1)}
        title="Move up"
        type="button"
      >
        <ArrowUp aria-hidden="true" className="size-4" />
      </button>
      <button
        aria-label={`Move field ${props.index + 1} down`}
        className="icn-button-secondary p-2"
        disabled={props.index === props.total - 1}
        onClick={() => props.onMove(1)}
        title="Move down"
        type="button"
      >
        <ArrowDown aria-hidden="true" className="size-4" />
      </button>
      <button
        aria-label={`Delete field ${props.index + 1}`}
        className="icn-button-danger p-2"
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
      <div className="grid gap-4 md:grid-cols-3">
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
    <div className="mt-4 grid gap-4 md:grid-cols-3">
      <label className="md:col-span-2">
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
      <label className="md:col-span-3">
        <span className="icn-label">
          Description{' '}
          <span className="font-normal text-slate-500">(optional)</span>
        </span>
        <textarea
          className="icn-input min-h-20 resize-y"
          onChange={(event) =>
            props.onPatch({ description: optionalText(event.target.value) })
          }
          placeholder="Help users understand what value to provide"
          value={props.field.description ?? ''}
        />
      </label>
    </div>
  );
}

type TypeOptionsProps = {
  blockTemplates: BlockTemplate[];
  field: ResourceTemplateField;
  onPatch: (value: Partial<ResourceTemplateField>) => void;
  providerTypes: ProviderType[];
};

function TypeOptions(props: TypeOptionsProps) {
  const options = { field: props.field, onPatch: props.onPatch };
  if (props.field.type === 'string') return <StringOptions {...options} />;
  if (props.field.type === 'number') return <NumberOptions {...options} />;
  if (props.field.type === 'boolean') return <BooleanOptions {...options} />;
  if (props.field.type === 'provider') {
    return <ProviderOptions {...options} providerTypes={props.providerTypes} />;
  }
  return <BlockOptions {...options} blockTemplates={props.blockTemplates} />;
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
  onPatch,
  providerTypes,
}: OptionsProps & { providerTypes: ProviderType[] }) {
  return (
    <div className="mt-4 grid gap-4 border-t border-slate-200 pt-4 md:grid-cols-2">
      <RelationSelect
        label="Provider type"
        onChange={(value) => onPatch({ provider_type: value })}
        options={providerTypes}
        placeholder="Select a provider type"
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
  field,
  onPatch,
  blockTemplates,
}: OptionsProps & { blockTemplates: BlockTemplate[] }) {
  return (
    <div className="mt-4 grid gap-4 border-t border-slate-200 pt-4 md:grid-cols-2">
      <RelationSelect
        label="Resource template"
        onChange={(value) => onPatch({ block_template: value })}
        options={blockTemplates}
        placeholder="Select a resource template"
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
  label: string;
  onChange: (value: number | undefined) => void;
  options: { id?: number; name?: string }[];
  placeholder: string;
  value?: number;
};

function RelationSelect(props: RelationSelectProps) {
  const missing =
    props.value && !props.options.some((item) => item.id === props.value);
  return (
    <label>
      <span className="icn-label">
        {props.label}
        <RequiredMark />
      </span>
      <select
        className="icn-input"
        onChange={(event) => props.onChange(optionalNumber(event.target.value))}
        required
        value={props.value ?? ''}
      >
        <option value="">{props.placeholder}</option>
        {missing ? (
          <option value={props.value}>
            {props.label} #{props.value}
          </option>
        ) : null}
        {props.options.map((item) => (
          <option key={item.id} value={item.id}>
            {item.name}
          </option>
        ))}
      </select>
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
    <div className="grid gap-4 p-5 lg:grid-cols-2">
      {fields.map((field, index) => (
        <FieldSummary field={field} key={`${field.name}-${index}`} />
      ))}
    </div>
  );
}

function FieldSummary({ field }: { field: ResourceTemplateField }) {
  const details = fieldDetails(field);
  return (
    <article className="rounded-lg border border-slate-200 p-4">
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
