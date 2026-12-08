import { useEffect, useId, useMemo, useRef, useState } from 'react';
import { HelpCircle, KeyRound } from 'lucide-react';
import { parse, stringify } from 'yaml';

import { getApiFieldError } from '../../api/client';
import { FormFieldError } from '../../components/form-errors';
import { Modal } from '../../components/modal';
import { SecretInput } from '../../components/secret-input';
import { RequiredMark } from './shared';

export type ProviderValueSchema = {
  type?: string;
  properties?: Record<string, ProviderValueSchema>;
  required?: string[];
  additionalProperties?: boolean | ProviderValueSchema;
  items?: ProviderValueSchema;
  'x-secret'?: boolean;
};

type ProviderValues = Record<string, unknown>;
export type ProviderValueMeta = Record<
  string,
  { secret?: boolean; source?: string }
>;
type Mode = 'create' | 'edit' | 'read';

const providerTypeSource = 'provider_type';

function isObject(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value);
}

// Schema extraction is kept beside the only component that consumes it.
// eslint-disable-next-line react-refresh/only-export-components
export function providerConfigSchema(
  value: unknown,
): ProviderValueSchema | undefined {
  if (!isObject(value) || !isObject(value.provider)) return undefined;
  const schema = value.provider as ProviderValueSchema;
  if (schema.type !== 'object') return undefined;
  if (schema.properties !== undefined && !isObject(schema.properties)) {
    return undefined;
  }
  if (
    Object.values(schema.properties ?? {}).some(
      (property) => !isObject(property),
    )
  ) {
    return undefined;
  }
  if (
    schema.required !== undefined &&
    (!Array.isArray(schema.required) ||
      schema.required.some((name) => typeof name !== 'string'))
  ) {
    return undefined;
  }
  return schema;
}

function providerValues(value: unknown): ProviderValues {
  return isObject(value) ? value : {};
}

function sortedProperties(schema: ProviderValueSchema) {
  const required = new Set(schema.required ?? []);
  return Object.entries(schema.properties ?? {}).sort(([left], [right]) => {
    const requiredOrder =
      Number(required.has(right)) - Number(required.has(left));
    return requiredOrder || left.localeCompare(right);
  });
}

function isScalar(schema: ProviderValueSchema) {
  return ['string', 'number', 'integer', 'boolean'].includes(schema.type ?? '');
}

function containsSecret(schema: ProviderValueSchema): boolean {
  if (schema['x-secret']) return true;
  if (schema.items && containsSecret(schema.items)) return true;
  if (
    typeof schema.additionalProperties === 'object' &&
    containsSecret(schema.additionalProperties)
  ) {
    return true;
  }
  return Object.values(schema.properties ?? {}).some(containsSecret);
}

function fieldValueLabel(value: unknown) {
  if (value === undefined || value === null || value === '') return 'Not set';
  if (typeof value === 'boolean') return value ? 'True' : 'False';
  return String(value);
}

function hasValue(value: unknown) {
  return value !== undefined && value !== null && value !== '';
}

function fieldLabel(name: string) {
  const acronyms = new Set([
    'api',
    'ca',
    'id',
    'ids',
    'ip',
    'ssh',
    'tls',
    'url',
  ]);
  const label = name
    .split('_')
    .map((part) => (acronyms.has(part) ? part.toUpperCase() : part))
    .join(' ');
  return label.charAt(0).toUpperCase() + label.slice(1);
}

function yamlValue(value: unknown, schema: ProviderValueSchema) {
  const empty = schema.type === 'array' ? [] : {};
  return stringify(value === undefined ? empty : value).trimEnd();
}

// eslint-disable-next-line react-refresh/only-export-components
export function localProviderValues(
  value: unknown,
  valueMeta: ProviderValueMeta = {},
): ProviderValues {
  return Object.fromEntries(
    Object.entries(providerValues(value)).filter(
      ([name]) => valueMeta[secretPath(name)]?.source !== providerTypeSource,
    ),
  );
}

function SecretBadge() {
  return (
    <span className="ml-2 inline-flex items-center gap-1 rounded bg-amber-100 px-1.5 py-0.5 text-xs font-medium normal-case text-amber-800">
      <KeyRound aria-hidden="true" className="size-3" />
      Secret
    </span>
  );
}

function OriginBadge() {
  return (
    <span className="ml-2 inline-flex rounded bg-blue-50 px-1.5 py-0.5 text-xs font-medium normal-case text-blue-700">
      Provider type
    </span>
  );
}

function secretPath(name: string) {
  return `/${name.replaceAll('~', '~0').replaceAll('/', '~1')}`;
}

function ScalarControl({
  errorId,
  id,
  mode,
  name,
  onChange,
  required,
  schema,
  secretDefined,
  secretInherited,
  showUnset,
  value,
}: {
  errorId?: string;
  id: string;
  mode: Mode;
  name: string;
  onChange: (value: unknown) => void;
  required: boolean;
  schema: ProviderValueSchema;
  secretDefined: boolean;
  secretInherited: boolean;
  showUnset: boolean;
  value: unknown;
}) {
  if (mode === 'read') {
    const readValue =
      !showUnset && (value === null || value === '')
        ? JSON.stringify(value)
        : value;
    return schema['x-secret'] ? (
      <p className="text-sm font-medium text-amber-800">
        {secretDefined ? 'Defined' : 'Not set'}
      </p>
    ) : (
      <p
        className={
          hasValue(readValue)
            ? 'text-sm font-medium text-slate-950'
            : 'text-sm italic text-slate-400'
        }
      >
        {fieldValueLabel(readValue)}
      </p>
    );
  }

  if (schema.type === 'boolean') {
    return (
      <select
        aria-describedby={errorId}
        aria-invalid={Boolean(errorId)}
        className="icn-input"
        id={id}
        onChange={(event) =>
          onChange(
            event.target.value === ''
              ? undefined
              : event.target.value === 'true',
          )
        }
        required={required}
        value={typeof value === 'boolean' ? String(value) : ''}
      >
        <option value="">Select a value</option>
        <option value="true">True</option>
        <option value="false">False</option>
      </select>
    );
  }

  if (schema.type === 'number' || schema.type === 'integer') {
    return (
      <input
        aria-describedby={errorId}
        aria-invalid={Boolean(errorId)}
        className="icn-input"
        id={id}
        onChange={(event) =>
          onChange(
            event.target.value === '' ? undefined : Number(event.target.value),
          )
        }
        required={required}
        step={schema.type === 'integer' ? '1' : 'any'}
        type="number"
        value={typeof value === 'number' ? value : ''}
      />
    );
  }

  if (schema['x-secret'] === true) {
    return (
      <SecretInput
        aria-describedby={errorId}
        aria-invalid={Boolean(errorId)}
        autoComplete="new-password"
        id={id}
        onChange={(event) => onChange(event.target.value || undefined)}
        placeholder={
          secretInherited
            ? 'Enter a local override; leave blank to use the provider type default'
            : mode === 'edit' && secretDefined
              ? 'Enter a new value to overwrite; leave blank to keep existing'
              : 'Enter a value'
        }
        required={required && !secretDefined}
        revealLabel={name}
        value={typeof value === 'string' ? value : ''}
      />
    );
  }

  return (
    <input
      aria-describedby={errorId}
      aria-invalid={Boolean(errorId)}
      className="icn-input"
      id={id}
      onChange={(event) => onChange(event.target.value || undefined)}
      required={required && mode === 'create'}
      type="text"
      value={typeof value === 'string' ? value : ''}
    />
  );
}

function ComplexControl({
  errorId,
  id,
  mode,
  name,
  onChange,
  onValidityChange,
  required,
  schema,
  secretDefined,
  secretInherited,
  nestedSecretsInDefault,
  nestedSecretsDefined,
  value,
}: {
  errorId?: string;
  id: string;
  mode: Mode;
  name: string;
  onChange: (value: unknown) => void;
  onValidityChange: (valid: boolean) => void;
  required: boolean;
  schema: ProviderValueSchema;
  secretDefined: boolean;
  secretInherited: boolean;
  nestedSecretsInDefault: boolean;
  nestedSecretsDefined: boolean;
  value: unknown;
}) {
  const [helpOpen, setHelpOpen] = useState(false);
  const [editingSecret, setEditingSecret] = useState(false);
  const [text, setText] = useState(() => yamlValue(value, schema));
  const [error, setError] = useState<string>();
  const lastValue = useRef(value);
  const secret = schema['x-secret'] === true;
  const hidden = secret && (mode === 'read' || !editingSecret);

  useEffect(() => {
    if (value === lastValue.current) return;
    lastValue.current = value;
    setText(yamlValue(value, schema));
    setError(undefined);
  }, [schema, value]);

  function update(next: string) {
    setText(next);
    try {
      const parsed = next.trim() === '' ? undefined : parse(next);
      lastValue.current = parsed;
      setError(undefined);
      onValidityChange(true);
      onChange(parsed);
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : 'Invalid YAML');
      onValidityChange(false);
    }
  }

  return (
    <>
      {mode !== 'read' ? (
        <div className="mb-3 flex items-center justify-between gap-3">
          <label className="text-sm font-medium text-slate-800" htmlFor={id}>
            {fieldLabel(name)}
            {required ? <RequiredMark /> : null}
            {secret ? <SecretBadge /> : null}
            {secretInherited ? <OriginBadge /> : null}
          </label>
          <button
            aria-label={`Show schema for ${name}`}
            className="inline-flex items-center gap-1 text-xs font-medium text-slate-500 hover:text-blue-700 hover:underline focus-visible:rounded focus-visible:outline-2 focus-visible:outline-blue-600"
            onClick={() => setHelpOpen(true)}
            type="button"
          >
            <HelpCircle aria-hidden="true" className="size-4" />
            Schema
          </button>
        </div>
      ) : null}
      {hidden && mode === 'read' ? (
        <p className="text-sm font-medium text-amber-800">
          {secretDefined ? 'Defined' : 'Not set'}
        </p>
      ) : hidden ? (
        <div className="rounded-md border border-slate-300 bg-slate-50 p-4">
          <p className="text-sm text-slate-600">
            {value === null
              ? 'This secret value will be cleared when saved.'
              : mode === 'edit' && secretDefined
                ? 'Leave unchanged to keep the existing secret value.'
                : 'Enter this secret value as YAML.'}
          </p>
          {mode !== 'read' ? (
            <button
              className="icn-button-secondary mt-3"
              onClick={() => setEditingSecret(true)}
              type="button"
            >
              Enter{' '}
              {mode === 'edit' && secretDefined ? 'replacement' : 'secret'}
            </button>
          ) : null}
        </div>
      ) : mode === 'read' && value === undefined ? (
        <p className="text-sm italic text-slate-400">Not set</p>
      ) : mode === 'read' ? (
        <pre className="max-h-48 overflow-auto rounded-md bg-slate-100 px-3 py-2 text-sm text-slate-800">
          {yamlValue(value, schema)}
        </pre>
      ) : (
        <>
          <textarea
            aria-describedby={
              [error ? `${id}-yaml-error` : undefined, errorId]
                .filter(Boolean)
                .join(' ') || undefined
            }
            aria-invalid={Boolean(error || errorId)}
            className="icn-input min-h-24 resize-y font-mono"
            id={id}
            onChange={(event) => update(event.target.value)}
            spellCheck={false}
            value={text}
          />
          <FormFieldError id={`${id}-yaml-error`} message={error} />
        </>
      )}
      {!secret &&
      (containsSecret(schema) ||
        nestedSecretsDefined ||
        nestedSecretsInDefault) ? (
        <p className="mt-1.5 text-xs text-slate-500">
          Stored nested secrets are hidden.{' '}
          {nestedSecretsDefined
            ? 'At least one is defined.'
            : 'None are defined.'}
        </p>
      ) : null}
      {nestedSecretsInDefault && mode !== 'read' ? (
        <p className="mt-1.5 text-xs text-amber-800">
          A local override replaces this entire value, including any nested
          secrets from the provider type. Enter any secrets the override needs.
        </p>
      ) : null}
      <Modal
        description="JSON Schema for this field, displayed as YAML."
        onClose={() => setHelpOpen(false)}
        open={helpOpen}
        title={`${fieldLabel(name)} schema`}
      >
        <pre className="max-h-[60vh] overflow-auto whitespace-pre-wrap p-5 text-sm text-slate-800">
          {stringify(schema)}
        </pre>
      </Modal>
    </>
  );
}

export function ProviderValuesForm({
  error,
  inheritedValues,
  inheritedValueMeta = {},
  mode,
  onChange,
  onValidityChange,
  partial = false,
  schema,
  showUnset = true,
  value,
  valueMeta = {},
}: {
  error?: unknown;
  inheritedValues?: unknown;
  inheritedValueMeta?: ProviderValueMeta;
  mode: Mode;
  onChange?: (value: ProviderValues) => void;
  onValidityChange?: (valid: boolean) => void;
  partial?: boolean;
  schema: ProviderValueSchema;
  showUnset?: boolean;
  value: unknown;
  valueMeta?: ProviderValueMeta;
}) {
  const idPrefix = useId();
  const effectiveValues = providerValues(value);
  const defaults = providerValues(inheritedValues);
  const [localValues, setLocalValues] = useState(() =>
    localProviderValues(value, valueMeta),
  );
  const fields = useMemo(() => sortedProperties(schema), [schema]);
  const required = useMemo(() => new Set(schema.required ?? []), [schema]);
  const [fieldValidity, setFieldValidity] = useState<Record<string, boolean>>(
    {},
  );
  const valid = !Object.values(fieldValidity).includes(false);

  useEffect(() => onValidityChange?.(valid), [onValidityChange, valid]);
  useEffect(() => setFieldValidity({}), [schema]);

  function setValue(name: string, next: unknown) {
    const updated = { ...localValues };
    if (next === undefined) delete updated[name];
    else updated[name] = next;
    setLocalValues(updated);
    onChange?.(updated);
  }

  function renderField([name, fieldSchema]: [string, ProviderValueSchema]) {
    const fieldId = `${idPrefix}-${name}`;
    const message = getApiFieldError(error, 'values', name);
    const errorId = message ? `${fieldId}-error` : undefined;
    const requiredField = !partial && required.has(name);
    const secret = fieldSchema['x-secret'] === true;
    const complex = !isScalar(fieldSchema);
    const path = secretPath(name);
    const hasLocalValue = Object.hasOwn(localValues, name);
    const clearing = secret && hasLocalValue && localValues[name] === null;
    const initialLocalSecret =
      valueMeta[path]?.secret === true &&
      valueMeta[path]?.source !== providerTypeSource;
    const defaultSecret = inheritedValueMeta[path]?.secret === true;
    const localSecret =
      !clearing &&
      (initialLocalSecret || (hasLocalValue && localValues[name] != null));
    const inheritedSecret = !localSecret && defaultSecret;
    const inherited =
      mode === 'read'
        ? valueMeta[path]?.source === providerTypeSource
        : secret
          ? inheritedSecret
          : !hasLocalValue && Object.hasOwn(defaults, name);
    const secretDefined =
      mode === 'read'
        ? valueMeta[path]?.secret === true
        : localSecret || inheritedSecret;
    const displayValue =
      mode === 'read'
        ? effectiveValues[name]
        : hasLocalValue
          ? localValues[name]
          : inherited
            ? defaults[name]
            : undefined;
    const hideUnset = mode === 'read' && !showUnset;
    const hasDisplayValue = hideUnset
      ? Object.hasOwn(effectiveValues, name)
      : hasValue(displayValue);
    if (hideUnset && !(secret ? secretDefined : hasDisplayValue)) return null;

    const hasNestedSecret = (meta: ProviderValueMeta, localOnly = false) =>
      Object.entries(meta).some(
        ([key, { secret, source }]) =>
          key.startsWith(`${path}/`) &&
          secret &&
          (!localOnly || source !== providerTypeSource),
      );
    const nestedSecretsInDefault = hasNestedSecret(inheritedValueMeta);
    const nestedSecretsDefined =
      mode === 'read'
        ? hasNestedSecret(valueMeta)
        : inherited
          ? nestedSecretsInDefault
          : hasLocalValue && hasNestedSecret(valueMeta, true);
    const showClear =
      mode === 'edit' &&
      secret &&
      (localSecret || hasLocalValue || clearing) &&
      (!requiredField || defaultSecret || clearing);
    return (
      <div
        className={
          mode !== 'read'
            ? undefined
            : secret
              ? 'rounded-md border border-amber-200 bg-amber-50/50 px-4 py-3'
              : hasDisplayValue
                ? 'rounded-md border border-slate-200 border-l-4 border-l-blue-500 bg-white px-4 py-3 shadow-sm'
                : 'rounded-md border border-dashed border-slate-300 bg-slate-50 px-4 py-3'
        }
        key={name}
      >
        {mode === 'read' ? (
          <div
            className="mb-2 text-xs font-semibold uppercase tracking-wide text-slate-500"
            title={name}
          >
            {fieldLabel(name)}
            {secret ? <SecretBadge /> : null}
            {inherited ? <OriginBadge /> : null}
          </div>
        ) : !complex ? (
          <label className="icn-label" htmlFor={fieldId}>
            {fieldLabel(name)}
            {requiredField ? <RequiredMark /> : null}
            {secret ? <SecretBadge /> : null}
            {inherited ? <OriginBadge /> : null}
          </label>
        ) : null}
        {complex ? (
          <ComplexControl
            errorId={errorId}
            id={fieldId}
            mode={mode}
            name={name}
            onChange={(next) => setValue(name, next)}
            onValidityChange={(next) =>
              setFieldValidity((current) => ({ ...current, [name]: next }))
            }
            required={requiredField}
            schema={fieldSchema}
            secretDefined={secretDefined}
            secretInherited={inherited}
            nestedSecretsInDefault={nestedSecretsInDefault}
            nestedSecretsDefined={nestedSecretsDefined}
            value={displayValue}
          />
        ) : (
          <ScalarControl
            errorId={errorId}
            id={fieldId}
            mode={mode}
            name={name}
            onChange={(next) => setValue(name, next)}
            required={requiredField}
            schema={fieldSchema}
            secretDefined={secretDefined}
            secretInherited={inheritedSecret}
            showUnset={showUnset}
            value={displayValue}
          />
        )}
        <FormFieldError id={errorId ?? `${fieldId}-error`} message={message} />
        {showClear ? (
          <button
            className="icn-button-secondary mt-2"
            onClick={() => setValue(name, clearing ? undefined : null)}
            type="button"
          >
            {clearing
              ? 'Undo clear'
              : defaultSecret
                ? 'Use provider type default'
                : 'Clear value'}
          </button>
        ) : null}
      </div>
    );
  }

  const readFields =
    mode === 'read'
      ? fields.map(renderField).filter((field) => field !== null)
      : [];
  if (fields.length === 0 || (mode === 'read' && readFields.length === 0)) {
    return (
      <p className="text-sm text-slate-600">
        {mode === 'read' && !showUnset
          ? 'No values configured.'
          : 'This provider has no configurable values.'}
      </p>
    );
  }
  if (mode === 'read') {
    return <div className="grid gap-5 sm:grid-cols-2">{readFields}</div>;
  }

  const scalarFields = fields.filter(([, fieldSchema]) =>
    isScalar(fieldSchema),
  );
  const complexFields = fields.filter(
    ([, fieldSchema]) => !isScalar(fieldSchema),
  );
  return (
    <div className="space-y-5">
      {scalarFields.length ? (
        <div className="grid gap-5 sm:grid-cols-2">
          {scalarFields.map(renderField)}
        </div>
      ) : null}
      {complexFields.length ? (
        <div
          className={`grid gap-5 sm:grid-cols-2 ${
            scalarFields.length ? 'border-t border-slate-200 pt-5' : ''
          }`}
        >
          {complexFields.map(renderField)}
        </div>
      ) : null}
    </div>
  );
}
