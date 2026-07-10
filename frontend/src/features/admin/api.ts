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
  ListResult,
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
};

export type TeamListParams = {
  page: number;
  size: number;
  q?: string;
  sort?: string;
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

export function listUsers(params: UserListParams): Promise<UserList> {
  return apiRequest<UserList>(withQuery('/users', params));
}

async function allPages<Item>(
  load: (page: number) => Promise<ListResult<Item>>,
): Promise<Item[]> {
  const items: Item[] = [];
  for (let page = 1; ; page += 1) {
    const response = await load(page);
    items.push(...(response.items ?? []));
    if (response.last_page ?? true) return items;
  }
}

export function listAllUsers(): Promise<User[]> {
  return allPages((page) => listUsers({ page, size: 250, sort: 'username' }));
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

export function listTeams(params: TeamListParams): Promise<TeamList> {
  return apiRequest<TeamList>(withQuery('/teams', params));
}

export function listAllTeams(): Promise<Team[]> {
  return allPages((page) => listTeams({ page, size: 250, sort: 'short_name' }));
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
