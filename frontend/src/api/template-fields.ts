export type FieldType = 'block' | 'boolean' | 'number' | 'provider' | 'string';

export type FieldMode = 'hidden' | 'optional' | 'required';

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
  type: FieldType;
  verbose_name?: string;
};

export type ResourceTemplateField = Omit<FormField, 'mode'> & {
  mode: FieldMode;
};

const fieldTypes = new Set<FieldType>([
  'block',
  'boolean',
  'number',
  'provider',
  'string',
]);
const fieldModes = new Set<FieldMode>(['hidden', 'optional', 'required']);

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
    return [item as FormField];
  });
}

export function resourceTemplateFields(
  value: unknown,
): ResourceTemplateField[] | null {
  if (!Array.isArray(value)) return null;
  const fields = formFields(value);
  if (fields.length !== value.length) return null;
  return fields.map((field) => ({
    ...field,
    mode: fieldModes.has(field.mode as FieldMode)
      ? (field.mode as FieldMode)
      : 'optional',
  }));
}

function commonField(
  field?: Partial<ResourceTemplateField>,
): Pick<
  ResourceTemplateField,
  'description' | 'mode' | 'name' | 'verbose_name'
> {
  return {
    description: field?.description,
    mode: field?.mode ?? 'required',
    name: field?.name ?? '',
    verbose_name: field?.verbose_name,
  };
}

export function newResourceTemplateField(
  type: FieldType = 'string',
  common?: Partial<ResourceTemplateField>,
): ResourceTemplateField {
  const base = { ...commonField(common), type };
  if (type === 'provider') return { ...base, provider_alias: '' };
  if (type === 'block') return { ...base, block_accessor: '' };
  return base;
}

export function changeResourceTemplateFieldType(
  field: ResourceTemplateField,
  type: FieldType,
): ResourceTemplateField {
  return newResourceTemplateField(type, field);
}

export function changeResourceTemplateFieldMode(
  field: ResourceTemplateField,
  mode: FieldMode,
): ResourceTemplateField {
  const next = { ...field, mode };
  if (mode === 'hidden' && field.type === 'string') {
    delete next.choices;
    delete next.regex;
  }
  if (mode === 'hidden' && field.type === 'number') {
    delete next.max;
    delete next.min;
  }
  return next;
}

export function duplicateFieldNames(
  fields: ResourceTemplateField[],
): Set<string> {
  const seen = new Set<string>();
  const duplicates = new Set<string>();
  for (const field of fields) {
    if (field.name && seen.has(field.name)) duplicates.add(field.name);
    seen.add(field.name);
  }
  return duplicates;
}
