export type BlockFilterDraft = {
  search: string;
  templates: string[];
  name: string;
  nameMode: 'is' | 'regex';
  status: string;
  requiresValidation: string;
  values: { key: string; value: string }[];
};

export const blockFilterKeys = [
  'block_template__in',
  'name',
  'name__regex',
  'status',
  'requires_validation',
] as const;

export const emptyBlockFilter: BlockFilterDraft = {
  search: '',
  templates: [],
  name: '',
  nameMode: 'is',
  status: '',
  requiresValidation: '',
  values: [],
};

export function blockCriteria(source: URLSearchParams): URLSearchParams {
  const result = new URLSearchParams();
  for (const key of blockFilterKeys) {
    for (const value of source.getAll(key)) result.append(key, value);
  }
  for (const [key, value] of source) {
    if (key.startsWith('values__')) result.append(key, value);
  }
  return result;
}

export function blockFilterDraft(
  source: URLSearchParams,
  search = source.get('q') ?? '',
): BlockFilterDraft {
  return {
    search,
    templates: source.getAll('block_template__in'),
    name: source.get('name__regex') ?? source.get('name') ?? '',
    nameMode: source.has('name__regex') ? 'regex' : 'is',
    status: source.get('status') ?? '',
    requiresValidation: source.get('requires_validation') ?? '',
    values: [...source].flatMap(([key, value]) =>
      key.startsWith('values__') ? [{ key: key.slice(8), value }] : [],
    ),
  };
}

export function blockFilterParams(draft: BlockFilterDraft): URLSearchParams {
  const result = new URLSearchParams();
  for (const id of draft.templates) {
    result.append('block_template__in', id);
  }
  if (draft.name)
    result.set(draft.nameMode === 'regex' ? 'name__regex' : 'name', draft.name);
  if (draft.status) result.set('status', draft.status);
  if (draft.requiresValidation)
    result.set('requires_validation', draft.requiresValidation);
  for (const { key, value } of draft.values) {
    if (key && value) result.append(`values__${key}`, value);
  }
  return result;
}

export function savedBlockParams(
  filters: Record<string, never>,
): URLSearchParams {
  const result = new URLSearchParams();
  for (const [key, value] of Object.entries(filters)) {
    for (const item of Array.isArray(value) ? value : [value]) {
      if (
        typeof item === 'string' ||
        typeof item === 'number' ||
        typeof item === 'boolean'
      ) {
        result.append(key, String(item));
      }
    }
  }
  return result;
}

export function savedBlockFilters(
  params: URLSearchParams,
): Record<string, never> {
  const result: Record<string, string | string[]> = {};
  for (const key of new Set(params.keys())) {
    const values = params.getAll(key);
    result[key] = values.length === 1 ? values[0] : values;
  }
  return result as Record<string, never>;
}
