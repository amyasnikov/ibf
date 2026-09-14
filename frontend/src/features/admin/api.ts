import type { components } from '../../api/schema';
import {
  apiRequest,
  deleteJson,
  patchJson,
  postJson,
  withQuery,
} from '../../api/client';
import type {
  Team,
  TeamCreate,
  TeamList,
  TeamUpdate,
  User,
  UserCreate,
  UserList,
  UserUpdate,
} from '../../api/types';

type UserCreateResponse =
  components['schemas']['github_com_amyasnikov_iacinator_internal_service_auth.UserCreateResponse'];
type TeamCreateResponse =
  components['schemas']['github_com_amyasnikov_iacinator_internal_service_auth.TeamCreateResponse'];
type TeamMembersRequest =
  components['schemas']['github_com_amyasnikov_iacinator_internal_service_auth.TeamMembersRequest'];
type MessageResponse = components['schemas']['api_rest.MessageResponse'];

export type UserListParams = {
  page: number;
  size: number;
  q?: string;
  sort?: string;
  is_superuser?: boolean;
  identity_source?: string;
};

export type TeamListParams = {
  page: number;
  size: number;
  q?: string;
  sort?: string;
  identity_source?: string;
};

export const userKeys = {
  all: ['users'] as const,
  detail: (id: number) => ['users', 'detail', id] as const,
  list: (query: string) => ['users', 'list', query] as const,
};

export const teamKeys = {
  all: ['teams'] as const,
  detail: (id: number) => ['teams', 'detail', id] as const,
  list: (query: string) => ['teams', 'list', query] as const,
  members: (id: number) => ['teams', 'detail', id, 'members'] as const,
};

export function listUsers(
  params: UserListParams,
  signal?: AbortSignal,
): Promise<UserList> {
  return apiRequest<UserList>(withQuery('/users', params), { signal });
}

export function getUser(id: number): Promise<User> {
  return apiRequest<User>(`/users/${id}`);
}

export function createUser(body: UserCreate): Promise<UserCreateResponse> {
  return postJson<UserCreateResponse>('/users', body);
}

export function updateUser(
  id: number,
  body: UserUpdate,
): Promise<MessageResponse> {
  return patchJson<MessageResponse>(`/users/${id}`, body);
}

export function listTeams(
  params: TeamListParams,
  signal?: AbortSignal,
): Promise<TeamList> {
  return apiRequest<TeamList>(withQuery('/teams', params), { signal });
}

export function getTeam(id: number): Promise<Team> {
  return apiRequest<Team>(`/teams/${id}`);
}

export function createTeam(body: TeamCreate): Promise<TeamCreateResponse> {
  return postJson<TeamCreateResponse>('/teams', body);
}

export function updateTeam(
  id: number,
  body: TeamUpdate,
): Promise<MessageResponse> {
  return patchJson<MessageResponse>(`/teams/${id}`, body);
}

export function listTeamMembers(id: number): Promise<User[]> {
  return apiRequest<User[]>(`/teams/${id}/members`);
}

export function addTeamMembers(
  id: number,
  users: TeamMembersRequest['users'],
): Promise<MessageResponse> {
  return postJson<MessageResponse>(`/teams/${id}/members`, { users });
}

export function removeTeamMembers(
  id: number,
  users: TeamMembersRequest['users'],
): Promise<void> {
  return deleteJson(`/teams/${id}/members`, { users });
}
