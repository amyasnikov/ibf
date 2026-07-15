import { apiRequest, patchJson, postJson, withQuery } from '../../api/client';
import type {
  DataFileCreate,
  DataFileFull,
  DataFileList,
  DataFileUpdate,
  DataSource,
  DataSourceCreate,
  DataSourceList,
  DataSourceUpdate,
  Job,
  TeamList,
} from '../../api/types';

export const dataSourceKeys = {
  all: ['data-sources'] as const,
  team: (teamId: number, query: string) =>
    ['data-sources', 'team', teamId, query] as const,
  detail: (id: number) => ['data-sources', id] as const,
  files: (id: number, query: string) =>
    ['data-sources', id, 'files', query] as const,
  file: (id: number) => ['files', id] as const,
};

export function listTeams(): Promise<TeamList> {
  return listAllTeams();
}

export function listTeamOptions(
  params: { page: number; size: number; q: string; sort: string },
  signal?: AbortSignal,
): Promise<TeamList> {
  return apiRequest<TeamList>(withQuery('/teams', params), { signal });
}

async function listAllTeams(): Promise<TeamList> {
  const items: NonNullable<TeamList['items']> = [];
  let page = 1;
  while (true) {
    const result = await apiRequest<TeamList>(
      withQuery('/teams', { page, size: 200, sort: 'short_name' }),
    );
    items.push(...(result.items ?? []));
    if (result.last_page ?? true) {
      return { items, total: result.total ?? items.length, last_page: true };
    }
    page += 1;
  }
}

export function listDataSources(
  teamId: number,
  values: Record<string, string | number | undefined>,
): Promise<DataSourceList> {
  return apiRequest<DataSourceList>(
    withQuery(`/teams/${teamId}/datasources`, values),
  );
}

export function getDataSource(id: number): Promise<DataSource> {
  return apiRequest<DataSource>(`/datasources/${id}`);
}

export function createDataSource(
  teamId: number,
  request: DataSourceCreate,
): Promise<{ id?: number }> {
  return postJson(`/teams/${teamId}/datasources`, request);
}

export function updateDataSource(
  id: number,
  request: DataSourceUpdate,
): Promise<void> {
  return patchJson(`/datasources/${id}`, request);
}

export function syncDataSource(id: number): Promise<Job> {
  return postJson<Job>(`/datasources/${id}/sync`);
}

export function getJob(id: number): Promise<Job> {
  return apiRequest<Job>(`/jobs/${id}`);
}

export function listFiles(
  dataSourceId: number,
  values: Record<string, string | number | undefined>,
): Promise<DataFileList> {
  return apiRequest<DataFileList>(
    withQuery(`/datasources/${dataSourceId}/files`, values),
  );
}

export function getFile(id: number): Promise<DataFileFull> {
  return apiRequest<DataFileFull>(`/files/${id}`);
}

export function createFile(
  dataSourceId: number,
  request: DataFileCreate,
): Promise<{ id?: number }> {
  return postJson(`/datasources/${dataSourceId}/files`, request);
}

export function updateFile(id: number, request: DataFileUpdate): Promise<void> {
  return patchJson(`/files/${id}`, request);
}
