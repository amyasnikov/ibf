import { useEffect, useState, type FormEvent } from 'react';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { KeyRound, Save } from 'lucide-react';
import { Link } from 'react-router-dom';

import { currentUserQueryKey } from '../../api/auth';
import type { User, UserUpdate } from '../../api/types';
import { ApiErrorBanner } from '../../components/api-error-banner';
import { formatDate } from '../../components/format';
import { PageHeader } from '../../components/page-header';
import {
  DetailGrid,
  EmptyState,
  PageContent,
  Panel,
} from '../../components/page';
import { SecretInput } from '../../components/secret-input';
import { StatusBadge } from '../../components/status-badge';
import { ChangelogPanel, ChangelogTabs } from '../audit';
import { useCurrentUser } from '../auth/use-current-user';
import { updateProfile } from './api';

function ProfileHeader({ user }: { user: User }) {
  return (
    <>
      <PageHeader
        badge={
          user.is_superuser
            ? { label: 'Superuser', tone: 'info' }
            : { label: 'User', tone: 'neutral' }
        }
        description="Review your account and update your sign-in details."
        metadata={
          <span>
            Created {formatDate(user.created_at)} · Updated{' '}
            {formatDate(user.updated_at)}
          </span>
        }
        title={user.username ?? 'Profile'}
      />
      <ChangelogTabs
        canRead
        deniedReason=""
        entityLabel="Profile"
        entityTo="/profile"
      />
    </>
  );
}

export function ProfileChangelogPage() {
  const currentUser = useCurrentUser();

  if (currentUser.isPending) {
    return (
      <>
        <PageHeader title="Profile" />
        <PageContent>
          <p className="text-sm text-slate-600" role="status">
            Loading your profile…
          </p>
        </PageContent>
      </>
    );
  }
  const item = currentUser.data;
  if (currentUser.error || !item || item.id === undefined) {
    return (
      <>
        <PageHeader title="Profile" />
        <PageContent>
          <ApiErrorBanner
            error={
              currentUser.error ?? new Error('Profile data is unavailable.')
            }
            onRetry={() => void currentUser.refetch()}
          />
        </PageContent>
      </>
    );
  }

  return (
    <>
      <ProfileHeader user={item} />
      <PageContent>
        <ChangelogPanel
          backLabel="Profile changelog"
          canRead
          deniedReason=""
          source={{ kind: 'user', id: item.id }}
        />
      </PageContent>
    </>
  );
}

export function ProfilePage() {
  const queryClient = useQueryClient();
  const currentUser = useCurrentUser();
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [passwordConfirmation, setPasswordConfirmation] = useState('');
  const [formError, setFormError] = useState<string>();
  const refetchCurrentUser = currentUser.refetch;

  useEffect(() => {
    void refetchCurrentUser();
  }, [refetchCurrentUser]);

  useEffect(() => {
    setEmail(currentUser.data?.email ?? '');
  }, [currentUser.data?.email]);

  const updateMutation = useMutation({
    mutationFn: ({ id, body }: { id: number; body: UserUpdate }) =>
      updateProfile(id, body),
    onSuccess: async () => {
      setPassword('');
      setPasswordConfirmation('');
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: currentUserQueryKey }),
        queryClient.invalidateQueries({ queryKey: ['users'] }),
      ]);
      await queryClient.refetchQueries({ queryKey: currentUserQueryKey });
    },
  });

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const item = currentUser.data;
    if (item?.id === undefined) {
      setFormError('Your user ID is unavailable. Refresh the page and retry.');
      return;
    }
    if (password !== passwordConfirmation) {
      setFormError('The password confirmation does not match.');
      return;
    }
    const body: UserUpdate = {};
    if (email.trim() !== (item.email ?? '')) body.email = email.trim();
    if (password !== '') body.password = password;
    if (Object.keys(body).length === 0) {
      setFormError('Change your email or enter a new password before saving.');
      return;
    }
    setFormError(undefined);
    updateMutation.mutate({ id: item.id, body });
  }

  if (currentUser.isPending) {
    return (
      <>
        <PageHeader title="Profile" />
        <PageContent>
          <p className="text-sm text-slate-600" role="status">
            Loading your profile…
          </p>
        </PageContent>
      </>
    );
  }

  if (currentUser.error || !currentUser.data) {
    return (
      <>
        <PageHeader title="Profile" />
        <PageContent>
          <ApiErrorBanner
            error={
              currentUser.error ?? new Error('Profile data is unavailable.')
            }
            onRetry={() => void currentUser.refetch()}
          />
        </PageContent>
      </>
    );
  }

  const item = currentUser.data;
  const teams = item.teams ?? [];

  return (
    <>
      <ProfileHeader user={item} />
      <PageContent>
        <Panel title="Account">
          <DetailGrid
            items={[
              { label: 'Username', value: item.username },
              { label: 'Email', value: item.email },
              {
                label: 'Global role',
                value: (
                  <StatusBadge tone={item.is_superuser ? 'info' : 'neutral'}>
                    {item.is_superuser ? 'Superuser' : 'User'}
                  </StatusBadge>
                ),
              },
              { label: 'User ID', value: `#${item.id ?? '—'}` },
            ]}
          />
        </Panel>
        <Panel
          description="Username and global role changes require a superuser."
          title="Email and password"
        >
          <form onSubmit={submit}>
            <div className="space-y-4 p-5">
              {formError ? (
                <p className="text-sm text-red-700" role="alert">
                  {formError}
                </p>
              ) : null}
              {updateMutation.error ? (
                <ApiErrorBanner error={updateMutation.error} />
              ) : null}
              {updateMutation.isSuccess ? (
                <p
                  className="rounded-md border border-emerald-200 bg-emerald-50 p-3 text-sm text-emerald-800"
                  role="status"
                >
                  Profile updated.
                </p>
              ) : null}
              <label className="block">
                <span className="icn-label">Email</span>
                <input
                  autoComplete="email"
                  className="icn-input"
                  disabled={updateMutation.isPending}
                  maxLength={255}
                  onChange={(event) => setEmail(event.target.value)}
                  required
                  type="email"
                  value={email}
                />
              </label>
              <div className="grid gap-4 sm:grid-cols-2">
                <label className="block">
                  <span className="icn-label">New password</span>
                  <span className="relative block">
                    <KeyRound
                      aria-hidden="true"
                      className="pointer-events-none absolute left-3 top-2.5 z-10 size-4 text-slate-400"
                    />
                    <SecretInput
                      autoComplete="new-password"
                      className="icn-input pl-9"
                      disabled={updateMutation.isPending}
                      minLength={8}
                      onChange={(event) => setPassword(event.target.value)}
                      placeholder="At least 8 characters"
                      revealLabel="new password"
                      value={password}
                    />
                  </span>
                </label>
                <label className="block">
                  <span className="icn-label">Confirm new password</span>
                  <SecretInput
                    autoComplete="new-password"
                    disabled={updateMutation.isPending}
                    minLength={8}
                    onChange={(event) =>
                      setPasswordConfirmation(event.target.value)
                    }
                    placeholder="Repeat the new password"
                    revealLabel="password confirmation"
                    value={passwordConfirmation}
                  />
                </label>
              </div>
              <p className="text-xs text-slate-500">
                Leave both password fields blank to keep your current password.
              </p>
            </div>
            <footer className="flex justify-end border-t border-slate-200 px-5 py-4">
              <button
                className="icn-button-primary"
                disabled={updateMutation.isPending || item.id === undefined}
                type="submit"
              >
                <Save aria-hidden="true" className="size-4" />
                {updateMutation.isPending ? 'Saving…' : 'Save changes'}
              </button>
            </footer>
          </form>
        </Panel>
        <Panel title="Teams">
          {teams.length === 0 ? (
            <EmptyState
              description="You are not currently assigned to a team."
              title="No team memberships"
            />
          ) : (
            <ul className="divide-y divide-slate-100">
              {teams.map((team) => (
                <li className="px-5 py-3" key={team.id ?? team.name}>
                  {team.id === undefined ? (
                    <span className="font-medium text-slate-900">
                      {team.name ?? 'Unknown team'}
                    </span>
                  ) : (
                    <Link className="icn-link" to={`/admin/teams/${team.id}`}>
                      {team.name ?? `Team #${team.id}`}
                    </Link>
                  )}
                </li>
              ))}
            </ul>
          )}
        </Panel>
      </PageContent>
    </>
  );
}
