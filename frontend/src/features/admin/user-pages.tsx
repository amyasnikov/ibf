import { useState, type FormEvent, type ReactNode } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Pencil, Plus, Trash2, UserPlus } from 'lucide-react';
import {
  Link,
  useNavigate,
  useParams,
  useSearchParams,
} from 'react-router-dom';

import { currentUserQueryKey } from '../../api/auth';
import type { User, UserCreate, UserUpdate } from '../../api/types';
import { ApiErrorBanner } from '../../components/api-error-banner';
import { DeletePreviewDialog } from '../../components/delete-preview-dialog';
import {
  ENTITY_PICKER_PAGE_SIZE,
  EntityPicker,
  toEntityPage,
} from '../../components/entity-picker';
import { formatDate } from '../../components/format';
import { Modal } from '../../components/modal';
import { PageHeader } from '../../components/page-header';
import {
  DetailGrid,
  EmptyState,
  PageContent,
  Panel,
} from '../../components/page';
import {
  Pagination,
  SearchForm,
  ServerTable,
  type TableColumn,
} from '../../components/server-table';
import { StatusBadge } from '../../components/status-badge';
import { ChangelogPanel, ChangelogTabs } from '../audit';
import { useCurrentUser } from '../auth/use-current-user';
import {
  addTeamMembers,
  createUser,
  getUser,
  listTeams,
  listUsers,
  removeTeamMembers,
  teamKeys,
  updateUser,
  userKeys,
} from './api';
import { InvalidAdminEntity, ReadOnlyNotice } from './admin-utils';
import { positiveInt } from './params';
import { SecretInput } from '../../components/secret-input';

function CreateUserDialog({
  onClose,
  onCreated,
}: {
  onClose: () => void;
  onCreated: (id: number | undefined) => void;
}) {
  const [username, setUsername] = useState('');
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [isSuperuser, setIsSuperuser] = useState(false);
  const mutation = useMutation({
    mutationFn: (body: UserCreate) => createUser(body),
    onSuccess: (created) => onCreated(created.id),
  });

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    mutation.mutate({
      username: username.trim(),
      email: email.trim(),
      password,
      is_superuser: isSuperuser,
    });
  }

  return (
    <Modal
      description="Create credentials and choose the account's global role."
      onClose={onClose}
      open
      title="Create user"
    >
      <form onSubmit={submit}>
        <div className="space-y-4 p-5">
          {mutation.error ? <ApiErrorBanner error={mutation.error} /> : null}
          <label className="block">
            <span className="icn-label">Username</span>
            <input
              autoComplete="off"
              autoFocus
              className="icn-input"
              disabled={mutation.isPending}
              maxLength={255}
              onChange={(event) => setUsername(event.target.value)}
              required
              value={username}
            />
          </label>
          <label className="block">
            <span className="icn-label">Email</span>
            <input
              autoComplete="off"
              className="icn-input"
              disabled={mutation.isPending}
              maxLength={255}
              onChange={(event) => setEmail(event.target.value)}
              required
              type="email"
              value={email}
            />
          </label>
          <label className="block">
            <span className="icn-label">Password</span>
            <SecretInput
              autoComplete="new-password"
              disabled={mutation.isPending}
              minLength={8}
              onChange={(event) => setPassword(event.target.value)}
              required
              revealLabel="password"
              value={password}
            />
          </label>
          <label className="flex items-center gap-2 text-sm text-slate-800">
            <input
              checked={isSuperuser}
              className="size-4 rounded border-slate-300"
              disabled={mutation.isPending}
              onChange={(event) => setIsSuperuser(event.target.checked)}
              type="checkbox"
            />
            Superuser
          </label>
        </div>
        <footer className="flex justify-end gap-2 border-t border-slate-200 px-5 py-4">
          <button
            className="icn-button-secondary"
            disabled={mutation.isPending}
            onClick={onClose}
            type="button"
          >
            Cancel
          </button>
          <button
            className="icn-button-primary"
            disabled={mutation.isPending}
            type="submit"
          >
            <UserPlus aria-hidden="true" className="size-4" />
            {mutation.isPending ? 'Creating…' : 'Create user'}
          </button>
        </footer>
      </form>
    </Modal>
  );
}

export function UsersPage() {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const currentUser = useCurrentUser();
  const [searchParams, setSearchParams] = useSearchParams();
  const [createOpen, setCreateOpen] = useState(false);
  const page = positiveInt(searchParams.get('page'), 1);
  const size = positiveInt(searchParams.get('size'), 50);
  const q = searchParams.get('q') ?? '';
  const sort = searchParams.get('sort') ?? '';
  const superuserFilter = searchParams.get('is_superuser') ?? '';
  const identitySource = searchParams.get('identity_source') ?? '';
  const queryString = searchParams.toString();
  const users = useQuery({
    queryKey: userKeys.list(queryString),
    queryFn: () =>
      listUsers({
        page,
        size,
        q,
        sort,
        identity_source: identitySource,
        is_superuser:
          superuserFilter === 'true'
            ? true
            : superuserFilter === 'false'
              ? false
              : undefined,
      }),
  });
  const superuser = currentUser.data?.is_superuser === true;

  function update(values: Record<string, string | number | undefined>) {
    setSearchParams((current) => {
      const next = new URLSearchParams(current);
      for (const [key, value] of Object.entries(values)) {
        if (value === undefined || value === '') next.delete(key);
        else next.set(key, String(value));
      }
      return next;
    });
  }

  const columns: TableColumn<User>[] = [
    {
      key: 'username',
      label: 'Username',
      sortKey: 'username',
      render: (user) =>
        user.id === undefined ? (
          (user.username ?? '—')
        ) : (
          <span className="inline-flex items-center gap-2">
            <Link className="icn-link" to={`/admin/users/${user.id}`}>
              {user.username ?? `User #${user.id}`}
            </Link>
            {user.identity_source === 'ldap' && <StatusBadge>LDAP</StatusBadge>}
          </span>
        ),
    },
    {
      key: 'email',
      label: 'Email',
      sortKey: 'email',
      render: (user) => user.email ?? '—',
    },
    {
      key: 'superuser',
      label: 'Superuser',
      render: (user) => (
        <StatusBadge tone={user.is_superuser ? 'info' : 'neutral'}>
          {user.is_superuser ? 'Yes' : 'No'}
        </StatusBadge>
      ),
    },
    {
      key: 'teams',
      label: 'Teams',
      render: (user) => {
        const teams = user.teams ?? [];
        return teams.length === 0
          ? '—'
          : teams.map((team, index) => (
              <span key={team.id ?? team.name ?? index}>
                {index > 0 ? ', ' : null}
                {team.id === undefined ? (
                  (team.name ?? 'Unknown team')
                ) : (
                  <Link
                    className="icn-link text-sm"
                    to={`/admin/teams/${team.id}`}
                  >
                    {team.name ?? `Team #${team.id}`}
                  </Link>
                )}
              </span>
            ));
      },
    },
  ];

  return (
    <>
      <PageHeader
        actions={
          <button
            className="icn-button-primary"
            disabled={!superuser}
            onClick={() => setCreateOpen(true)}
            title={
              superuser ? 'Create user' : 'Only superusers can create users'
            }
            type="button"
          >
            <Plus aria-hidden="true" className="size-4" />
            Create user
          </button>
        }
        breadcrumbs={[{ label: 'Admin' }, { label: 'Users' }]}
        description="Review accounts, global roles, and team memberships."
        title="Users"
      />
      <PageContent>
        {!superuser ? (
          <ReadOnlyNotice>
            You can review users. Creating, editing, and deleting accounts is
            restricted to superusers.
          </ReadOnlyNotice>
        ) : null}
        <Panel>
          <SearchForm
            onSearch={(value) => update({ q: value.trim(), page: 1 })}
            placeholder="Search username or email…"
            value={q}
          >
            <label>
              <span className="sr-only">Superuser role</span>
              <select
                aria-label="Superuser role"
                className="icn-input min-w-44"
                onChange={(event) =>
                  update({ is_superuser: event.target.value, page: 1 })
                }
                value={superuserFilter}
              >
                <option value="">All roles</option>
                <option value="true">Superusers</option>
                <option value="false">Standard users</option>
              </select>
            </label>
            <label>
              <select
                aria-label="Identity source"
                className="icn-input min-w-40"
                onChange={(event) =>
                  update({ identity_source: event.target.value, page: 1 })
                }
                value={identitySource}
              >
                <option value="">All sources</option>
                <option value="local">Local</option>
                <option value="ldap">LDAP</option>
              </select>
            </label>
          </SearchForm>
          {users.isPending ? (
            <p className="p-6 text-sm text-slate-600" role="status">
              Loading users…
            </p>
          ) : null}
          {users.error ? (
            <div className="p-5">
              <ApiErrorBanner
                error={users.error}
                onRetry={() => void users.refetch()}
              />
            </div>
          ) : null}
          {users.data ? (
            <>
              <ServerTable
                columns={columns}
                emptyDescription="Try changing the search or role filter."
                emptyTitle="No users found"
                items={users.data.items ?? []}
                onSort={(value) => update({ sort: value, page: 1 })}
                rowKey={(user) => user.id ?? user.username ?? 'unknown-user'}
                sort={sort}
              />
              <Pagination
                lastPage={users.data.last_page ?? true}
                onPage={(value) => update({ page: value })}
                page={page}
                total={users.data.total}
              />
            </>
          ) : null}
        </Panel>
      </PageContent>
      {createOpen && superuser ? (
        <CreateUserDialog
          onClose={() => setCreateOpen(false)}
          onCreated={(id) => {
            setCreateOpen(false);
            void queryClient.invalidateQueries({ queryKey: userKeys.all });
            if (id !== undefined) navigate(`/admin/users/${id}`);
          }}
        />
      ) : null}
    </>
  );
}

const USER_CHANGELOG_DENIED =
  'Only this user and superusers can read the changelog';

function UserHeader({
  user,
  canRead,
  actions,
}: {
  user: User;
  canRead: boolean;
  actions?: ReactNode;
}) {
  const id = user.id!;
  return (
    <>
      <PageHeader
        actions={actions}
        badge={
          user.is_superuser ? { label: 'Superuser', tone: 'info' } : undefined
        }
        breadcrumbs={[
          { label: 'Admin' },
          { label: 'Users', to: '/admin/users' },
          { label: user.username ?? `#${id}` },
        ]}
        metadata={
          <span>
            Created {formatDate(user.created_at)} · Updated{' '}
            {formatDate(user.updated_at)}
          </span>
        }
        title={user.username ?? `User #${id}`}
      />
      <ChangelogTabs
        canRead={canRead}
        deniedReason={USER_CHANGELOG_DENIED}
        entityLabel="User"
        entityTo={`/admin/users/${id}`}
      />
    </>
  );
}

export function UserChangelogPage() {
  const id = positiveInt(useParams().userId ?? null, 0);
  const currentUser = useCurrentUser();
  const canRead =
    currentUser.data?.is_superuser === true || currentUser.data?.id === id;
  const user = useQuery({
    queryKey: userKeys.detail(id),
    queryFn: () => getUser(id),
    enabled: id > 0,
  });

  if (id <= 0) {
    return <InvalidAdminEntity backTo="/admin/users" entity="user" />;
  }
  if (user.isPending || user.error || !user.data) {
    return (
      <>
        <PageHeader title={`User #${id}`} />
        <PageContent>
          {user.isPending ? (
            <p className="text-sm text-slate-600" role="status">
              Loading user…
            </p>
          ) : (
            <ApiErrorBanner
              error={user.error ?? new Error('User data is unavailable.')}
              onRetry={() => void user.refetch()}
            />
          )}
        </PageContent>
      </>
    );
  }
  const owner = user.data.username ?? `User #${id}`;
  // Changelog links from MCP name the API token owner, who may differ from the signed-in user.
  const signedInAs = currentUser.data?.username;
  const deniedReason = signedInAs
    ? `You are signed in as ${signedInAs}. Only ${owner} and superusers can read this changelog`
    : USER_CHANGELOG_DENIED;
  return (
    <>
      <UserHeader canRead={canRead} user={user.data} />
      <PageContent>
        <ChangelogPanel
          backLabel={`${owner} changelog`}
          canRead={canRead}
          deniedReason={deniedReason}
          source={{ kind: 'user', id }}
        />
      </PageContent>
    </>
  );
}

export function UserDetailPage() {
  const params = useParams();
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const currentUser = useCurrentUser();
  const superuser = currentUser.data?.is_superuser === true;
  const id = positiveInt(params.userId ?? null, 0);
  const [editing, setEditing] = useState(false);
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [isSuperuser, setIsSuperuser] = useState(false);
  const [formError, setFormError] = useState<string>();
  const [deleteOpen, setDeleteOpen] = useState(false);
  const [addTeamID, setAddTeamID] = useState<number>();
  const user = useQuery({
    queryKey: userKeys.detail(id),
    queryFn: () => getUser(id),
    enabled: id > 0,
  });

  async function invalidateUser(teamID?: number) {
    await Promise.all([
      queryClient.invalidateQueries({ queryKey: userKeys.all }),
      queryClient.invalidateQueries({ queryKey: userKeys.detail(id) }),
      queryClient.invalidateQueries({ queryKey: teamKeys.all }),
      teamID === undefined
        ? Promise.resolve()
        : queryClient.invalidateQueries({ queryKey: teamKeys.members(teamID) }),
      currentUser.data?.id === id
        ? queryClient.invalidateQueries({ queryKey: currentUserQueryKey })
        : Promise.resolve(),
    ]);
  }

  const updateMutation = useMutation({
    mutationFn: (body: UserUpdate) => updateUser(id, body),
    onSuccess: async () => {
      await invalidateUser();
      setEditing(false);
      setPassword('');
    },
  });
  const addMembership = useMutation({
    mutationFn: (teamID: number) => addTeamMembers(teamID, [id]),
    onSuccess: async (_, teamID) => {
      setAddTeamID(undefined);
      await invalidateUser(teamID);
    },
  });
  const removeMembership = useMutation({
    mutationFn: (teamID: number) => removeTeamMembers(teamID, [id]),
    onSuccess: async (_, teamID) => invalidateUser(teamID),
  });

  if (id <= 0) {
    return <InvalidAdminEntity backTo="/admin/users" entity="user" />;
  }

  if (user.isPending) {
    return (
      <>
        <PageHeader
          breadcrumbs={[
            { label: 'Admin' },
            { label: 'Users', to: '/admin/users' },
            { label: `#${id}` },
          ]}
          title={`User #${id}`}
        />
        <PageContent>
          <p className="text-sm text-slate-600" role="status">
            Loading user…
          </p>
        </PageContent>
      </>
    );
  }

  if (user.error || !user.data) {
    return (
      <>
        <PageHeader title={`User #${id}`} />
        <PageContent>
          <ApiErrorBanner
            error={user.error ?? new Error('User data is unavailable.')}
            onRetry={() => void user.refetch()}
          />
        </PageContent>
      </>
    );
  }

  const item = user.data;
  const memberships = item.teams ?? [];
  const membershipIDs = new Set(memberships.map((team) => team.id));

  function beginEditing() {
    setEmail(item.email ?? '');
    setPassword('');
    setIsSuperuser(item.is_superuser ?? false);
    setFormError(undefined);
    setEditing(true);
  }

  function save(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const body: UserUpdate = {};
    if (email.trim() !== (item.email ?? '')) body.email = email.trim();
    if (password !== '') body.password = password;
    if (isSuperuser !== (item.is_superuser ?? false)) {
      body.is_superuser = isSuperuser;
    }
    if (Object.keys(body).length === 0) {
      setFormError('Change at least one field before saving.');
      return;
    }
    setFormError(undefined);
    updateMutation.mutate(body);
  }

  return (
    <>
      <UserHeader
        actions={
          <button
            className="icn-button-danger"
            disabled={!superuser}
            onClick={() => setDeleteOpen(true)}
            title={
              superuser ? 'Delete user' : 'Only superusers can delete users'
            }
            type="button"
          >
            <Trash2 aria-hidden="true" className="size-4" />
            Delete
          </button>
        }
        canRead={superuser || currentUser.data?.id === id}
        user={item}
      />
      <PageContent>
        {!superuser ? (
          <ReadOnlyNotice>
            This account is read-only here. Use Profile to update your own email
            or password.
          </ReadOnlyNotice>
        ) : null}
        <Panel
          actions={
            !editing ? (
              <button
                className="icn-button-secondary"
                disabled={!superuser}
                onClick={beginEditing}
                title={
                  superuser
                    ? 'Edit user'
                    : 'Only superusers can edit users here'
                }
                type="button"
              >
                <Pencil aria-hidden="true" className="size-4" />
                Edit
              </button>
            ) : null
          }
          title="Profile fields"
        >
          {editing ? (
            <form onSubmit={save}>
              <div className="space-y-4 p-5">
                {formError ? (
                  <p className="text-sm text-red-700" role="alert">
                    {formError}
                  </p>
                ) : null}
                {updateMutation.error ? (
                  <ApiErrorBanner error={updateMutation.error} />
                ) : null}
                <label className="block">
                  <span className="icn-label">Username</span>
                  <input
                    className="icn-input"
                    disabled
                    value={item.username ?? ''}
                  />
                </label>
                <label className="block">
                  <span className="icn-label">Email</span>
                  <input
                    className="icn-input"
                    disabled={updateMutation.isPending}
                    maxLength={255}
                    onChange={(event) => setEmail(event.target.value)}
                    type="email"
                    value={email}
                  />
                </label>
                <label className="block">
                  <span className="icn-label">New password</span>
                  <SecretInput
                    autoComplete="new-password"
                    disabled={updateMutation.isPending}
                    minLength={8}
                    onChange={(event) => setPassword(event.target.value)}
                    placeholder="Leave blank to keep the current password"
                    revealLabel="password"
                    value={password}
                  />
                </label>
                <label className="flex items-center gap-2 text-sm text-slate-800">
                  <input
                    checked={isSuperuser}
                    className="size-4 rounded border-slate-300"
                    disabled={updateMutation.isPending}
                    onChange={(event) => setIsSuperuser(event.target.checked)}
                    type="checkbox"
                  />
                  Superuser
                </label>
              </div>
              <footer className="flex justify-end gap-2 border-t border-slate-200 px-5 py-4">
                <button
                  className="icn-button-secondary"
                  disabled={updateMutation.isPending}
                  onClick={() => setEditing(false)}
                  type="button"
                >
                  Cancel
                </button>
                <button
                  className="icn-button-primary"
                  disabled={updateMutation.isPending}
                  type="submit"
                >
                  {updateMutation.isPending ? 'Saving…' : 'Save'}
                </button>
              </footer>
            </form>
          ) : (
            <DetailGrid
              items={[
                {
                  label: 'Username',
                  value: (
                    <span className="inline-flex items-center gap-2">
                      {item.username}
                      {item.identity_source === 'ldap' && (
                        <StatusBadge>LDAP</StatusBadge>
                      )}
                    </span>
                  ),
                },
                { label: 'Email', value: item.email },
                {
                  label: 'Superuser',
                  value: item.is_superuser ? 'Yes' : 'No',
                },
                { label: 'User ID', value: `#${item.id ?? id}` },
              ]}
            />
          )}
        </Panel>
        <Panel
          actions={
            <div className="flex flex-wrap gap-2">
              <EntityPicker
                aria-label="Team to add"
                className="min-w-48"
                disabled={!superuser}
                loadOptions={async (query, page, signal) => {
                  const result = await listTeams(
                    {
                      page,
                      size: ENTITY_PICKER_PAGE_SIZE,
                      q: query,
                      sort: 'short_name',
                    },
                    signal,
                  );
                  return {
                    ...toEntityPage(result, (team) => ({
                      value: team.id!,
                      label: team.short_name ?? `Team #${team.id}`,
                    })),
                    options: (result.items ?? [])
                      .filter((team) => team.id && !membershipIDs.has(team.id))
                      .map((team) => ({
                        value: team.id!,
                        label: team.short_name ?? `Team #${team.id}`,
                      })),
                  };
                }}
                onValueChange={setAddTeamID}
                placeholder="Select team…"
                queryKey={[
                  'teams',
                  'user-membership',
                  id,
                  [...membershipIDs].sort(),
                ]}
                value={addTeamID}
              />
              <button
                className="icn-button-secondary"
                disabled={!superuser || !addTeamID || addMembership.isPending}
                onClick={() => addTeamID && addMembership.mutate(addTeamID)}
                title={
                  superuser
                    ? 'Add team membership'
                    : 'Only superusers can manage memberships'
                }
                type="button"
              >
                <Plus aria-hidden="true" className="size-4" />
                Add
              </button>
            </div>
          }
          description="Membership changes use the team membership API."
          title="Teams"
        >
          {addMembership.error ? (
            <div className="p-5">
              <ApiErrorBanner error={addMembership.error} />
            </div>
          ) : null}
          {removeMembership.error ? (
            <div className="p-5">
              <ApiErrorBanner error={removeMembership.error} />
            </div>
          ) : null}
          {memberships.length === 0 ? (
            <EmptyState
              description="This user is not currently assigned to a team."
              title="No team memberships"
            />
          ) : (
            <ul className="divide-y divide-slate-100">
              {memberships.map((team) => (
                <li
                  className="flex items-center justify-between gap-4 px-5 py-3"
                  key={team.id ?? team.name}
                >
                  {team.id === undefined ? (
                    <span className="font-medium text-slate-900">
                      {team.name ?? 'Unknown team'}
                    </span>
                  ) : (
                    <Link className="icn-link" to={`/admin/teams/${team.id}`}>
                      {team.name ?? `Team #${team.id}`}
                    </Link>
                  )}
                  <button
                    className="icn-button-secondary"
                    disabled={
                      !superuser ||
                      team.id === undefined ||
                      (removeMembership.isPending &&
                        removeMembership.variables === team.id)
                    }
                    onClick={() =>
                      team.id === undefined
                        ? undefined
                        : removeMembership.mutate(team.id)
                    }
                    title={
                      superuser
                        ? 'Remove membership'
                        : 'Only superusers can manage memberships'
                    }
                    type="button"
                  >
                    Remove
                  </button>
                </li>
              ))}
            </ul>
          )}
        </Panel>
      </PageContent>
      <DeletePreviewDialog
        invalidate={[userKeys.all]}
        onClose={() => setDeleteOpen(false)}
        onDeleted={() => navigate('/admin/users', { replace: true })}
        open={deleteOpen}
        path={`/users/${id}`}
        preview={false}
        target={{ entity: 'user', id, name: item.username }}
      />
    </>
  );
}
