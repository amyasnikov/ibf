import type { StatusTone } from '../../components/status-badge';

export type TokenGrantKey = 'write' | 'workflows' | 'apply';
export type TokenGrantFilterKey = `allow_${TokenGrantKey}`;
export type TokenGrantFilters = Record<TokenGrantFilterKey, string>;

export const TOKEN_GRANTS: readonly {
  key: TokenGrantKey;
  filterKey: TokenGrantFilterKey;
  label: string;
  description: string;
  tone: StatusTone;
}[] = [
  {
    key: 'write',
    filterKey: 'allow_write',
    label: 'Write',
    description: 'Create, update, and delete entities.',
    tone: 'info',
  },
  {
    key: 'workflows',
    filterKey: 'allow_workflows',
    label: 'Workflows',
    description: 'Start syncs, diffs, and imports, and cancel jobs.',
    tone: 'info',
  },
  {
    key: 'apply',
    filterKey: 'allow_apply',
    label: 'Apply',
    description: 'Apply planned changes to infrastructure.',
    tone: 'warning',
  },
];

export const NO_GRANT_FILTERS: TokenGrantFilters = {
  allow_write: '',
  allow_workflows: '',
  allow_apply: '',
};

export function grantFiltersFromParams(
  params: URLSearchParams,
): TokenGrantFilters {
  const filters = { ...NO_GRANT_FILTERS };
  for (const { filterKey } of TOKEN_GRANTS)
    filters[filterKey] = params.get(filterKey) ?? '';
  return filters;
}

export function grantQuery(
  filters: TokenGrantFilters,
): Partial<Record<TokenGrantFilterKey, boolean>> {
  const query: Partial<Record<TokenGrantFilterKey, boolean>> = {};
  for (const { filterKey } of TOKEN_GRANTS) {
    if (filters[filterKey] !== '')
      query[filterKey] = filters[filterKey] === 'true';
  }
  return query;
}
