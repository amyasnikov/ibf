export type RESTHeaderDraft = {
  id: number;
  name: string;
  value: string;
  secret: boolean;
  storedSecret: boolean;
};

export type RESTPaginationDraft = {
  queryParam: string;
  startFrom: string;
  incrementBy: string;
};

export type RESTEndpointDraft = {
  id: number;
  path: string;
  file: string;
  jq: string;
  pagination?: RESTPaginationDraft;
};

export type RESTDataSourceDraft = {
  baseUrl: string;
  maxParallel: string;
  headers: RESTHeaderDraft[];
  endpoints: RESTEndpointDraft[];
  nextRowId: number;
};

export function record(value: unknown): Record<string, unknown> {
  return value && typeof value === 'object' && !Array.isArray(value)
    ? (value as Record<string, unknown>)
    : {};
}

export function stringValue(values: Record<string, unknown>, key: string) {
  return typeof values[key] === 'string' ? values[key] : '';
}

function text(value: unknown): string {
  return typeof value === 'string' || typeof value === 'number'
    ? String(value)
    : '';
}

function list(value: unknown): unknown[] {
  return Array.isArray(value) ? value : [];
}

export function restDataSourceDraft(values?: unknown): RESTDataSourceDraft {
  const source = record(values);
  const headers = list(source.headers).map((value, index) => {
    const header = record(value);
    const secret = header.secret === true;
    return {
      id: index + 1,
      name: text(header.name),
      value: text(header.value),
      secret,
      storedSecret: secret && !Object.hasOwn(header, 'value'),
    };
  });
  const endpoints = list(source.endpoints).map((value, index) => {
    const endpoint = record(value);
    const pagination = record(endpoint.pagination);
    return {
      id: headers.length + index + 1,
      path: text(endpoint.path),
      file: text(endpoint.file),
      jq: text(endpoint.jq),
      pagination: endpoint.pagination
        ? {
            queryParam: text(pagination.query_param),
            startFrom: text(pagination.start_from) || '1',
            incrementBy: text(pagination.increment_by) || '1',
          }
        : undefined,
    };
  });
  return {
    baseUrl: text(source.base_url),
    maxParallel: text(source.max_parallel) || '5',
    headers,
    endpoints,
    nextRowId: headers.length + endpoints.length + 1,
  };
}

export function restDataSourceTypeValues(
  draft: RESTDataSourceDraft,
  editing: boolean,
): Record<string, unknown> {
  return {
    base_url: draft.baseUrl.trim(),
    max_parallel: Number(draft.maxParallel),
    headers: draft.headers.map((header) => ({
      name: header.name.trim(),
      secret: header.secret,
      ...(!header.secret ||
      !editing ||
      !header.storedSecret ||
      header.value !== ''
        ? { value: header.value }
        : {}),
    })),
    endpoints: draft.endpoints.map((endpoint) => ({
      path: endpoint.path.trim(),
      file: endpoint.file.trim(),
      ...(endpoint.jq.trim() ? { jq: endpoint.jq.trim() } : {}),
      ...(endpoint.pagination
        ? {
            pagination: {
              query_param: endpoint.pagination.queryParam.trim(),
              start_from: Number(endpoint.pagination.startFrom),
              increment_by: Number(endpoint.pagination.incrementBy),
            },
          }
        : {}),
    })),
  };
}
