import { apiRequest, withQuery } from '../../api/client';
import type {
  AuditEntry,
  AuditList,
  ListResult,
  ScopeBrief,
} from '../../api/types';
import type { PageParams } from '../scopes/api';

export type AuditSource =
  | { kind: 'global' }
  | { kind: 'scope'; id: number }
  | { kind: 'team'; id: number }
  // An infra's entries, served by its owner team's list narrowed to the infra.
  | { kind: 'infra'; id: number; teamId: number }
  // A block's entries, served by its scope's list narrowed to the block.
  | { kind: 'block'; scopeId: number; blockId: number };

export type AuditListParams = {
  page: number;
  size: number;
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
  if (source.kind === 'infra') return `/teams/${source.teamId}/auditentries`;
  return '/auditentries';
}

export function listAuditEntries(
  source: AuditSource,
  params: AuditListParams,
  criteria: URLSearchParams,
  signal?: AbortSignal,
): Promise<AuditList> {
  const query = new URLSearchParams(criteria);
  if (source.kind === 'block') query.set('object', `block:${source.blockId}`);
  if (source.kind === 'infra') query.set('context_infra', String(source.id));
  return apiRequest<AuditList>(
    withQuery(auditListPath(source), params, query),
    { signal },
  );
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
