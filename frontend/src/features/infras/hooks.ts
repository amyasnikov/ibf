import { useSearchParams } from 'react-router-dom';

import type { Infra } from '../../api/types';
import { useCurrentUser } from '../auth/use-current-user';
import type { ListParams } from './api';

const defaultSize = 50;

function positiveInteger(value: string | null, fallback: number): number {
  const parsed = Number(value);
  return Number.isInteger(parsed) && parsed > 0 ? parsed : fallback;
}

export function useListParams(defaultSort: string) {
  const [search, setSearch] = useSearchParams();
  const params: ListParams = {
    page: positiveInteger(search.get('page'), 1),
    size: positiveInteger(search.get('size'), defaultSize),
    q: search.get('q') ?? '',
    sort: search.get('sort') ?? defaultSort,
  };

  function update(patch: Partial<ListParams>, resetPage = false) {
    const next = new URLSearchParams(search);
    for (const [key, value] of Object.entries(patch)) {
      if (value === '' || value === undefined) next.delete(key);
      else next.set(key, String(value));
    }
    if (resetPage) next.delete('page');
    setSearch(next);
  }

  return {
    params,
    setPage: (page: number) => update({ page }),
    setSearch: (q: string) => update({ q }, true),
    setSort: (sort: string) => update({ sort }, true),
    setValue: (key: string, value: string) => {
      const next = new URLSearchParams(search);
      if (value) next.set(key, value);
      else next.delete(key);
      next.delete('page');
      setSearch(next);
    },
    value: (key: string) => search.get(key) ?? '',
  };
}

export function useIsInfraOwner(infra: Infra | undefined): boolean {
  const currentUser = useCurrentUser();
  if (!infra || !currentUser.data) return false;
  if (currentUser.data.is_superuser) return true;
  return Boolean(
    currentUser.data.teams?.some((team) => team.id === infra.team?.id),
  );
}
