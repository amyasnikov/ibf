import { apiRequest, withQuery } from '../../api/client';
import type {
  AuditEntry,
  AuditList,
  ListResult,
  ScopeBrief,
} from '../../api/types';
import type { PageParams } from '../scopes/api';

export type ObjectEntityType =
  | 'block_template'
  | 'provider_type'
  | 'provider'
  | 'data_file';

export type AuditSource =
  | { kind: 'global' }
  | { kind: 'scope'; id: number }
  | { kind: 'team'; id: number }
  | { kind: 'user'; id: number }
  // An infra's entries, served by its owner team's list narrowed to the infra.
  | { kind: 'infra'; id: number; teamId: number }
  // A data source's entries, served by its owner team's list narrowed to the data source.
  | { kind: 'datasource'; id: number; teamId: number }
  // An entity's own entries, served by its owner team's list narrowed to the object.
  | { kind: 'object'; teamId: number; entityType: ObjectEntityType; id: number }
  // A block's entries, served by its scope's list narrowed to the block.
  | { kind: 'block'; scopeId: number; blockId: number };

export type AuditListParams = {
  page: number;
  size: number;
  detail?: boolean;
  q?: string;
  sort?: string;
};

export const auditKeys = {
  all: ['audit'] as const,
  detail: (id: number) => ['audit', 'detail', id] as const,
  list: (source: AuditSource, query: string) =>
    ['audit', 'list', source, query] as const,
};

export function auditListPath(source: AuditSource): string {
  if (source.kind === 'scope') return `/scopes/${source.id}/auditentries`;
  if (source.kind === 'block') return `/scopes/${source.scopeId}/auditentries`;
  if (source.kind === 'team') return `/teams/${source.id}/auditentries`;
  if (source.kind === 'user') return `/users/${source.id}/auditentries`;
  if (
    source.kind === 'infra' ||
    source.kind === 'datasource' ||
    source.kind === 'object'
  ) {
    return `/teams/${source.teamId}/auditentries`;
  }
  return '/auditentries';
}

export function auditListQuery(
  source: AuditSource,
  params: AuditListParams,
  criteria: URLSearchParams,
): string {
  const query = new URLSearchParams(criteria);
  if (source.kind === 'block') query.set('object', `block:${source.blockId}`);
  if (source.kind === 'infra') query.set('context_infra', String(source.id));
  if (source.kind === 'datasource') {
    query.set('context_datasource', String(source.id));
  }
  if (source.kind === 'object') {
    query.set('object', `${source.entityType}:${source.id}`);
  }
  return withQuery(auditListPath(source), params, query);
}

export function listAuditEntries(
  source: AuditSource,
  params: AuditListParams,
  criteria: URLSearchParams,
  signal?: AbortSignal,
): Promise<AuditList> {
  return apiRequest<AuditList>(auditListQuery(source, params, criteria), {
    signal,
  });
}

export function getAuditEntry(
  id: number,
  signal?: AbortSignal,
): Promise<AuditEntry> {
  return apiRequest<AuditEntry>(`/auditentries/${id}`, { signal });
}

export function listScopeOptions(
  params: PageParams,
  signal?: AbortSignal,
): Promise<ListResult<ScopeBrief>> {
  return apiRequest(withQuery('/scopes', params), { signal });
}
