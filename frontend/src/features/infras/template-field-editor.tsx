import { useEffect, useRef, useState } from 'react';
import { useQuery } from '@tanstack/react-query';

import { ArrowDown, ArrowUp, ChevronDown, Plus, Trash2 } from 'lucide-react';

import type {
  ArrayItemSchema,
  FieldMode,
  FieldType,
  BlockTemplateField,
  FormField,
  ScalarFieldType,
} from '../../api/template-fields';
import {
  changeBlockTemplateFieldMode,
  changeBlockTemplateFieldType,
  contextFieldsValid,
  duplicateFieldNames,
  fieldSchemasValid,
  arrayItemSchema,
  newBlockTemplateField,
  newSubField,
} from '../../api/template-fields';
import {
  ENTITY_PICKER_PAGE_SIZE,
  EntityPicker,
  toEntityPage,
} from '../../components/entity-picker';
import {
  findBlockTemplateBrief,
  findProviderTypeBrief,
  listBlockTemplates,
  listProviderTypes,
} from './api';
import { RequiredMark } from './shared';

const fieldTypes: { label: string; value: FieldType }[] = [
  { label: 'String', value: 'string' },
  { label: 'Number', value: 'number' },
  { label: 'Boolean', value: 'boolean' },
  { label: 'Object', value: 'object' },
  { label: 'Array', value: 'array' },
  { label: 'Provider', value: 'provider' },
  { label: 'Block', value: 'block' },
  { label: 'Context', value: 'context' },
];

const scalarFieldTypes: { label: string; value: ScalarFieldType }[] = [
  { label: 'String', value: 'string' },
  { label: 'Number', value: 'number' },
  { label: 'Boolean', value: 'boolean' },
];

const fieldModes: { label: string; value: FieldMode }[] = [
  { label: 'Required', value: 'required' },
  { label: 'Optional', value: 'optional' },
  { label: 'Internal', value: 'internal' },
];

type EditorProps = {
  currentTemplateId?: number;
  fields: BlockTemplateField[];
  infraId: number;
  onChange: (fields: BlockTemplateField[]) => void;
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
  const validSchemas = fieldSchemasValid(props.fields);
  const validContext = contextFieldsValid(props.fields);

  function replace(index: number, field: BlockTemplateField) {
    props.onChange(props.fields.map((item, i) => (i === index ? field : item)));
  }

  function move(index: number, offset: -1 | 1) {
    const next = [...props.fields];
    [next[index], next[index + offset]] = [next[index + offset], next[index]];
    props.onChange(next);
  }

  function add() {
    setAddedIndex(props.fields.length);
    props.onChange([...props.fields, newBlockTemplateField()]);
  }

  return (
    <section
      aria-labelledby="template-fields-heading"
      className="w-full max-w-6xl space-y-2"
    >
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
      {!validSchemas ? (
        <p className="text-sm text-red-700" role="alert">
          Object schemas and arrays of objects must each contain at least one
          uniquely named subfield.
        </p>
      ) : null}
      {!validContext ? (
        <p className="text-sm text-red-700" role="alert">
          Only one context field is allowed per block template.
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
        Fields appear in this order when users configure a block.
      </p>
    </div>
  );
}

type FieldCardProps = {
  currentTemplateId?: number;
  duplicateName: boolean;
  field: BlockTemplateField;
  focusOnMount: boolean;
  index: number;
  infraId: number;
  onChange: (field: BlockTemplateField) => void;
  onDelete: () => void;
  onMove: (offset: -1 | 1) => void;
  total: number;
};

function FieldCard(props: FieldCardProps) {
  const cardRef = useRef<HTMLDetailsElement>(null);
  const { focusOnMount } = props;
  const patch = (value: Partial<BlockTemplateField>) =>
    props.onChange({ ...props.field, ...value });

  useEffect(() => {
    if (!focusOnMount) return;
    if (cardRef.current) cardRef.current.open = true;
    cardRef.current?.scrollIntoView({ block: 'center' });
    cardRef.current?.querySelector<HTMLInputElement>('input')?.focus();
  }, [focusOnMount]);

  return (
    <details
      className="group rounded-lg border-2 border-slate-300 bg-white shadow-sm open:border-blue-300 open:shadow-md"
      ref={cardRef}
    >
      <FieldCardHeader {...props} />
      <fieldset
        className="border-t-2 border-slate-200 p-5"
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
          onPatch={(value) =>
            props.onChange({ ...props.field, ...value, mode: props.field.mode })
          }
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
  field: BlockTemplateField;
  onChange: (field: BlockTemplateField) => void;
  onPatch: (value: Partial<BlockTemplateField>) => void;
};

function CommonFieldControls(props: CommonControlsProps) {
  return (
    <section>
      <h4 className="mb-3 text-sm font-semibold text-slate-900">
        Common fields
      </h4>
      <div className="grid gap-4 md:grid-cols-12">
        <div className="md:col-span-6">
          <NameControl {...props} />
        </div>
        <div className="md:col-span-3">
          <TypeControl {...props} />
        </div>
        <div className="md:col-span-3">
          <ModeControl {...props} />
        </div>
      </div>
      {props.field.type === 'context' ? null : <MetadataControls {...props} />}
      {props.field.type === 'string' ? (
        <label className="mt-4 inline-flex items-center gap-2 text-sm text-slate-700">
          <input
            checked={props.field.secret === true}
            onChange={(event) =>
              props.onPatch({ secret: event.target.checked || undefined })
            }
            type="checkbox"
          />
          Secret value
        </label>
      ) : null}
    </section>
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
        placeholder="IaC engine variable name"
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
            changeBlockTemplateFieldType(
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
        disabled={props.field.type === 'context'}
        onChange={(event) =>
          props.onChange(
            changeBlockTemplateFieldMode(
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
    <div className="mt-4 grid gap-4 md:grid-cols-12">
      <label className="md:col-span-6">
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
      <label className="md:col-span-6">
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
  field: FormField;
  infraId: number;
  onPatch: (value: Partial<FormField>) => void;
};

function TypeOptions(props: TypeOptionsProps) {
  const options = { field: props.field, onPatch: props.onPatch };
  let controls;
  if (props.field.type === 'string') controls = <StringOptions {...options} />;
  else if (props.field.type === 'number')
    controls = <NumberOptions {...options} />;
  else if (props.field.type === 'boolean')
    controls = <BooleanOptions {...options} />;
  else if (props.field.type === 'object')
    controls = (
      <NestedSchemaEditor
        fields={props.field.schema ?? []}
        onChange={(schema) => props.onPatch({ schema })}
      />
    );
  else if (props.field.type === 'array')
    controls = <ArrayOptions field={props.field} onPatch={props.onPatch} />;
  if (props.field.type === 'provider') {
    controls = <ProviderOptions {...options} infraId={props.infraId} />;
  } else if (props.field.type === 'block') {
    controls = (
      <BlockOptions
        {...options}
        currentTemplateId={props.currentTemplateId}
        infraId={props.infraId}
      />
    );
  } else if (props.field.type === 'context') {
    controls = <ContextOptions />;
  }

  return (
    <section className="mt-5 border-t border-slate-200 pt-4">
      <h4 className="mb-3 text-sm font-semibold text-slate-900">
        {fieldTypes.find(({ value }) => value === props.field.type)?.label}{' '}
        options
      </h4>
      {controls}
    </section>
  );
}

type OptionsProps = Pick<TypeOptionsProps, 'field' | 'onPatch'> & {
  noDefault?: boolean;
};

function NestedSchemaEditor({
  fields,
  onChange,
}: {
  fields: FormField[];
  onChange: (fields: FormField[]) => void;
}) {
  const duplicates = duplicateFieldNames(fields);
  const replace = (index: number, field: FormField) =>
    onChange(fields.map((item, i) => (i === index ? field : item)));
  return (
    <div className="space-y-3">
      <p className="text-xs text-slate-600">
        Nested fields support strings, numbers, and booleans. They cannot be
        internal or secret fields.
      </p>
      {fields.length === 0 ? (
        <p className="rounded-md border border-dashed border-slate-300 p-3 text-sm text-slate-600">
          Add at least one subfield.
        </p>
      ) : null}
      {fields.map((field, index) => (
        <NestedFieldEditor
          duplicateName={duplicates.has(field.name)}
          field={field}
          index={index}
          key={index}
          onMove={(offset) => {
            const next = [...fields];
            [next[index], next[index + offset]] = [
              next[index + offset],
              next[index],
            ];
            onChange(next);
          }}
          onChange={(next) => replace(index, next)}
          onDelete={() => onChange(fields.filter((_, i) => i !== index))}
          total={fields.length}
        />
      ))}
      {duplicates.size > 0 ? (
        <p className="text-sm text-red-700" role="alert">
          Subfield names must be unique: {[...duplicates].join(', ')}.
        </p>
      ) : null}
      <button
        className="icn-button-secondary"
        onClick={() => onChange([...fields, newSubField()])}
        type="button"
      >
        <Plus aria-hidden="true" className="size-4" /> Add subfield
      </button>
    </div>
  );
}

function NestedFieldEditor({
  field,
  index,
  duplicateName,
  onMove,
  onChange,
  onDelete,
  total,
}: {
  field: FormField;
  index: number;
  duplicateName: boolean;
  onMove: (offset: -1 | 1) => void;
  onChange: (field: FormField) => void;
  onDelete: () => void;
  total: number;
}) {
  const patch = (value: Partial<FormField>) => onChange({ ...field, ...value });
  const replaceType = (type: ScalarFieldType) =>
    onChange({
      ...newSubField(type),
      name: field.name,
      mode: field.mode === 'required' ? 'required' : 'optional',
      verbose_name: field.verbose_name,
      description: field.description,
    });
  const options: OptionsProps = { field, onPatch: patch };
  return (
    <div className="space-y-3 rounded-md border border-slate-200 bg-slate-50 p-3">
      <div className="grid gap-3 md:grid-cols-12">
        <label className="md:col-span-4">
          <span className="icn-label">Subfield name</span>
          <input
            aria-invalid={duplicateName}
            className="icn-input font-mono"
            onChange={(event) => patch({ name: event.target.value })}
            pattern="[A-Za-z_][A-Za-z0-9_]*"
            required
            value={field.name}
          />
        </label>
        <label className="md:col-span-2">
          <span className="icn-label">Type</span>
          <select
            className="icn-input"
            onChange={(event) =>
              replaceType(event.target.value as ScalarFieldType)
            }
            value={field.type}
          >
            {scalarFieldTypes.map((option) => (
              <option key={option.value} value={option.value}>
                {option.label}
              </option>
            ))}
          </select>
        </label>
        <label className="md:col-span-2">
          <span className="icn-label">Mode</span>
          <select
            className="icn-input"
            onChange={(event) => patch({ mode: event.target.value })}
            value={field.mode === 'required' ? 'required' : 'optional'}
          >
            <option value="required">Required</option>
            <option value="optional">Optional</option>
          </select>
        </label>
        <div className="flex items-end gap-1 md:col-span-4">
          <button
            aria-label={`Move subfield ${index + 1} up`}
            className="icn-button-secondary size-9 p-0"
            disabled={index === 0}
            onClick={() => onMove(-1)}
            type="button"
          >
            <ArrowUp aria-hidden="true" className="size-4" />
          </button>
          <button
            aria-label={`Move subfield ${index + 1} down`}
            className="icn-button-secondary size-9 p-0"
            disabled={index === total - 1}
            onClick={() => onMove(1)}
            type="button"
          >
            <ArrowDown aria-hidden="true" className="size-4" />
          </button>
          <button
            aria-label={`Delete subfield ${index + 1}`}
            className="icn-button-secondary size-9 p-0 text-red-700"
            onClick={onDelete}
            type="button"
          >
            <Trash2 aria-hidden="true" className="size-4" />
          </button>
        </div>
      </div>
      <div className="grid gap-3 md:grid-cols-2">
        <label>
          <span className="icn-label">Verbose name (optional)</span>
          <input
            className="icn-input"
            onChange={(event) =>
              patch({ verbose_name: optionalText(event.target.value) })
            }
            value={field.verbose_name ?? ''}
          />
        </label>
        <label>
          <span className="icn-label">Description (optional)</span>
          <input
            className="icn-input"
            onChange={(event) =>
              patch({ description: optionalText(event.target.value) })
            }
            value={field.description ?? ''}
          />
        </label>
      </div>
      {field.type === 'string' ? <StringOptions {...options} /> : null}
      {field.type === 'number' ? <NumberOptions {...options} /> : null}
      {field.type === 'boolean' ? <BooleanOptions {...options} /> : null}
    </div>
  );
}

const arrayItemTypes: { label: string; value: ArrayItemSchema['type'] }[] = [
  ...scalarFieldTypes,
  { label: 'Object', value: 'object' },
];

function ArrayOptions({ field, onPatch }: OptionsProps) {
  const item = arrayItemSchema(field);
  const setItem = (next: ArrayItemSchema) => onPatch({ item_schema: next });
  const itemOptions: OptionsProps = {
    field: { ...item, mode: 'required', name: '' },
    noDefault: true,
    onPatch: (value) => {
      const next = { ...item, ...value } as ArrayItemSchema &
        Partial<FormField>;
      delete next.default;
      delete next.mode;
      delete next.name;
      setItem(next);
    },
  };
  return (
    <div className="space-y-3">
      <label className="block max-w-xs">
        <span className="icn-label">Item type</span>
        <select
          className="icn-input"
          onChange={(event) => {
            const type = event.target.value as ArrayItemSchema['type'];
            setItem(
              type === 'object' ? { type, schema: [newSubField()] } : { type },
            );
          }}
          value={item.type}
        >
          {arrayItemTypes.map((option) => (
            <option key={option.value} value={option.value}>
              {option.label}
            </option>
          ))}
        </select>
      </label>
      {item.type === 'object' ? (
        <NestedSchemaEditor
          fields={item.schema ?? []}
          onChange={(schema) => setItem({ ...item, schema })}
        />
      ) : null}
      {item.type === 'string' ? <StringOptions {...itemOptions} /> : null}
      {item.type === 'number' ? <NumberOptions {...itemOptions} /> : null}
    </div>
  );
}

function StringOptions({ field, noDefault, onPatch }: OptionsProps) {
  return (
    <div className="grid gap-4 md:grid-cols-12">
      {noDefault ? null : (
        <div className="md:col-span-6">
          <StringDefault field={field} onPatch={onPatch} />
        </div>
      )}
      {field.mode !== 'internal' ? (
        <>
          <label className="md:col-span-6">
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
            <div className="md:col-span-12">
              <ChoiceEditor field={field} onPatch={onPatch} />
            </div>
          ) : null}
        </>
      ) : null}
    </div>
  );
}

function StringDefault({ field, onPatch }: OptionsProps) {
  return (
    <label>
      <span className="icn-label">
        Default value{' '}
        <span className="font-normal text-slate-500">(optional)</span>
      </span>
      <input
        className="icn-input"
        onChange={(event) =>
          onPatch({ default: optionalText(event.target.value) })
        }
        value={typeof field.default === 'string' ? field.default : ''}
      />
    </label>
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

function NumberOptions({ field, noDefault, onPatch }: OptionsProps) {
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
        step={field.float ? 'any' : 1}
        type="number"
        value={typeof field[key] === 'number' ? field[key] : ''}
      />
    </label>
  );
  return (
    <div className="space-y-3">
      <div className="grid gap-4 md:grid-cols-12">
        {noDefault ? null : (
          <div className="md:col-span-4">
            {input('Default value', 'default')}
          </div>
        )}
        {field.mode !== 'internal' ? (
          <div className="md:col-span-4">{input('Minimum', 'min')}</div>
        ) : null}
        {field.mode !== 'internal' ? (
          <div className="md:col-span-4">{input('Maximum', 'max')}</div>
        ) : null}
      </div>
      <label className="inline-flex items-center gap-2 text-sm text-slate-700">
        <input
          checked={field.float === true}
          onChange={(event) =>
            onPatch({ float: event.target.checked || undefined })
          }
          type="checkbox"
        />
        Allow floating-point values
      </label>
    </div>
  );
}

function BooleanOptions({ field, onPatch }: OptionsProps) {
  const value = typeof field.default === 'boolean' ? String(field.default) : '';
  return (
    <label className="block md:max-w-xs">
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
    <div className="grid gap-4 md:grid-cols-12">
      <div className="md:col-span-6">
        <RelationSelect
          label="Provider type"
          infraId={infraId}
          onChange={(value) => onPatch({ provider_type: value })}
          placeholder="Select a provider type"
          type="provider-type"
          value={field.provider_type}
        />
      </div>
      <label className="md:col-span-6">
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
    <div className="grid gap-4 md:grid-cols-12">
      <div className="md:col-span-6">
        <RelationSelect
          currentTemplateId={currentTemplateId}
          infraId={infraId}
          label="Block template"
          onChange={(value) => onPatch({ block_template: value })}
          placeholder="Select a block template"
          type="block-template"
          value={field.block_template}
        />
      </div>
      <label className="md:col-span-6">
        <span className="icn-label">
          Block accessor
          <RequiredMark />
        </span>
        <input
          className="icn-input font-mono"
          onChange={(event) => onPatch({ block_accessor: event.target.value })}
          pattern="[A-Za-z_][A-Za-z0-9_]*(\.[A-Za-z_][A-Za-z0-9_]*)*"
          placeholder="name"
          required
          value={field.block_accessor ?? ''}
        />
      </label>
    </div>
  );
}

const inlineCodeClassName =
  'rounded bg-slate-100 px-1.5 py-0.5 font-mono text-xs text-slate-800';

function ContextOptions() {
  return (
    <p className="text-sm text-slate-600">
      InfraBuffet passes an object to the IaC module under the name of this
      field, with <code className={inlineCodeClassName}>block_name</code> and{' '}
      <code className={inlineCodeClassName}>deduplicator</code>. Users do not
      enter a value.
    </p>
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

function useRelationOption(
  type: RelationSelectProps['type'],
  infraId: number,
  value: number | undefined,
) {
  return useQuery({
    queryKey: ['infras', infraId, type, 'brief', value],
    queryFn: ({ signal }) =>
      type === 'provider-type'
        ? findProviderTypeBrief(infraId, value!, signal)
        : findBlockTemplateBrief(infraId, value!, signal),
    enabled: value !== undefined && infraId > 0,
    retry: false,
  });
}

function relationName(
  relation: ReturnType<typeof useRelationOption>,
  value: number | undefined,
  includeId = false,
): string {
  if (value === undefined) return '—';
  const name = relation.data
    ? (relation.data.name ?? 'Unnamed')
    : relation.isPending
      ? 'Loading…'
      : 'Unavailable';
  return includeId && relation.data ? `${name} (${value})` : name;
}

function RelationSelect(props: RelationSelectProps) {
  const selected = useRelationOption(props.type, props.infraId, props.value);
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
            ? {
                value: props.value,
                label: relationName(selected, props.value),
              }
            : undefined
        }
        value={props.value}
      />
    </label>
  );
}

function fieldDetails(field: FormField, relatedName = '—'): [string, string][] {
  const details: [string, string][] = [];
  if (field.type === 'string') {
    if (typeof field.default === 'string')
      details.push(['Default', field.default]);
    if (field.regex) details.push(['Regular expression', field.regex]);
    if (field.choices?.length)
      details.push(['Choices', field.choices.join(', ')]);
  } else if (field.type === 'number') {
    details.push(['Values', field.float ? 'Floating-point' : 'Integers only']);
    if (typeof field.default === 'number')
      details.push(['Default', String(field.default)]);
    if (field.min !== undefined) details.push(['Minimum', String(field.min)]);
    if (field.max !== undefined) details.push(['Maximum', String(field.max)]);
  } else if (field.type === 'boolean' && typeof field.default === 'boolean') {
    details.push(['Default', String(field.default)]);
  } else if (field.type === 'provider') {
    details.push(['Provider type', relatedName]);
    if (field.provider_alias)
      details.push(['Provider alias', field.provider_alias]);
  } else if (field.type === 'block') {
    details.push(['Block template', relatedName]);
    details.push(['Block accessor', field.block_accessor ?? '—']);
  } else if (field.type === 'context') {
    details.push(['Value', 'Block name and scope deduplicator']);
  }
  return details;
}

function RelationFieldDetails({
  field,
  infraId,
}: {
  field: BlockTemplateField;
  infraId: number;
}) {
  const type = field.type === 'provider' ? 'provider-type' : 'block-template';
  const value =
    field.type === 'provider' ? field.provider_type : field.block_template;
  const relation = useRelationOption(type, infraId, value);
  return (
    <FieldDetailList
      details={fieldDetails(field, relationName(relation, value, true))}
    />
  );
}

export function TemplateFieldsView({
  fields,
  infraId,
}: {
  fields: BlockTemplateField[];
  infraId: number;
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
          infraId={infraId}
          key={`${field.name}-${index}`}
        />
      ))}
    </div>
  );
}

function FieldSummary({
  field,
  index,
  infraId,
}: {
  field: BlockTemplateField;
  index: number;
  infraId: number;
}) {
  const details =
    field.type === 'provider' || field.type === 'block'
      ? []
      : fieldDetails(field);
  const item = field.type === 'array' ? arrayItemSchema(field) : undefined;
  const subfields =
    field.type === 'object'
      ? (field.schema ?? [])
      : item?.type === 'object'
        ? (item.schema ?? [])
        : undefined;
  const subfieldsTitle =
    field.type === 'object' ? 'Object subfields' : 'Object item schema';
  const arrayItemType = item?.type;
  const arrayItemLabel =
    arrayItemType === 'object' ? 'objects' : `${arrayItemType}s`;
  const itemDetails = item ? fieldDetails({ ...item, name: '' }) : [];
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
        <div className="flex flex-wrap gap-1.5 text-xs font-medium">
          <span className="rounded bg-blue-50 px-2 py-1 text-blue-800">
            {field.type}
          </span>
          {arrayItemType ? (
            <span className="rounded bg-violet-50 px-2 py-1 text-violet-800">
              items: {arrayItemLabel}
            </span>
          ) : null}
          <span className="rounded bg-slate-100 px-2 py-1 text-slate-700">
            {field.mode}
          </span>
          {field.secret ? (
            <span className="rounded bg-amber-50 px-2 py-1 text-amber-800">
              secret
            </span>
          ) : null}
        </div>
      </div>
      {field.description ? (
        <p className="mt-3 text-sm text-slate-600">{field.description}</p>
      ) : null}
      {field.type === 'provider' || field.type === 'block' ? (
        <RelationFieldDetails field={field} infraId={infraId} />
      ) : null}
      {details.length ? <FieldDetailList details={details} /> : null}
      {itemDetails.length ? (
        <FieldDetailList
          details={itemDetails.map(([label, value]) => [
            `Item ${label.toLowerCase()}`,
            value,
          ])}
        />
      ) : null}
      {subfields?.length ? (
        <NestedFieldSummary fields={subfields} title={subfieldsTitle} />
      ) : null}
    </article>
  );
}

function NestedFieldSummary({
  fields,
  title,
}: {
  fields: FormField[];
  title: string;
}) {
  return (
    <section className="mt-3 border-t border-slate-200 pt-2">
      <div className="flex items-center gap-2">
        <h4 className="text-xs font-semibold text-slate-600">{title}</h4>
        <span className="rounded-full bg-slate-100 px-1.5 py-0.5 text-[11px] font-medium text-slate-600">
          {fields.length}
        </span>
      </div>
      <div className="mt-1 divide-y divide-slate-200/80">
        {fields.map((field) => (
          <NestedFieldSummaryItem field={field} key={field.name} />
        ))}
      </div>
    </section>
  );
}

function NestedFieldSummaryItem({ field }: { field: FormField }) {
  const details = fieldDetails(field);
  const verboseName =
    field.verbose_name && field.verbose_name !== field.name
      ? field.verbose_name
      : undefined;
  return (
    <article className="py-1.5 first:pt-1 last:pb-1">
      <div className="grid grid-cols-[minmax(0,1fr)_auto_auto] items-center gap-x-2 gap-y-1">
        <div className="min-w-0">
          <span className="font-medium text-slate-800">
            {verboseName ?? field.name}
          </span>
          {verboseName ? (
            <code className="ml-1 text-xs text-slate-500">{field.name}</code>
          ) : null}
        </div>
        <span className="rounded bg-blue-50 px-1.5 py-0.5 text-[11px] font-medium text-blue-800">
          {field.type}
        </span>
        <span className="rounded bg-slate-100 px-1.5 py-0.5 text-[11px] font-medium text-slate-700">
          {field.mode ?? 'optional'}
        </span>
        {details.length ? (
          <div className="col-span-full flex flex-wrap gap-1.5">
            {details.map(([label, value]) => (
              <span
                className="max-w-full rounded border border-slate-200 bg-white px-1.5 py-0.5 text-[11px] text-slate-600"
                key={label}
              >
                <span className="font-medium">{label}:</span>{' '}
                <span className="break-all">{value}</span>
              </span>
            ))}
          </div>
        ) : null}
        {field.description ? (
          <p className="col-span-full text-xs text-slate-500">
            {field.description}
          </p>
        ) : null}
      </div>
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
