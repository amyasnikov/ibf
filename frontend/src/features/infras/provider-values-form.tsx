import { useEffect, useId, useMemo, useRef, useState } from 'react';
import { Eye, EyeOff, HelpCircle, KeyRound } from 'lucide-react';
import { parse, stringify } from 'yaml';

import { Modal } from '../../components/modal';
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
type Mode = 'create' | 'edit' | 'read';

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

function hasRequiredValue(
  value: unknown,
  schema: ProviderValueSchema,
  mode: Mode,
) {
  if (mode === 'edit' && schema['x-secret'] && value === undefined) return true;
  if (value === undefined || value === null) return false;
  return schema.type !== 'string' || value !== '';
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
  return stringify(value ?? empty).trimEnd();
}

function SecretBadge() {
  return (
    <span className="ml-2 inline-flex items-center gap-1 rounded bg-amber-100 px-1.5 py-0.5 text-xs font-medium normal-case text-amber-800">
      <KeyRound aria-hidden="true" className="size-3" />
      Secret
    </span>
  );
}

function secretPath(name: string) {
  return `/${name.replaceAll('~', '~0').replaceAll('/', '~1')}`;
}

function ScalarControl({
  id,
  mode,
  name,
  onChange,
  required,
  schema,
  secretDefined,
  value,
}: {
  id: string;
  mode: Mode;
  name: string;
  onChange: (value: unknown) => void;
  required: boolean;
  schema: ProviderValueSchema;
  secretDefined: boolean;
  value: unknown;
}) {
  const [showSecret, setShowSecret] = useState(false);

  if (mode === 'read') {
    return schema['x-secret'] ? (
      <p className="text-sm font-medium text-amber-800">
        {secretDefined ? 'Defined' : 'Not set'}
      </p>
    ) : (
      <p
        className={
          hasValue(value)
            ? 'text-sm font-medium text-slate-950'
            : 'text-sm italic text-slate-400'
        }
      >
        {fieldValueLabel(value)}
      </p>
    );
  }

  if (schema.type === 'boolean') {
    return (
      <select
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

  const secret = schema['x-secret'] === true;
  return (
    <div className={secret ? 'relative' : undefined}>
      <input
        autoComplete={secret ? 'new-password' : undefined}
        className={`icn-input ${secret ? 'pr-11' : ''}`}
        id={id}
        onChange={(event) => onChange(event.target.value || undefined)}
        placeholder={
          secret && mode === 'edit'
            ? secretDefined
              ? 'Enter a new value to overwrite; leave blank to keep existing'
              : 'Enter a value'
            : undefined
        }
        required={required && mode === 'create'}
        type={secret && !showSecret ? 'password' : 'text'}
        value={typeof value === 'string' ? value : ''}
      />
      {secret ? (
        <button
          aria-label={showSecret ? `Hide ${name}` : `Reveal ${name}`}
          className="absolute inset-y-0 right-0 flex w-11 items-center justify-center text-slate-500 hover:text-slate-800"
          onClick={() => setShowSecret((current) => !current)}
          type="button"
        >
          {showSecret ? (
            <EyeOff aria-hidden="true" className="size-4" />
          ) : (
            <Eye aria-hidden="true" className="size-4" />
          )}
        </button>
      ) : null}
    </div>
  );
}

function ComplexControl({
  id,
  mode,
  name,
  onChange,
  onValidityChange,
  required,
  schema,
  secretDefined,
  nestedSecretsDefined,
  value,
}: {
  id: string;
  mode: Mode;
  name: string;
  onChange: (value: unknown) => void;
  onValidityChange: (valid: boolean) => void;
  required: boolean;
  schema: ProviderValueSchema;
  secretDefined: boolean;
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
      const parsed = parse(next);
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
            aria-describedby={error ? `${id}-error` : undefined}
            className="icn-input min-h-24 resize-y font-mono"
            id={id}
            onChange={(event) => update(event.target.value)}
            spellCheck={false}
            value={text}
          />
          {error ? (
            <p
              className="mt-1.5 text-sm text-red-700"
              id={`${id}-error`}
              role="alert"
            >
              {error}
            </p>
          ) : null}
        </>
      )}
      {containsSecret(schema) && !secret ? (
        <p className="mt-1.5 text-xs text-slate-500">
          Nested secret values are omitted from responses and preserved when
          omitted.{' '}
          {nestedSecretsDefined
            ? 'At least one is defined.'
            : 'None are defined.'}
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
  definedSecrets = [],
  mode,
  onChange,
  onValidityChange,
  schema,
  value,
}: {
  definedSecrets?: string[];
  mode: Mode;
  onChange?: (value: ProviderValues) => void;
  onValidityChange?: (valid: boolean) => void;
  schema: ProviderValueSchema;
  value: unknown;
}) {
  const idPrefix = useId();
  const values = providerValues(value);
  const fields = useMemo(() => sortedProperties(schema), [schema]);
  const required = useMemo(() => new Set(schema.required ?? []), [schema]);
  const definedSecretPaths = useMemo(
    () => new Set(definedSecrets),
    [definedSecrets],
  );
  const [fieldValidity, setFieldValidity] = useState<Record<string, boolean>>(
    {},
  );
  const valid = fields.every(([name, fieldSchema]) => {
    if (fieldValidity[name] === false) return false;
    return (
      !required.has(name) || hasRequiredValue(values[name], fieldSchema, mode)
    );
  });

  useEffect(() => onValidityChange?.(valid), [onValidityChange, valid]);
  useEffect(() => setFieldValidity({}), [schema]);

  function setValue(name: string, next: unknown) {
    const updated = { ...values };
    if (next === undefined) delete updated[name];
    else updated[name] = next;
    onChange?.(updated);
  }

  if (fields.length === 0) {
    return (
      <p className="text-sm text-slate-600">
        This provider has no configurable values.
      </p>
    );
  }

  function renderField([name, fieldSchema]: [string, ProviderValueSchema]) {
    const fieldId = `${idPrefix}-${name}`;
    const requiredField = required.has(name);
    const secret = fieldSchema['x-secret'] === true;
    const complex = !isScalar(fieldSchema);
    const filled = hasValue(values[name]);
    const path = secretPath(name);
    const secretDefined = definedSecretPaths.has(path);
    const nestedSecretsDefined = [...definedSecretPaths].some((secretPath) =>
      secretPath.startsWith(`${path}/`),
    );
    return (
      <div
        className={
          mode !== 'read'
            ? undefined
            : secret
              ? 'rounded-md border border-amber-200 bg-amber-50/50 px-4 py-3'
              : filled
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
          </div>
        ) : !complex ? (
          <label className="icn-label" htmlFor={fieldId}>
            {fieldLabel(name)}
            {requiredField ? <RequiredMark /> : null}
            {secret ? <SecretBadge /> : null}
          </label>
        ) : null}
        {complex ? (
          <ComplexControl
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
            nestedSecretsDefined={nestedSecretsDefined}
            value={values[name]}
          />
        ) : (
          <ScalarControl
            id={fieldId}
            mode={mode}
            name={name}
            onChange={(next) => setValue(name, next)}
            required={requiredField}
            schema={fieldSchema}
            secretDefined={secretDefined}
            value={values[name]}
          />
        )}
        {mode === 'edit' && secret && !requiredField ? (
          <button
            className="icn-button-secondary mt-2"
            onClick={() =>
              setValue(name, values[name] === null ? undefined : null)
            }
            type="button"
          >
            {values[name] === null ? 'Keep existing value' : 'Clear value'}
          </button>
        ) : null}
      </div>
    );
  }

  if (mode === 'read') {
    return (
      <div className="grid gap-5 sm:grid-cols-2">{fields.map(renderField)}</div>
    );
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
