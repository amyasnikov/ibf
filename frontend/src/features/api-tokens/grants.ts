import type { StatusTone } from '../../components/status-badge';

export type TokenGrantKey = 'allow_write' | 'allow_workflows' | 'allow_apply';
export type TokenGrantFilters = Record<TokenGrantKey, string>;

export const TOKEN_GRANTS: readonly {
  key: TokenGrantKey;
  label: string;
  description: string;
  tone: StatusTone;
}[] = [
  {
    key: 'allow_write',
    label: 'Write',
    description: 'Create, update, and delete entities.',
    tone: 'info',
  },
  {
    key: 'allow_workflows',
    label: 'Workflows',
    description: 'Start syncs, diffs, and imports, and cancel jobs.',
    tone: 'info',
  },
  {
    key: 'allow_apply',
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
  for (const { key } of TOKEN_GRANTS) filters[key] = params.get(key) ?? '';
  return filters;
}

export function grantQuery(
  filters: TokenGrantFilters,
): Partial<Record<TokenGrantKey, boolean>> {
  const query: Partial<Record<TokenGrantKey, boolean>> = {};
  for (const { key } of TOKEN_GRANTS) {
    if (filters[key] !== '') query[key] = filters[key] === 'true';
  }
  return query;
}
