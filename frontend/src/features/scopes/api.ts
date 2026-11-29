import { apiRequest, patchJson, postJson, withQuery } from '../../api/client';
import type {
  Block,
  BlockBrief,
  BlockCreate,
  BlockList,
  BlockTemplate,
  BlockUpdate,
  Infra,
  InfraBrief,
  ImportResource,
  Job,
  ListResult,
  Provider,
  ProviderBrief,
  Team,
  Scope,
  ScopeCreate,
  ScopeList,
  ScopeUpdate,
  SavedFilter,
  SavedFilterCreate,
  SavedFilterUpdate,
  SavedFilterList,
} from '../../api/types';

type QueryParams = Record<string, boolean | number | string | null | undefined>;

export type PageParams = {
  page: number;
  size?: number;
  q?: string;
  sort?: string;
  name?: string;
};

export const scopeKeys = {
  all: ['scopes'] as const,
  list: (params: QueryParams) => ['scopes', 'list', params] as const,
  detail: (id: number) => ['scopes', 'detail', id] as const,
  block: (id: number) => ['blocks', 'detail', id] as const,
  blocks: (id: number, params?: QueryParams) =>
    ['scopes', id, 'blocks', params ?? 'all'] as const,
  savedFilters: (id: number) => ['scopes', id, 'savedfilters'] as const,
};

export const infraKeys = {
  all: ['infras'] as const,
  list: (params: QueryParams) => ['infras', 'list', params] as const,
  detail: (id: number) => ['infras', 'detail', id] as const,
};

export const templateKeys = {
  list: (infraId: number) => ['infras', infraId, 'blocktemplates'] as const,
  detail: (id: number) => ['blocktemplates', id] as const,
};

export const providerKeys = {
  list: (infraId: number, providerType?: number) =>
    ['infras', infraId, 'providers', providerType ?? 'all'] as const,
};

export const teamKeys = { all: ['teams'] as const };

async function allPages<Item>(
  path: string,
  params: QueryParams = {},
): Promise<Item[]> {
  const items: Item[] = [];
  for (let page = 1; ; page += 1) {
    const result = await apiRequest<ListResult<Item>>(
      withQuery(path, { ...params, page, size: 200 }),
    );
    items.push(...(result.items ?? []));
    if (result.last_page ?? true) return items;
  }
}

export function listScopes(
  params: PageParams & { infraId?: number; mine?: boolean },
): Promise<ScopeList> {
  return apiRequest<ScopeList>(
    withQuery('/scopes', {
      page: params.page,
      size: params.size ?? 50,
      q: params.q,
      sort: params.sort,
      infra: params.infraId,
      name: params.name,
      mine: params.mine,
    }),
  );
}

export function listAllScopes(): Promise<Scope[]> {
  return allPages<Scope>('/scopes', { sort: 'name' });
}

export function getScope(id: number): Promise<Scope> {
  return apiRequest<Scope>(`/scopes/${id}`);
}

export function createScope(body: ScopeCreate): Promise<unknown> {
  return postJson('/scopes', body);
}

export function updateScope(id: number, body: ScopeUpdate): Promise<unknown> {
  return patchJson(`/scopes/${id}`, body);
}

export function listAllInfras(): Promise<InfraBrief[]> {
  return allPages<InfraBrief>('/infras', { sort: 'name' });
}

export function getInfra(id: number): Promise<Infra> {
  return apiRequest<Infra>(`/infras/${id}`);
}

export function listBlocks(
  infraId: number,
  params: PageParams & {
    id?: number;
    scope: number;
    blockTemplate?: number;
    ownerManaged?: boolean;
    savedFilter?: number;
    filters?: URLSearchParams;
  },
  signal?: AbortSignal,
): Promise<BlockList> {
  return apiRequest<BlockList>(
    withQuery(
      `/infras/${infraId}/blocks`,
      {
        page: params.page,
        size: params.size ?? 50,
        q: params.q,
        sort: params.sort,
        name: params.name,
        id: params.id,
        scope: params.scope,
        block_template: params.blockTemplate,
        owner_managed: params.ownerManaged,
        saved_filter: params.savedFilter,
      },
      params.filters,
    ),
    { signal },
  );
}

export async function findBlockOption(
  infraId: number,
  id: number,
  params: { scope: number; blockTemplate?: number; ownerManaged?: boolean },
  signal?: AbortSignal,
): Promise<BlockBrief | undefined> {
  const result = await listBlocks(
    infraId,
    { ...params, id, page: 1, size: 1, sort: 'name' },
    signal,
  );
  return result.items?.[0];
}

export async function listSavedFilters(
  scopeId: number,
): Promise<SavedFilter[]> {
  const items: SavedFilter[] = [];
  for (let page = 1; ; page += 1) {
    const result = await apiRequest<SavedFilterList>(
      withQuery(`/scopes/${scopeId}/savedfilters`, { page, size: 200 }),
    );
    items.push(...(result.items ?? []));
    if (result.last_page ?? true) return items;
  }
}

export function createSavedFilter(
  body: SavedFilterCreate,
): Promise<{ id: number }> {
  return postJson('/savedfilters', body);
}

export function updateSavedFilter(
  id: number,
  body: SavedFilterUpdate,
): Promise<unknown> {
  return patchJson(`/savedfilters/${id}`, body);
}

export function createBlock(body: Partial<BlockCreate>): Promise<unknown> {
  return postJson('/blocks', body);
}

export function updateBlock(
  blockId: number,
  body: BlockUpdate,
): Promise<unknown> {
  return patchJson(`/blocks/${blockId}`, body);
}

export function getBlock(id: number, signal?: AbortSignal): Promise<Block> {
  return apiRequest<Block>(`/blocks/${id}`, { signal });
}

export function getTemplate(id: number): Promise<BlockTemplate> {
  return apiRequest<BlockTemplate>(`/blocktemplates/${id}`);
}

export function listInfraOptions(
  params: PageParams,
  signal?: AbortSignal,
): Promise<ListResult<InfraBrief>> {
  return apiRequest(withQuery('/infras', params), { signal });
}

export function listTeamOptions(
  params: PageParams,
  signal?: AbortSignal,
): Promise<ListResult<Team>> {
  return apiRequest(withQuery('/teams', params), { signal });
}

export function listTemplateOptions(
  infraId: number,
  params: PageParams,
  signal?: AbortSignal,
): Promise<ListResult<BlockTemplate>> {
  return apiRequest(withQuery(`/infras/${infraId}/blocktemplates`, params), {
    signal,
  });
}

export function listProviderOptions(
  infraId: number,
  params: PageParams & { id?: number; providerType?: number },
  signal?: AbortSignal,
): Promise<ListResult<Provider>> {
  return apiRequest(
    withQuery(`/infras/${infraId}/providers`, {
      page: params.page,
      size: params.size,
      q: params.q,
      sort: params.sort,
      name: params.name,
      id: params.id,
      provider_type: params.providerType,
    }),
    { signal },
  );
}

export async function findProviderOption(
  infraId: number,
  id: number,
  providerType?: number,
  signal?: AbortSignal,
): Promise<ProviderBrief | undefined> {
  const result = await listProviderOptions(
    infraId,
    { id, providerType, page: 1, size: 1, sort: 'name' },
    signal,
  );
  return result.items?.[0];
}

export function calculateScopeDiff(
  scopeId: number,
  blockIds?: number[],
): Promise<Job> {
  const body = blockIds?.length ? { block_ids: blockIds } : undefined;
  return postJson<Job>(`/scopes/${scopeId}/calcdiff`, body);
}

export function applyScopePlan(
  scopeId: number,
  planJobId: number,
): Promise<Job> {
  return postJson<Job>(`/scopes/${scopeId}/applyplanned`, {
    plan_job_id: planJobId,
  });
}

export function calculateScopeImport(
  scopeId: number,
  blockIds: number[],
): Promise<Job> {
  return postJson<Job>(`/scopes/${scopeId}/calcimport`, {
    block_ids: blockIds,
  });
}

export function importScopeResources(
  scopeId: number,
  resources: ImportResource[],
): Promise<Job> {
  return postJson<Job>(`/scopes/${scopeId}/doimport`, {
    import_resources: resources,
  });
}
