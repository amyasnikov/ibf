import { apiRequest, patchJson, postJson, withQuery } from '../../api/client';
import type { components } from '../../api/schema';
import type {
  BlockList,
  BlockTemplate,
  BlockTemplateBrief,
  BlockTemplateCreate,
  BlockTemplateList,
  DataFile,
  DataFileCreate,
  DataFileList,
  DataFileUpdate,
  DataSource,
  DataSourceList,
  Infra,
  InfraCreate,
  InfraList,
  InfraUpdate,
  Job,
  Provider,
  ProviderList,
  ProviderSyncConfig,
  ProviderSyncRequest,
  ProviderSyncUpdate,
  ProviderType,
  ProviderTypeBrief,
  ProviderTypeCreate,
  ProviderTypeList,
  TeamList,
  ScopeCreate,
  ScopeList,
} from '../../api/types';

type Schema<Name extends keyof components['schemas']> =
  components['schemas'][Name];

export type ProviderCreate = Omit<
  Schema<'github_com_amyasnikov_ibf_internal_service_provider.ProviderCreateRequest'>,
  'values'
> & { values: unknown };
export type ProviderUpdate = Omit<
  Schema<'github_com_amyasnikov_ibf_internal_service_provider.ProviderUpdateRequest'>,
  'values'
> & { values?: unknown };
export type ProviderTypeUpdate = Omit<
  Schema<'github_com_amyasnikov_ibf_internal_service_provider.ProviderTypeUpdateRequest'>,
  'default_values'
> & { default_values?: Record<string, unknown> };
export type BlockTemplateUpdate = Omit<
  Schema<'github_com_amyasnikov_ibf_internal_service_block.BlockTemplateUpdateRequest'>,
  'validator'
> & {
  validator?: Schema<'github_com_amyasnikov_ibf_internal_service_block.ValidatorUpdateRequest'> | null;
};

export type ListParams = {
  page: number;
  size: number;
  q: string;
  sort: string;
  mine?: boolean;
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
  scopes: (id: number, params: ListParams) =>
    ['infras', id, 'scopes', params] as const,
  templates: (id: number, params: ListParams) =>
    ['infras', id, 'block-templates', params] as const,
  template: (id: number) => ['block-templates', id] as const,
  templateBlocks: (infraId: number, id: number, params: ListParams) =>
    ['block-templates', id, 'blocks', infraId, params] as const,
  providerTypes: (id: number, params: ListParams) =>
    ['infras', id, 'provider-types', params] as const,
  providerType: (id: number) => ['provider-types', id] as const,
  providers: (id: number, params: ListParams & { provider_type?: number }) =>
    ['infras', id, 'providers', params] as const,
  provider: (id: number) => ['providers', id] as const,
  providerSync: (id: number) => ['infras', id, 'provider-sync'] as const,
  allProviderTypes: (id: number) =>
    ['infras', id, 'provider-types', 'all'] as const,
  dataSources: (teamId: number) => ['teams', teamId, 'data-sources'] as const,
  teams: ['teams', 'selectors'] as const,
};

export function listInfras(
  params: ListParams & { type?: string },
  signal?: AbortSignal,
): Promise<InfraList> {
  return apiRequest(withQuery('/infras', params), { signal });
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

export function listScopes(
  infraId: number,
  params: ListParams,
): Promise<ScopeList> {
  return apiRequest(withQuery('/scopes', { ...params, infra: infraId }));
}

export function createScope(
  payload: ScopeCreate,
): Promise<{ id?: number; name?: string }> {
  return postJson('/scopes', payload);
}

export function listBlockTemplates(
  infraId: number,
  params: ListParams & { id?: number },
  signal?: AbortSignal,
): Promise<BlockTemplateList> {
  return apiRequest(withQuery(`/infras/${infraId}/blocktemplates`, params), {
    signal,
  });
}

export async function findBlockTemplateBrief(
  infraId: number,
  id: number,
  signal?: AbortSignal,
): Promise<BlockTemplateBrief | undefined> {
  const result = await listBlockTemplates(
    infraId,
    { page: 1, size: 1, q: '', sort: 'name', id },
    signal,
  );
  return result.items?.[0];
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
  infraId: number,
  templateId: number,
  params: ListParams,
): Promise<BlockList> {
  return apiRequest(
    withQuery(`/infras/${infraId}/blocks`, {
      ...params,
      block_template: templateId,
    }),
  );
}

export function listProviderTypes(
  infraId: number,
  params: ListParams & { id?: number },
  signal?: AbortSignal,
): Promise<ProviderTypeList> {
  return apiRequest(withQuery(`/infras/${infraId}/providertypes`, params), {
    signal,
  });
}

export async function findProviderTypeBrief(
  infraId: number,
  id: number,
  signal?: AbortSignal,
): Promise<ProviderTypeBrief | undefined> {
  const result = await listProviderTypes(
    infraId,
    { page: 1, size: 1, q: '', sort: 'name', id },
    signal,
  );
  return result.items?.[0];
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

export function listAllProviderTypes(
  infraId: number,
): Promise<ProviderTypeBrief[]> {
  return allItems<ProviderTypeBrief>(`/infras/${infraId}/providertypes`, {
    sort: 'name',
  });
}

export function getProviderSync(infraId: number): Promise<ProviderSyncConfig> {
  return apiRequest(`/infras/${infraId}/providersync`);
}

export function updateProviderSync(
  infraId: number,
  payload: ProviderSyncUpdate,
): Promise<void> {
  return patchJson(`/infras/${infraId}/providersync`, payload);
}

export function runProviderSync(
  infraId: number,
  payload: ProviderSyncRequest = {},
): Promise<Job> {
  return postJson(`/infras/${infraId}/providersync`, payload);
}

export function listProviders(
  infraId: number,
  params: ListParams & { provider_type?: number },
  signal?: AbortSignal,
): Promise<ProviderList> {
  return apiRequest(withQuery(`/infras/${infraId}/providers`, params), {
    signal,
  });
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

export function listTeamDataSourceOptions(
  teamId: number,
  params: ListParams,
  signal?: AbortSignal,
): Promise<DataSourceList> {
  return apiRequest(
    withQuery('/datasources', {
      page: params.page,
      size: params.size,
      q: params.q,
      sort: params.sort,
      team: teamId,
    }),
    { signal },
  );
}

export function getDataSource(id: number): Promise<DataSource> {
  return apiRequest(`/datasources/${id}`);
}

export function listTeamOptions(
  params: ListParams,
  signal?: AbortSignal,
): Promise<TeamList> {
  return apiRequest(withQuery('/teams', params), { signal });
}

export function listAllInfraScopes(infraId: number) {
  return allItems<NonNullable<ScopeList['items']>[number]>('/scopes', {
    infra: infraId,
    sort: 'name',
  });
}

export function listAllDataFiles(dataSourceId: number): Promise<DataFile[]> {
  return allItems<DataFile>(`/datasources/${dataSourceId}/files`, {
    sort: 'path',
  });
}

export function listDataFiles(
  dataSourceId: number,
  params: ListParams & { path?: string },
  signal?: AbortSignal,
): Promise<DataFileList> {
  return apiRequest(withQuery(`/datasources/${dataSourceId}/files`, params), {
    signal,
  });
}

export async function findDataFileByPath(
  dataSourceId: number,
  path: string,
  signal?: AbortSignal,
): Promise<DataFile | null> {
  const result = await listDataFiles(
    dataSourceId,
    { page: 1, size: 1, q: '', sort: 'path', path },
    signal,
  );
  return result.items?.[0] ?? null;
}

export function createDataFile(
  dataSourceId: number,
  payload: DataFileCreate,
): Promise<{ id?: number; path?: string }> {
  return postJson(`/datasources/${dataSourceId}/files`, payload);
}

export const JS_VALIDATE_CONTENTS = 'js_validate';

export function updateDataFile(
  fileId: number,
  payload: DataFileUpdate,
): Promise<void> {
  return patchJson(`/files/${fileId}`, payload);
}

export function createValidatorDataFile(
  dataSourceId: number,
  path: string,
  data: string,
): Promise<{ id?: number; path?: string }> {
  return createDataFile(dataSourceId, {
    path,
    data,
    validate_contents: JS_VALIDATE_CONTENTS,
  });
}

export function updateValidatorDataFile(
  fileId: number,
  data: string,
): Promise<void> {
  return updateDataFile(fileId, {
    data,
    validate_contents: JS_VALIDATE_CONTENTS,
  });
}
