import type { components } from './schema';
import { apiRequest, postJson } from './client';

export type CurrentUser =
  components['schemas']['github_com_amyasnikov_iacinator_internal_service_auth.UserDTO'];
export type LoginRequest =
  components['schemas']['github_com_amyasnikov_iacinator_internal_service_auth.LoginRequest'];
export type LoginResponse =
  components['schemas']['github_com_amyasnikov_iacinator_internal_service_auth.LoginResponse'];

export const currentUserQueryKey = ['auth', 'current-user'] as const;

export function getCurrentUser(): Promise<CurrentUser> {
  return apiRequest<CurrentUser>('/users/me');
}

export function login(credentials: LoginRequest): Promise<LoginResponse> {
  return postJson<LoginResponse>('/login', credentials);
}

export function logout(): Promise<void> {
  return postJson<void>('/logout');
}
