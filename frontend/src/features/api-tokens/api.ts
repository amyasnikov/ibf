import { apiRequest, withQuery } from '../../api/client';
import type { components } from '../../api/schema';
import type { TokenGrantFilterKey } from './grants';

type Schemas = components['schemas'];
type GeneratedToken =
  Schemas['github_com_amyasnikov_infrabuf_internal_service_auth.ApiTokenDTO'];
export type ApiToken = Omit<GeneratedToken, 'id' | 'expires_at'> & {
  id: string;
  expires_at?: string | null;
};
export type TokenCreate = Omit<
  Schemas['github_com_amyasnikov_infrabuf_internal_service_auth.ApiTokenCreateRequest'],
  'expires_at'
> & {
  expires_at?: string | null;
  user_id?: number;
};
type TokenList = Omit<Schemas['api_rest.ApiTokenListResponse'], 'items'> & {
  items?: ApiToken[];
};
type TokenCreated = ApiToken &
  Pick<
    Schemas['github_com_amyasnikov_infrabuf_internal_service_auth.ApiTokenCreateResponse'],
    'token'
  >;
export type TokenListParams = {
  page: number;
  size: number;
  sort: string;
  q?: string;
  name?: string;
  user?: number;
} & Partial<Record<TokenGrantFilterKey, boolean>>;
export const tokenKeys = {
  all: ['api-tokens'] as const,
  list: (admin: boolean, query: string) =>
    ['api-tokens', 'list', admin, query] as const,
  detail: (id: string) => ['api-tokens', 'detail', id] as const,
};

export function decodeTokens(body: string): unknown {
  // Match JSON strings first so numbers inside names and secrets remain untouched.
  const exact = body.replace(
    /"(?:[^"\\]|\\.)*"|-?\d+(?:\.\d+)?(?:[eE][+-]?\d+)?/g,
    (value) =>
      /^-?\d+$/.test(value) && !Number.isSafeInteger(Number(value))
        ? `"${value}"`
        : value,
  );
  const parsed = JSON.parse(exact) as Record<string, unknown>;
  const normalize = (token: Record<string, unknown>) => ({
    ...token,
    id: String(token.id),
  });
  return Array.isArray(parsed.items)
    ? { ...parsed, items: parsed.items.map(normalize) }
    : normalize(parsed);
}

export function listTokens(
  params: TokenListParams,
  admin: boolean,
  signal?: AbortSignal,
): Promise<TokenList> {
  return apiRequest(
    withQuery('/apitokens', { ...params, ...(admin ? {} : { mine: true }) }),
    { signal },
    decodeTokens,
  );
}
export function getToken(id: string, signal?: AbortSignal): Promise<ApiToken> {
  return apiRequest(`/apitokens/${id}`, { signal }, decodeTokens);
}
export function createToken(body: TokenCreate): Promise<TokenCreated> {
  return apiRequest(
    '/apitokens',
    { method: 'POST', body: JSON.stringify(body) },
    decodeTokens,
  );
}
