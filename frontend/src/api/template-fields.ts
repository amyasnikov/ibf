export type FieldType = 'block' | 'boolean' | 'number' | 'provider' | 'string';

export type FieldMode = 'internal' | 'optional' | 'required';

export type FormField = {
  block_accessor?: string;
  block_template?: number;
  choices?: string[];
  default?: unknown;
  description?: string;
  max?: number;
  min?: number;
  mode?: FieldMode | string;
  name: string;
  provider_alias?: string;
  provider_type?: number;
  regex?: string;
  secret?: boolean;
  type: FieldType;
  verbose_name?: string;
};

export type BlockTemplateField = Omit<FormField, 'mode'> & {
  mode: FieldMode;
};

const fieldTypes = new Set<FieldType>([
  'block',
  'boolean',
  'number',
  'provider',
  'string',
]);
const fieldModes = new Set<FieldMode>(['internal', 'optional', 'required']);

function record(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value);
}

export function formFields(value: unknown): FormField[] {
  if (!Array.isArray(value)) return [];
  return value.flatMap((item) => {
    if (!record(item) || typeof item.name !== 'string') return [];
    if (
      typeof item.type !== 'string' ||
      !fieldTypes.has(item.type as FieldType)
    ) {
      return [];
    }
    const field = { ...item } as FormField;
    if (field.type !== 'string') delete field.secret;
    return [field];
  });
}

export function blockTemplateFields(
  value: unknown,
): BlockTemplateField[] | null {
  if (!Array.isArray(value)) return null;
  const fields = formFields(value);
  if (fields.length !== value.length) return null;
  return fields.map((field) => {
    const normalized: BlockTemplateField = {
      ...field,
      mode: fieldModes.has(field.mode as FieldMode)
        ? (field.mode as FieldMode)
        : 'optional',
    };
    if (normalized.type === 'string' && normalized.default === '') {
      delete normalized.default;
    }
    return normalized;
  });
}

function commonField(
  field?: Partial<BlockTemplateField>,
): Pick<
  BlockTemplateField,
  'description' | 'mode' | 'name' | 'secret' | 'verbose_name'
> {
  return {
    description: field?.description,
    mode: field?.mode ?? 'required',
    name: field?.name ?? '',
    ...(field?.secret ? { secret: true } : {}),
    verbose_name: field?.verbose_name,
  };
}

export function newBlockTemplateField(
  type: FieldType = 'string',
  common?: Partial<BlockTemplateField>,
): BlockTemplateField {
  const base = { ...commonField(common), type };
  if (type !== 'string') delete base.secret;
  if (type === 'provider') return { ...base, provider_alias: '' };
  if (type === 'block') return { ...base, block_accessor: '' };
  return base;
}

export function changeBlockTemplateFieldType(
  field: BlockTemplateField,
  type: FieldType,
): BlockTemplateField {
  return newBlockTemplateField(type, field);
}

export function changeBlockTemplateFieldMode(
  field: BlockTemplateField,
  mode: FieldMode,
): BlockTemplateField {
  const next = { ...field, mode };
  if (mode === 'internal' && field.type === 'string') {
    delete next.choices;
    delete next.regex;
  }
  if (mode === 'internal' && field.type === 'number') {
    delete next.max;
    delete next.min;
  }
  return next;
}

export function duplicateFieldNames(fields: BlockTemplateField[]): Set<string> {
  const seen = new Set<string>();
  const duplicates = new Set<string>();
  for (const field of fields) {
    if (field.name && seen.has(field.name)) duplicates.add(field.name);
    seen.add(field.name);
  }
  return duplicates;
}
