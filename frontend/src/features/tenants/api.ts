import { apiRequest, patchJson, postJson, withQuery } from '../../api/client';
import type {
  Block,
  BlockCreate,
  BlockList,
  BlockTemplate,
  BlockUpdate,
  Infra,
  InfraBrief,
  Job,
  ListResult,
  Provider,
  Team,
  Tenant,
  TenantCreate,
  TenantList,
  TenantUpdate,
} from '../../api/types';

type QueryParams = Record<string, boolean | number | string | null | undefined>;

export type PageParams = {
  page: number;
  size?: number;
  q?: string;
  sort?: string;
  name?: string;
};

export const tenantKeys = {
  all: ['tenants'] as const,
  list: (params: QueryParams) => ['tenants', 'list', params] as const,
  detail: (id: number) => ['tenants', 'detail', id] as const,
  block: (id: number) => ['blocks', 'detail', id] as const,
  blocks: (id: number, params?: QueryParams) =>
    ['tenants', id, 'blocks', params ?? 'all'] as const,
};

export const infraKeys = {
  all: ['infras'] as const,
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

export function listTenants(
  params: PageParams & { infraId?: number },
): Promise<TenantList> {
  return apiRequest<TenantList>(
    withQuery('/tenants', {
      page: params.page,
      size: params.size ?? 50,
      q: params.q,
      sort: params.sort,
      infra_id: params.infraId,
      name: params.name,
    }),
  );
}

export function listAllTenants(): Promise<Tenant[]> {
  return allPages<Tenant>('/tenants', { sort: 'name' });
}

export function getTenant(id: number): Promise<Tenant> {
  return apiRequest<Tenant>(`/tenants/${id}`);
}

export function createTenant(body: TenantCreate): Promise<unknown> {
  return postJson('/tenants', body);
}

export function updateTenant(id: number, body: TenantUpdate): Promise<unknown> {
  return patchJson(`/tenants/${id}`, body);
}

export function listAllInfras(): Promise<InfraBrief[]> {
  return allPages<InfraBrief>('/infras', { sort: 'name' });
}

export function getInfra(id: number): Promise<Infra> {
  return apiRequest<Infra>(`/infras/${id}`);
}

export function listBlocks(
  tenantId: number,
  params: PageParams & { blockTemplate?: number },
  signal?: AbortSignal,
): Promise<BlockList> {
  return apiRequest<BlockList>(
    withQuery(`/tenants/${tenantId}/blocks`, {
      page: params.page,
      size: params.size ?? 50,
      q: params.q,
      sort: params.sort,
      name: params.name,
      block_template: params.blockTemplate,
    }),
    { signal },
  );
}

export function createBlock(
  tenantId: number,
  body: BlockCreate,
): Promise<unknown> {
  return postJson(`/tenants/${tenantId}/blocks`, body);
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
  params: PageParams & { providerType?: number },
  signal?: AbortSignal,
): Promise<ListResult<Provider>> {
  return apiRequest(
    withQuery(`/infras/${infraId}/providers`, {
      ...params,
      provider_type: params.providerType,
    }),
    { signal },
  );
}

export function calculateTenantDiff(
  tenantId: number,
  blockIds?: number[],
): Promise<Job> {
  const body = blockIds?.length ? { block_ids: blockIds } : undefined;
  return postJson<Job>(`/tenants/${tenantId}/calcdiff`, body);
}

export function applyTenantPlan(
  tenantId: number,
  planJobId: number,
): Promise<Job> {
  return postJson<Job>(`/tenants/${tenantId}/applyplanned`, {
    plan_job_id: planJobId,
  });
}
