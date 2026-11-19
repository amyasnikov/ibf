import type { components } from './schema';

const apiBasePath = '/api';

export type ApiErrorPayload = components['schemas']['api_rest.ApiError'];

export class ApiRequestError extends Error {
  readonly category: string | undefined;
  readonly extra: unknown;
  readonly status: number;

  constructor({
    status,
    category,
    detail,
    extra,
  }: {
    status: number;
    category?: string;
    detail: string;
    extra?: unknown;
  }) {
    super(detail);
    this.name = 'ApiRequestError';
    this.status = status;
    this.category = category;
    this.extra = extra;
  }
}

type ApiValidationExtra = {
  field_errors?: {
    field_name?: string;
    error_message?: string;
    schema_errors?: { path?: string; message?: string }[];
  }[];
  fields?: Record<string, string>;
  general_errors?: string[];
};

function validationExtra(error: unknown): ApiValidationExtra | undefined {
  if (
    !(error instanceof ApiRequestError) ||
    error.category !== 'validation' ||
    typeof error.extra !== 'object' ||
    error.extra === null
  ) {
    return undefined;
  }
  return error.extra as ApiValidationExtra;
}

export function getApiFieldError(
  error: unknown,
  fieldName: string,
  schemaPath?: string,
): string | undefined {
  const extra = validationExtra(error);
  const direct = extra?.field_errors?.find(
    (field) => field.field_name === fieldName,
  );

  if (schemaPath) {
    const expectedPaths = schemaPath.startsWith('$')
      ? [schemaPath]
      : [`$.${schemaPath}`, `$[${JSON.stringify(schemaPath)}]`];
    const schemaError = direct?.schema_errors?.find((item) =>
      expectedPaths.includes(item.path ?? ''),
    );
    return schemaError ? schemaError.message || 'invalid value' : undefined;
  }

  if (direct) return direct.error_message || 'invalid value';

  return extra?.fields?.[fieldName] === undefined
    ? undefined
    : 'already exists';
}

export function hasApiFieldErrors(error: unknown): boolean {
  const extra = validationExtra(error);
  return Boolean(
    extra?.field_errors?.length || Object.keys(extra?.fields ?? {}).length,
  );
}

export function getApiGeneralErrors(error: unknown): string[] {
  return validationExtra(error)?.general_errors ?? [];
}

function isApiErrorPayload(value: unknown): value is ApiErrorPayload {
  return typeof value === 'object' && value !== null && 'detail' in value;
}

async function readResponseBody(
  response: Response,
  decode: (body: string) => unknown = JSON.parse,
): Promise<unknown> {
  const body = await response.text();
  if (body === '') {
    return undefined;
  }

  try {
    return decode(body);
  } catch {
    return body;
  }
}

export function isAuthenticationError(error: unknown): boolean {
  return (
    error instanceof ApiRequestError &&
    (error.status === 401 || error.category === 'authentication')
  );
}

export function getApiErrorMessage(error: unknown): string {
  if (error instanceof ApiRequestError) {
    return error.message;
  }

  if (error instanceof Error) {
    return error.message;
  }

  return 'An unexpected error occurred.';
}

export async function apiRequest<T>(
  path: string,
  init: RequestInit = {},
  decode?: (body: string) => unknown,
): Promise<T> {
  if (!path.startsWith('/')) {
    throw new Error('API paths must start with /.');
  }

  const headers = new Headers(init.headers);
  if (init.body !== undefined && !headers.has('Content-Type')) {
    headers.set('Content-Type', 'application/json');
  }

  let response: Response;
  try {
    response = await fetch(`${apiBasePath}${path}`, {
      ...init,
      credentials: 'include',
      headers,
    });
  } catch (error) {
    if (init.signal?.aborted) throw error;
    throw new ApiRequestError({
      status: 0,
      detail:
        'Could not connect to the InfraBuffet API. Check that it is running.',
    });
  }

  const body = await readResponseBody(
    response,
    response.ok ? decode : undefined,
  );
  if (!response.ok) {
    if (isApiErrorPayload(body)) {
      throw new ApiRequestError({
        status: response.status,
        category: body.category,
        detail: body.detail ?? 'The API rejected this request.',
        extra: body.extra,
      });
    }

    throw new ApiRequestError({
      status: response.status,
      detail:
        typeof body === 'string' && body !== ''
          ? body
          : `The API returned ${response.status}.`,
    });
  }

  return body as T;
}

export function postJson<T>(path: string, body?: unknown): Promise<T> {
  return apiRequest<T>(path, {
    method: 'POST',
    body: body === undefined ? undefined : JSON.stringify(body),
  });
}

export function patchJson<T>(path: string, body: unknown): Promise<T> {
  return apiRequest<T>(path, {
    method: 'PATCH',
    body: JSON.stringify(body),
  });
}

export function deleteJson<T = void>(path: string, body?: unknown): Promise<T> {
  return apiRequest<T>(path, {
    method: 'DELETE',
    body: body === undefined ? undefined : JSON.stringify(body),
  });
}

type QueryValue = boolean | number | string | null | undefined;

export function withQuery(
  path: string,
  values: Record<string, QueryValue>,
  repeated?: URLSearchParams,
): string {
  const query = new URLSearchParams();
  for (const [key, value] of Object.entries(values)) {
    if (value !== undefined && value !== null && value !== '') {
      query.set(key, String(value));
    }
  }
  for (const [key, value] of repeated ?? []) query.append(key, value);
  const encoded = query.toString();
  return encoded === '' ? path : `${path}?${encoded}`;
}
