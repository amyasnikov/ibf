export type ScalarFieldType = 'boolean' | 'number' | 'string';

export type FieldType =
  | 'array'
  | 'block'
  | 'boolean'
  | 'context'
  | 'number'
  | 'object'
  | 'provider'
  | 'string';

export type FieldMode = 'internal' | 'optional' | 'required';

// ArrayItemSchema describes every item of an array field. Items take the
// array's name, are always required, and cannot declare a default.
export type ArrayItemSchema = Omit<FormField, 'default' | 'mode' | 'name'>;

export type FormField = {
  block_accessor?: string;
  block_template?: number;
  choices?: string[];
  default?: unknown;
  description?: string;
  float?: boolean;
  max?: number;
  min?: number;
  mode?: FieldMode | string;
  name: string;
  provider_alias?: string;
  provider_type?: number;
  regex?: string;
  item_schema?: ArrayItemSchema;
  schema?: FormField[];
  secret?: boolean;
  type: FieldType;
  verbose_name?: string;
};

export type BlockTemplateField = Omit<FormField, 'mode'> & {
  mode: FieldMode;
};

const fieldTypes = new Set<FieldType>([
  'array',
  'block',
  'boolean',
  'context',
  'number',
  'object',
  'provider',
  'string',
]);
const scalarFieldTypes = new Set<ScalarFieldType>([
  'boolean',
  'number',
  'string',
]);
const fieldModes = new Set<FieldMode>(['internal', 'optional', 'required']);

const suggestedContextFieldName = 'ctx';

function record(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value);
}

function parseFields(value: unknown, nested = false): FormField[] | null {
  if (!Array.isArray(value)) return null;
  const fields: FormField[] = [];
  for (const item of value) {
    if (
      !record(item) ||
      typeof item.name !== 'string' ||
      typeof item.type !== 'string' ||
      !fieldTypes.has(item.type as FieldType)
    ) {
      return null;
    }
    const type = item.type as FieldType;
    if (
      nested &&
      (!scalarFieldTypes.has(type as ScalarFieldType) ||
        item.mode === 'internal' ||
        (item.mode !== undefined &&
          item.mode !== 'required' &&
          item.mode !== 'optional') ||
        item.secret === true)
    ) {
      return null;
    }
    const field = { ...item } as FormField;
    if (nested && field.mode === undefined) field.mode = 'optional';
    if (field.type !== 'string') delete field.secret;
    if (field.type === 'object') {
      const schema = parseFields(field.schema, true);
      if (!schema?.length) return null;
      field.schema = schema;
    }
    if (field.type === 'array') {
      const itemSchema = parseArrayItemSchema(field.item_schema);
      if (!itemSchema) return null;
      field.item_schema = itemSchema;
    }
    fields.push(field);
  }
  return fields;
}

function parseArrayItemSchema(value: unknown): ArrayItemSchema | null {
  if (
    !record(value) ||
    typeof value.type !== 'string' ||
    (value.type !== 'object' &&
      !scalarFieldTypes.has(value.type as ScalarFieldType)) ||
    value.secret === true
  ) {
    return null;
  }
  const item = { ...value } as ArrayItemSchema & Partial<FormField>;
  delete item.default;
  delete item.mode;
  delete item.name;
  if (item.type === 'object') {
    const schema = parseFields(item.schema, true);
    if (!schema?.length) return null;
    item.schema = schema;
  }
  return item;
}

export function formFields(value: unknown): FormField[] | null {
  return parseFields(value);
}

export function blockTemplateFields(
  value: unknown,
): BlockTemplateField[] | null {
  const fields = formFields(value);
  if (!fields) return null;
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
  if (type === 'context') return { name: base.name, mode: 'internal', type };
  if (type === 'provider') return { ...base, provider_alias: '' };
  if (type === 'block') return { ...base, block_accessor: '' };
  if (type === 'object') return { ...base, schema: [newSubField()] };
  if (type === 'array') return { ...base, item_schema: { type: 'string' } };
  return base;
}

export function newSubField(type: ScalarFieldType = 'string'): FormField {
  return { name: '', type, mode: 'required' };
}

export function arrayItemSchema(field: FormField): ArrayItemSchema {
  return field.item_schema ?? { type: 'string' };
}

export function changeBlockTemplateFieldType(
  field: BlockTemplateField,
  type: FieldType,
): BlockTemplateField {
  if (type === 'context' && field.type !== 'context') {
    return newBlockTemplateField(type, {
      ...field,
      name: suggestedContextFieldName,
    });
  }
  if (field.type === 'context' && type !== 'context') {
    return newBlockTemplateField(type, { ...field, mode: 'required' });
  }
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

export function duplicateFieldNames(fields: FormField[]): Set<string> {
  const seen = new Set<string>();
  const duplicates = new Set<string>();
  for (const field of fields) {
    if (field.name && seen.has(field.name)) duplicates.add(field.name);
    seen.add(field.name);
  }
  return duplicates;
}

const fieldNamePattern = /^[A-Za-z_][A-Za-z0-9_]*$/;

function validSubSchema(fields: FormField[] | undefined): boolean {
  return Boolean(
    fields?.length &&
      duplicateFieldNames(fields).size === 0 &&
      fields.every(
        (field) =>
          scalarFieldTypes.has(field.type as ScalarFieldType) &&
          fieldNamePattern.test(field.name) &&
          field.mode !== 'internal' &&
          field.secret !== true,
      ),
  );
}

export function fieldSchemasValid(fields: FormField[]): boolean {
  return fields.every((field) => {
    if (!fieldNamePattern.test(field.name)) return false;
    if (field.type === 'object') return validSubSchema(field.schema);
    if (field.type !== 'array') return true;
    const item = arrayItemSchema(field);
    if (item.type === 'object') return validSubSchema(item.schema);
    return scalarFieldTypes.has(item.type as ScalarFieldType);
  });
}

export function contextFieldsValid(fields: FormField[]): boolean {
  return fields.filter((field) => field.type === 'context').length <= 1;
}
