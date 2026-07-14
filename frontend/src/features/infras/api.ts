import { apiRequest, patchJson, postJson, withQuery } from '../../api/client';
import type { components } from '../../api/schema';
import type {
  BlockList,
  BlockTemplate,
  BlockTemplateCreate,
  BlockTemplateList,
  DataFile,
  DataFileCreate,
  DataSource,
  DataSourceList,
  Infra,
  InfraCreate,
  InfraList,
  InfraUpdate,
  Job,
  Provider,
  ProviderList,
  ProviderType,
  ProviderTypeCreate,
  ProviderTypeList,
  TeamList,
  Team,
  TenantCreate,
  TenantList,
} from '../../api/types';

type Schema<Name extends keyof components['schemas']> =
  components['schemas'][Name];

export type ProviderCreate = Omit<
  Schema<'github_com_amyasnikov_iacinator_internal_service_provider.ProviderCreateRequest'>,
  'values'
> & { values: unknown };
export type ProviderUpdate = Omit<
  Schema<'github_com_amyasnikov_iacinator_internal_service_provider.ProviderUpdateRequest'>,
  'values'
> & { values?: unknown };
export type ProviderTypeUpdate =
  Schema<'github_com_amyasnikov_iacinator_internal_service_provider.ProviderTypeUpdateRequest'>;
export type BlockTemplateUpdate = Omit<
  Schema<'github_com_amyasnikov_iacinator_internal_service_block.BlockTemplateUpdateRequest'>,
  'validator'
> & {
  validator?: Schema<'github_com_amyasnikov_iacinator_internal_service_block.ValidatorUpdateRequest'> | null;
};

export type ListParams = {
  page: number;
  size: number;
  q: string;
  sort: string;
};

async function allItems<Item>(
  path: string,
  params: Record<string, string | number | undefined> = {},
): Promise<Item[]> {
  const items: Item[] = [];
  for (let page = 1; ; page += 1) {
    const result = await apiRequest<{
      items?: Item[];
      last_page?: boolean;
    }>(withQuery(path, { ...params, page, size: 200 }));
    items.push(...(result.items ?? []));
    if (result.last_page ?? true) return items;
  }
}

export const infraKeys = {
  all: ['infras'] as const,
  list: (params: ListParams & { type?: string }) =>
    ['infras', 'list', params] as const,
  detail: (id: number) => ['infras', 'detail', id] as const,
  tenants: (id: number, params: ListParams) =>
    ['infras', id, 'tenants', params] as const,
  templates: (id: number, params: ListParams) =>
    ['infras', id, 'block-templates', params] as const,
  template: (id: number) => ['block-templates', id] as const,
  templateBlocks: (id: number, params: ListParams) =>
    ['block-templates', id, 'blocks', params] as const,
  providerTypes: (id: number, params: ListParams) =>
    ['infras', id, 'provider-types', params] as const,
  providerType: (id: number) => ['provider-types', id] as const,
  providers: (id: number, params: ListParams) =>
    ['infras', id, 'providers', params] as const,
  provider: (id: number) => ['providers', id] as const,
  dataSources: (teamId: number) => ['teams', teamId, 'data-sources'] as const,
  teams: ['teams', 'selectors'] as const,
};

export function listInfras(
  params: ListParams & { type?: string },
): Promise<InfraList> {
  return apiRequest(withQuery('/infras', params));
}

export function getInfra(id: number): Promise<Infra> {
  return apiRequest(`/infras/${id}`);
}

export function createInfra(payload: InfraCreate): Promise<{ id?: number }> {
  return postJson('/infras', payload);
}

export function updateInfra(id: number, payload: InfraUpdate): Promise<void> {
  return patchJson(`/infras/${id}`, payload);
}

export function listTenants(
  infraId: number,
  params: ListParams,
): Promise<TenantList> {
  return apiRequest(withQuery('/tenants', { ...params, infra_id: infraId }));
}

export function createTenant(payload: TenantCreate): Promise<{ id?: number }> {
  return postJson('/tenants', payload);
}

export function listBlockTemplates(
  infraId: number,
  params: ListParams,
): Promise<BlockTemplateList> {
  return apiRequest(withQuery(`/infras/${infraId}/blocktemplates`, params));
}

export function getBlockTemplate(id: number): Promise<BlockTemplate> {
  return apiRequest(`/blocktemplates/${id}`);
}

export function createBlockTemplate(
  infraId: number,
  payload: BlockTemplateCreate,
): Promise<{ id?: number }> {
  return postJson(`/infras/${infraId}/blocktemplates`, payload);
}

export function updateBlockTemplate(
  id: number,
  payload: BlockTemplateUpdate,
): Promise<void> {
  return patchJson(`/blocktemplates/${id}`, payload);
}

export function listTemplateBlocks(
  templateId: number,
  params: ListParams,
): Promise<BlockList> {
  return apiRequest(withQuery(`/blocktemplates/${templateId}/blocks`, params));
}

export function listProviderTypes(
  infraId: number,
  params: ListParams,
): Promise<ProviderTypeList> {
  return apiRequest(withQuery(`/infras/${infraId}/providertypes`, params));
}

export function getProviderType(id: number): Promise<ProviderType> {
  return apiRequest(`/providertypes/${id}`);
}

export function createProviderType(
  infraId: number,
  payload: ProviderTypeCreate,
): Promise<{ id?: number }> {
  return postJson(`/infras/${infraId}/providertypes`, payload);
}

export function updateProviderType(
  id: number,
  payload: ProviderTypeUpdate,
): Promise<void> {
  return patchJson(`/providertypes/${id}`, payload);
}

export function syncProviderType(id: number): Promise<Job> {
  return postJson(`/providertypes/${id}/schemasync`);
}

export function listProviders(
  infraId: number,
  params: ListParams,
): Promise<ProviderList> {
  return apiRequest(withQuery(`/infras/${infraId}/providers`, params));
}

export function getProvider(id: number): Promise<Provider> {
  return apiRequest(`/providers/${id}`);
}

export function createProvider(
  infraId: number,
  payload: ProviderCreate,
): Promise<{ id?: number }> {
  return postJson(`/infras/${infraId}/providers`, payload);
}

export function updateProvider(
  id: number,
  payload: ProviderUpdate,
): Promise<void> {
  return patchJson(`/providers/${id}`, payload);
}

export function listTeamDataSources(teamId: number): Promise<DataSourceList> {
  return allItems<DataSource>(`/teams/${teamId}/datasources`, {
    sort: 'name',
  }).then((items) => ({ items, total: items.length, last_page: true }));
}

export function listTeams(): Promise<TeamList> {
  return allItems<Team>('/teams', { sort: 'short_name' }).then((items) => ({
    items,
    total: items.length,
    last_page: true,
  }));
}

export function listAllProviders(infraId: number): Promise<Provider[]> {
  return allItems<Provider>(`/infras/${infraId}/providers`, { sort: 'name' });
}

export function listAllProviderTypes(infraId: number): Promise<ProviderType[]> {
  return allItems<ProviderType>(`/infras/${infraId}/providertypes`, {
    sort: 'name',
  });
}

export function listAllBlockTemplates(
  infraId: number,
): Promise<BlockTemplate[]> {
  return allItems<BlockTemplate>(`/infras/${infraId}/blocktemplates`, {
    sort: 'name',
  });
}

export function listAllInfraTenants(infraId: number) {
  return allItems<NonNullable<TenantList['items']>[number]>('/tenants', {
    infra_id: infraId,
    sort: 'name',
  });
}

export function listAllDataFiles(dataSourceId: number): Promise<DataFile[]> {
  return allItems<DataFile>(`/datasources/${dataSourceId}/files`, {
    sort: 'path',
  });
}

export function createDataFile(
  dataSourceId: number,
  payload: DataFileCreate,
): Promise<{ id?: number; path?: string }> {
  return postJson(`/datasources/${dataSourceId}/files`, payload);
}
