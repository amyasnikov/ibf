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
  | { kind: 'team'; id: number };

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
    [
      'audit',
      'list',
      source.kind,
      source.kind === 'global' ? 0 : source.id,
      query,
    ] as const,
};

export function auditListPath(source: AuditSource): string {
  if (source.kind === 'scope') return `/scopes/${source.id}/auditentries`;
  if (source.kind === 'team') return `/teams/${source.id}/auditentries`;
  return '/auditentries';
}

export function listAuditEntries(
  source: AuditSource,
  params: AuditListParams,
  criteria: URLSearchParams,
  signal?: AbortSignal,
): Promise<AuditList> {
  return apiRequest<AuditList>(
    withQuery(auditListPath(source), params, criteria),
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
