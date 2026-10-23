import { useState, type FormEvent, type ReactNode } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Database, Pencil, Plus, ShieldPlus, Trash2 } from 'lucide-react';
import {
  Link,
  useNavigate,
  useParams,
  useSearchParams,
} from 'react-router-dom';

import type { Team, TeamCreate, TeamUpdate, User } from '../../api/types';
import { currentUserQueryKey } from '../../api/auth';
import { getApiFieldError } from '../../api/client';
import { ApiErrorBanner } from '../../components/api-error-banner';
import { DeletePreviewDialog } from '../../components/delete-preview-dialog';
import {
  ENTITY_PICKER_PAGE_SIZE,
  EntityPicker,
  toEntityPage,
} from '../../components/entity-picker';
import { EntityTabs } from '../../components/entity-tabs';
import { formatDate } from '../../components/format';
import { FormErrorBanner, FormFieldError } from '../../components/form-errors';
import { Modal } from '../../components/modal';
import { PageHeader } from '../../components/page-header';
import { DetailGrid, PageContent, Panel } from '../../components/page';
import {
  Pagination,
  SearchForm,
  ServerTable,
  type TableColumn,
} from '../../components/server-table';
import { StatusBadge } from '../../components/status-badge';
import { AuditEntriesPanel } from '../audit';
import { useCurrentUser } from '../auth/use-current-user';
import {
  addTeamMembers,
  createTeam,
  getTeam,
  listTeamMembers,
  listTeams,
  listUsers,
  removeTeamMembers,
  teamKeys,
  updateTeam,
  userKeys,
} from './api';
import { InvalidAdminEntity, ReadOnlyNotice } from './admin-utils';
import { positiveInt } from './params';

function CreateTeamDialog({
  onClose,
  onCreated,
}: {
  onClose: () => void;
  onCreated: (id: number | undefined) => void;
}) {
  const [shortName, setShortName] = useState('');
  const [fullName, setFullName] = useState('');
  const [allowCreateInfra, setAllowCreateInfra] = useState(false);
  const mutation = useMutation({
    mutationFn: (body: TeamCreate) => createTeam(body),
    onSuccess: (created) => onCreated(created.id),
  });

  const shortNameError = getApiFieldError(mutation.error, 'short_name');
  const fullNameError = getApiFieldError(mutation.error, 'full_name');
  const allowCreateInfraError = getApiFieldError(
    mutation.error,
    'allow_create_infra',
  );

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    mutation.mutate({
      short_name: shortName,
      full_name: fullName.trim(),
      allow_create_infra: allowCreateInfra,
    });
  }

  return (
    <Modal
      description="Teams own infrastructure and data sources."
      onClose={onClose}
      open
      title="Create team"
    >
      <form onSubmit={submit}>
        <div className="space-y-4 p-5">
          {mutation.error ? <FormErrorBanner error={mutation.error} /> : null}
          <label className="block">
            <span className="icn-label">Short name</span>
            <input
              aria-describedby={
                shortNameError ? 'create-team-short-name-error' : undefined
              }
              aria-invalid={Boolean(shortNameError)}
              autoFocus
              className="icn-input"
              disabled={mutation.isPending}
              onChange={(event) => setShortName(event.target.value)}
              value={shortName}
            />
            <FormFieldError
              id="create-team-short-name-error"
              message={shortNameError}
            />
          </label>
          <label className="block">
            <span className="icn-label">Full name</span>
            <input
              aria-describedby={
                fullNameError ? 'create-team-full-name-error' : undefined
              }
              aria-invalid={Boolean(fullNameError)}
              className="icn-input"
              disabled={mutation.isPending}
              maxLength={255}
              onChange={(event) => setFullName(event.target.value)}
              required
              value={fullName}
            />
            <FormFieldError
              id="create-team-full-name-error"
              message={fullNameError}
            />
          </label>
          <label className="flex items-center gap-2 text-sm text-slate-800">
            <input
              aria-describedby={
                allowCreateInfraError
                  ? 'create-team-allow-create-infra-error'
                  : undefined
              }
              aria-invalid={Boolean(allowCreateInfraError)}
              checked={allowCreateInfra}
              className="size-4 rounded border-slate-300 aria-invalid:border-red-500 aria-invalid:ring-1 aria-invalid:ring-red-500"
              disabled={mutation.isPending}
              onChange={(event) => setAllowCreateInfra(event.target.checked)}
              type="checkbox"
            />
            Allow creating infra
          </label>
          <FormFieldError
            id="create-team-allow-create-infra-error"
            message={allowCreateInfraError}
          />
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
            <ShieldPlus aria-hidden="true" className="size-4" />
            {mutation.isPending ? 'Creating…' : 'Create team'}
          </button>
        </footer>
      </form>
    </Modal>
  );
}

export function TeamsPage() {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const currentUser = useCurrentUser();
  const [searchParams, setSearchParams] = useSearchParams();
  const [createOpen, setCreateOpen] = useState(false);
  const page = positiveInt(searchParams.get('page'), 1);
  const size = positiveInt(searchParams.get('size'), 50);
  const q = searchParams.get('q') ?? '';
  const sort = searchParams.get('sort') ?? '';
  const identitySource = searchParams.get('identity_source') ?? '';
  const queryString = searchParams.toString();
  const teams = useQuery({
    queryKey: teamKeys.list(queryString),
    queryFn: () =>
      listTeams({ page, size, q, sort, identity_source: identitySource }),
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

  const columns: TableColumn<Team>[] = [
    {
      key: 'short_name',
      label: 'Short name',
      sortKey: 'short_name',
      render: (team) =>
        team.id === undefined ? (
          (team.short_name ?? '—')
        ) : (
          <span className="inline-flex items-center gap-2">
            <Link className="icn-link" to={`/admin/teams/${team.id}`}>
              {team.short_name ?? `Team #${team.id}`}
            </Link>
            {team.identity_source === 'ldap' && <StatusBadge>LDAP</StatusBadge>}
          </span>
        ),
    },
    {
      key: 'full_name',
      label: 'Full name',
      sortKey: 'full_name',
      render: (team) => team.full_name ?? '—',
    },
    {
      key: 'updated_at',
      label: 'Updated',
      sortKey: 'updated_at',
      render: (team) => formatDate(team.updated_at),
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
              superuser ? 'Create team' : 'Only superusers can create teams'
            }
            type="button"
          >
            <Plus aria-hidden="true" className="size-4" />
            Create team
          </button>
        }
        breadcrumbs={[{ label: 'Admin' }, { label: 'Teams' }]}
        description="Manage ownership groups and their members."
        title="Teams"
      />
      <PageContent>
        {!superuser ? (
          <ReadOnlyNotice>
            You can review teams and members. Team and membership changes are
            restricted to superusers.
          </ReadOnlyNotice>
        ) : null}
        <Panel>
          <SearchForm
            onSearch={(value) => update({ q: value.trim(), page: 1 })}
            placeholder="Search short or full name…"
            value={q}
          >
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
          {teams.isPending ? (
            <p className="p-6 text-sm text-slate-600" role="status">
              Loading teams…
            </p>
          ) : null}
          {teams.error ? (
            <div className="p-5">
              <ApiErrorBanner
                error={teams.error}
                onRetry={() => void teams.refetch()}
              />
            </div>
          ) : null}
          {teams.data ? (
            <>
              <ServerTable
                columns={columns}
                emptyDescription="Try changing the search."
                emptyTitle="No teams found"
                items={teams.data.items ?? []}
                onSort={(value) => update({ sort: value, page: 1 })}
                rowKey={(team) => team.id ?? team.short_name ?? 'unknown-team'}
                sort={sort}
              />
              <Pagination
                lastPage={teams.data.last_page ?? true}
                onPage={(value) => update({ page: value })}
                page={page}
                total={teams.data.total}
              />
            </>
          ) : null}
        </Panel>
      </PageContent>
      {createOpen && superuser ? (
        <CreateTeamDialog
          onClose={() => setCreateOpen(false)}
          onCreated={(id) => {
            setCreateOpen(false);
            void queryClient.invalidateQueries({ queryKey: teamKeys.all });
            if (id !== undefined) navigate(`/admin/teams/${id}`);
          }}
        />
      ) : null}
    </>
  );
}

function TeamHeader({
  team,
  member,
  actions,
}: {
  team: Team;
  member: boolean;
  actions?: ReactNode;
}) {
  const id = team.id!;
  return (
    <>
      <PageHeader
        actions={actions}
        breadcrumbs={[
          { label: 'Admin' },
          { label: 'Teams', to: '/admin/teams' },
          { label: team.short_name ?? `#${id}` },
        ]}
        metadata={
          <span>
            Created {formatDate(team.created_at)} · Updated{' '}
            {formatDate(team.updated_at)}
          </span>
        }
        title={team.short_name ?? `Team #${id}`}
      />
      <EntityTabs
        label="Team sections"
        tabs={[
          { label: 'Team', to: `/admin/teams/${id}`, end: true },
          {
            label: 'Changelog',
            to: `/admin/teams/${id}/changelog`,
            disabled: !member,
            title: member
              ? undefined
              : 'Only team members can read the changelog',
          },
        ]}
      />
    </>
  );
}

function useIsTeamMember(id: number): boolean {
  const currentUser = useCurrentUser();
  return (
    currentUser.data?.is_superuser === true ||
    Boolean(currentUser.data?.teams?.some((membership) => membership.id === id))
  );
}

export function TeamChangelogPage() {
  const id = positiveInt(useParams().teamId ?? null, 0);
  const member = useIsTeamMember(id);
  const team = useQuery({
    queryKey: teamKeys.detail(id),
    queryFn: () => getTeam(id),
    enabled: id > 0,
  });

  if (id <= 0) {
    return <InvalidAdminEntity backTo="/admin/teams" entity="team" />;
  }
  if (team.isPending || team.error || !team.data) {
    return (
      <>
        <PageHeader title={`Team #${id}`} />
        <PageContent>
          {team.isPending ? (
            <p className="text-sm text-slate-600" role="status">
              Loading team…
            </p>
          ) : (
            <ApiErrorBanner
              error={team.error ?? new Error('Team data is unavailable.')}
              onRetry={() => void team.refetch()}
            />
          )}
        </PageContent>
      </>
    );
  }
  return (
    <>
      <TeamHeader member={member} team={team.data} />
      <PageContent>
        {member ? (
          <AuditEntriesPanel
            backLabel={`${team.data.short_name ?? `Team #${id}`} changelog`}
            source={{ kind: 'team', id }}
          />
        ) : (
          <p role="alert">Only team members can read the changelog.</p>
        )}
      </PageContent>
    </>
  );
}

export function TeamDetailPage() {
  const params = useParams();
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const currentUser = useCurrentUser();
  const superuser = currentUser.data?.is_superuser === true;
  const id = positiveInt(params.teamId ?? null, 0);
  const member = useIsTeamMember(id);
  const [editing, setEditing] = useState(false);
  const [shortName, setShortName] = useState('');
  const [fullName, setFullName] = useState('');
  const [allowCreateInfra, setAllowCreateInfra] = useState(false);
  const [formError, setFormError] = useState<string>();
  const [deleteOpen, setDeleteOpen] = useState(false);
  const [addUserID, setAddUserID] = useState<number>();
  const team = useQuery({
    queryKey: teamKeys.detail(id),
    queryFn: () => getTeam(id),
    enabled: id > 0,
  });
  const members = useQuery({
    queryKey: teamKeys.members(id),
    queryFn: () => listTeamMembers(id),
    enabled: id > 0,
  });

  async function invalidateTeam() {
    await Promise.all([
      queryClient.invalidateQueries({ queryKey: teamKeys.all }),
      queryClient.invalidateQueries({ queryKey: teamKeys.detail(id) }),
      queryClient.invalidateQueries({ queryKey: teamKeys.members(id) }),
      queryClient.invalidateQueries({ queryKey: userKeys.all }),
      queryClient.invalidateQueries({ queryKey: currentUserQueryKey }),
    ]);
  }

  const updateMutation = useMutation({
    mutationFn: (body: TeamUpdate) => updateTeam(id, body),
    onSuccess: async () => {
      await invalidateTeam();
      setEditing(false);
    },
  });
  const addMember = useMutation({
    mutationFn: (userID: number) => addTeamMembers(id, [userID]),
    onSuccess: async () => {
      setAddUserID(undefined);
      await invalidateTeam();
    },
  });
  const removeMember = useMutation({
    mutationFn: (userID: number) => removeTeamMembers(id, [userID]),
    onSuccess: invalidateTeam,
  });

  if (id <= 0) {
    return <InvalidAdminEntity backTo="/admin/teams" entity="team" />;
  }

  if (team.isPending) {
    return (
      <>
        <PageHeader title={`Team #${id}`} />
        <PageContent>
          <p className="text-sm text-slate-600" role="status">
            Loading team…
          </p>
        </PageContent>
      </>
    );
  }

  if (team.error || !team.data) {
    return (
      <>
        <PageHeader title={`Team #${id}`} />
        <PageContent>
          <ApiErrorBanner
            error={team.error ?? new Error('Team data is unavailable.')}
            onRetry={() => void team.refetch()}
          />
        </PageContent>
      </>
    );
  }

  const shortNameError = getApiFieldError(updateMutation.error, 'short_name');
  const fullNameError = getApiFieldError(updateMutation.error, 'full_name');
  const allowCreateInfraError = getApiFieldError(
    updateMutation.error,
    'allow_create_infra',
  );
  const item = team.data;
  const memberItems = members.data ?? [];
  const memberIDs = new Set(memberItems.map((member) => member.id));

  function beginEditing() {
    setShortName(item.short_name ?? '');
    setFullName(item.full_name ?? '');
    setAllowCreateInfra(item.allow_create_infra ?? false);
    setFormError(undefined);
    setEditing(true);
  }

  function save(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const body: TeamUpdate = {};
    const nextFullName = fullName.trim();
    if (shortName !== (item.short_name ?? '')) {
      body.short_name = shortName;
    }
    if (nextFullName !== (item.full_name ?? '')) body.full_name = nextFullName;
    if (allowCreateInfra !== (item.allow_create_infra ?? false)) {
      body.allow_create_infra = allowCreateInfra;
    }
    if (Object.keys(body).length === 0) {
      setFormError('Change at least one field before saving.');
      return;
    }
    setFormError(undefined);
    updateMutation.mutate(body);
  }

  const memberColumns: TableColumn<User>[] = [
    {
      key: 'username',
      label: 'Username',
      render: (user) =>
        user.id === undefined ? (
          (user.username ?? '—')
        ) : (
          <Link className="icn-link" to={`/admin/users/${user.id}`}>
            {user.username ?? `User #${user.id}`}
          </Link>
        ),
    },
    {
      key: 'email',
      label: 'Email',
      render: (user) => user.email ?? '—',
    },
    {
      key: 'role',
      label: 'Role',
      render: (user) => (
        <StatusBadge tone={user.is_superuser ? 'info' : 'neutral'}>
          {user.is_superuser ? 'Superuser' : 'User'}
        </StatusBadge>
      ),
    },
    {
      key: 'actions',
      className: 'text-right',
      label: 'Actions',
      render: (user) => (
        <button
          className="icn-button-secondary"
          disabled={
            !superuser ||
            user.id === undefined ||
            (removeMember.isPending && removeMember.variables === user.id)
          }
          onClick={() =>
            user.id === undefined ? undefined : removeMember.mutate(user.id)
          }
          title={
            superuser
              ? 'Remove team member'
              : 'Only superusers can manage members'
          }
          type="button"
        >
          Remove
        </button>
      ),
    },
  ];

  return (
    <>
      <TeamHeader
        actions={
          <button
            className="icn-button-danger"
            disabled={!superuser}
            onClick={() => setDeleteOpen(true)}
            title={
              superuser ? 'Delete team' : 'Only superusers can delete teams'
            }
            type="button"
          >
            <Trash2 aria-hidden="true" className="size-4" />
            Delete
          </button>
        }
        member={member}
        team={item}
      />
      <PageContent>
        {!superuser ? (
          <ReadOnlyNotice>
            Team fields and membership changes are restricted to superusers.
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
                  superuser ? 'Edit team' : 'Only superusers can edit teams'
                }
                type="button"
              >
                <Pencil aria-hidden="true" className="size-4" />
                Edit
              </button>
            ) : null
          }
          title="Team fields"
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
                  <FormErrorBanner error={updateMutation.error} />
                ) : null}
                <label className="block">
                  <span className="icn-label">Short name</span>
                  <input
                    aria-describedby={
                      shortNameError ? 'team-short-name-error' : undefined
                    }
                    aria-invalid={Boolean(shortNameError)}
                    className="icn-input"
                    disabled={updateMutation.isPending}
                    onChange={(event) => setShortName(event.target.value)}
                    value={shortName}
                  />
                  <FormFieldError
                    id="team-short-name-error"
                    message={shortNameError}
                  />
                </label>
                <label className="block">
                  <span className="icn-label">Full name</span>
                  <input
                    aria-describedby={
                      fullNameError ? 'team-full-name-error' : undefined
                    }
                    aria-invalid={Boolean(fullNameError)}
                    className="icn-input"
                    disabled={updateMutation.isPending}
                    maxLength={255}
                    onChange={(event) => setFullName(event.target.value)}
                    required
                    value={fullName}
                  />
                  <FormFieldError
                    id="team-full-name-error"
                    message={fullNameError}
                  />
                </label>
                <label className="flex items-center gap-2 text-sm text-slate-800">
                  <input
                    aria-describedby={
                      allowCreateInfraError
                        ? 'team-allow-create-infra-error'
                        : undefined
                    }
                    aria-invalid={Boolean(allowCreateInfraError)}
                    checked={allowCreateInfra}
                    className="size-4 rounded border-slate-300 aria-invalid:border-red-500 aria-invalid:ring-1 aria-invalid:ring-red-500"
                    disabled={updateMutation.isPending}
                    onChange={(event) =>
                      setAllowCreateInfra(event.target.checked)
                    }
                    type="checkbox"
                  />
                  Allow creating infra
                </label>
                <FormFieldError
                  id="team-allow-create-infra-error"
                  message={allowCreateInfraError}
                />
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
                  label: 'Short name',
                  value: (
                    <span className="inline-flex items-center gap-2">
                      {item.short_name}
                      {item.identity_source === 'ldap' && (
                        <StatusBadge>LDAP</StatusBadge>
                      )}
                    </span>
                  ),
                },
                { label: 'Full name', value: item.full_name },
                {
                  label: 'Allow creating infra',
                  value: item.allow_create_infra ? 'Yes' : 'No',
                },
                {
                  label: 'External ID',
                  value: item.external_id ? (
                    <code className="block break-all rounded-md border border-slate-200 bg-slate-50 px-3 py-2 font-mono text-xs">
                      {item.external_id}
                    </code>
                  ) : undefined,
                },
                { label: 'Team ID', value: `#${item.id ?? id}` },
              ]}
            />
          )}
        </Panel>
        <Panel
          actions={
            <div className="flex flex-wrap gap-2">
              <EntityPicker
                aria-label="User to add"
                className="min-w-52"
                disabled={
                  !superuser || members.isPending || Boolean(members.error)
                }
                loadOptions={async (query, page, signal) => {
                  const result = await listUsers(
                    {
                      page,
                      size: ENTITY_PICKER_PAGE_SIZE,
                      q: query,
                      sort: 'username',
                    },
                    signal,
                  );
                  return {
                    ...toEntityPage(result, (user) => ({
                      value: user.id!,
                      label: user.username ?? `User #${user.id}`,
                    })),
                    options: (result.items ?? [])
                      .filter((user) => user.id && !memberIDs.has(user.id))
                      .map((user) => ({
                        value: user.id!,
                        label: user.username ?? `User #${user.id}`,
                      })),
                  };
                }}
                onValueChange={setAddUserID}
                placeholder="Select user…"
                queryKey={[
                  'users',
                  'team-membership',
                  id,
                  [...memberIDs].sort(),
                ]}
                value={addUserID}
              />
              <button
                className="icn-button-secondary"
                disabled={!superuser || !addUserID || addMember.isPending}
                onClick={() => addUserID && addMember.mutate(addUserID)}
                title={
                  superuser
                    ? 'Add team member'
                    : 'Only superusers can manage members'
                }
                type="button"
              >
                <Plus aria-hidden="true" className="size-4" />
                Add member
              </button>
            </div>
          }
          title="Members"
        >
          {members.isPending ? (
            <p className="p-5 text-sm text-slate-600" role="status">
              Loading members…
            </p>
          ) : null}
          {members.error ? (
            <div className="p-5">
              <ApiErrorBanner
                error={members.error}
                onRetry={() => void members.refetch()}
              />
            </div>
          ) : null}
          {addMember.error ? (
            <div className="p-5">
              <ApiErrorBanner error={addMember.error} />
            </div>
          ) : null}
          {removeMember.error ? (
            <div className="p-5">
              <ApiErrorBanner error={removeMember.error} />
            </div>
          ) : null}
          {members.data ? (
            <ServerTable
              columns={memberColumns}
              emptyDescription="Add a user to start this team."
              emptyTitle="No team members"
              items={memberItems}
              rowKey={(user) => user.id ?? user.username ?? 'unknown-user'}
            />
          ) : null}
        </Panel>
        <Panel
          actions={
            member ? (
              <Link
                className="icn-button-secondary"
                to={`/datasources?team=${id}`}
              >
                <Database aria-hidden="true" className="size-4" />
                View data sources
              </Link>
            ) : (
              <span
                aria-disabled="true"
                aria-label="View data sources: You are not a member of this team"
                className="icn-button-secondary cursor-not-allowed opacity-55"
                tabIndex={0}
                title="You are not a member of this team."
              >
                <Database aria-hidden="true" className="size-4" />
                View data sources
              </span>
            )
          }
          description="Data sources are owned by teams and managed in Provide."
          title="Data sources"
        >
          <div className="p-5 text-sm text-slate-600">
            Open the team-filtered data source list to review files and sync
            status.
          </div>
        </Panel>
      </PageContent>
      <DeletePreviewDialog
        invalidate={[teamKeys.all, currentUserQueryKey]}
        onClose={() => setDeleteOpen(false)}
        onDeleted={() => navigate('/admin/teams', { replace: true })}
        open={deleteOpen}
        path={`/teams/${id}`}
      />
    </>
  );
}
