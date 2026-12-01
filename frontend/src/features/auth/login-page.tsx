import { useState, type FormEvent } from 'react';
import { LogIn } from 'lucide-react';
import { Navigate, useLocation, useNavigate } from 'react-router-dom';
import { useMutation, useQueryClient } from '@tanstack/react-query';

import { currentUserQueryKey, getCurrentUser, login } from '../../api/auth';
import { isAuthenticationError } from '../../api/client';
import { ApiErrorBanner } from '../../components/api-error-banner';
import { LoadingScreen } from '../../components/loading-screen';
import { useCurrentUser } from './use-current-user';
import { SecretInput } from '../../components/secret-input';

type LocationState = {
  from?: string;
};

function loginDestination(state: unknown, search: string): string {
  const candidate =
    (state as LocationState | null)?.from ??
    new URLSearchParams(search).get('from') ??
    undefined;
  return candidate?.startsWith('/') && !candidate.startsWith('//')
    ? candidate
    : '/';
}

export function LoginPage() {
  const location = useLocation();
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const currentUser = useCurrentUser();
  const [username, setUsername] = useState('');
  const [password, setPassword] = useState('');
  const destination = loginDestination(location.state, location.search);
  const loginMutation = useMutation({
    mutationFn: async (credentials: Parameters<typeof login>[0]) => {
      await login(credentials);
      return getCurrentUser();
    },
    onSuccess: (user) => {
      queryClient.setQueryData(currentUserQueryKey, user);
      navigate(destination, { replace: true });
    },
  });

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    loginMutation.mutate({ username, password });
  }

  if (currentUser.isPending) {
    return <LoadingScreen label="Checking your session…" />;
  }

  if (currentUser.data) {
    return <Navigate replace to={destination} />;
  }

  const startupError =
    currentUser.error && !isAuthenticationError(currentUser.error)
      ? currentUser.error
      : undefined;

  return (
    <main className="grid min-h-screen place-items-center bg-[#f6f8fa] px-6 py-12">
      <section className="w-full max-w-sm">
        <div className="mb-7 text-center">
          <div className="mx-auto grid size-11 place-items-center rounded-lg bg-slate-900 text-lg font-bold text-white shadow-sm">
            I
          </div>
          <h1 className="mt-4 text-2xl font-semibold tracking-tight text-slate-950">
            Sign in to InfraBuffet
          </h1>
          <p className="mt-2 text-sm text-slate-600">
            Manage infrastructure changes with confidence.
          </p>
        </div>

        <div className="rounded-lg border border-slate-200 bg-white p-6 shadow-sm">
          {startupError ? (
            <div className="mb-5">
              <ApiErrorBanner
                error={startupError}
                onRetry={() => void currentUser.refetch()}
              />
            </div>
          ) : null}
          {loginMutation.error ? (
            <div className="mb-5">
              <ApiErrorBanner error={loginMutation.error} />
            </div>
          ) : null}
          <form noValidate className="space-y-5" onSubmit={handleSubmit}>
            <div>
              <label
                className="block text-sm font-medium text-slate-800"
                htmlFor="username"
              >
                Username
              </label>
              <input
                autoComplete="username"
                className="mt-1.5 block w-full rounded-md border border-slate-300 bg-white px-3 py-2 text-slate-950 shadow-sm outline-none transition placeholder:text-slate-400 focus:border-blue-600 focus:ring-3 focus:ring-blue-100"
                disabled={loginMutation.isPending}
                id="username"
                onChange={(event) => setUsername(event.target.value)}
                required
                value={username}
              />
            </div>
            <div>
              <label
                className="mb-1.5 block text-sm font-medium text-slate-800"
                htmlFor="password"
              >
                Password
              </label>
              <SecretInput
                autoComplete="current-password"
                className="block w-full rounded-md border border-slate-300 bg-white px-3 py-2 text-slate-950 shadow-sm outline-none transition placeholder:text-slate-400 focus:border-blue-600 focus:ring-3 focus:ring-blue-100"
                disabled={loginMutation.isPending}
                id="password"
                onChange={(event) => setPassword(event.target.value)}
                required
                revealLabel="password"
                value={password}
              />
            </div>
            <button
              className="inline-flex w-full items-center justify-center gap-2 rounded-md bg-blue-600 px-4 py-2 text-sm font-semibold text-white shadow-sm transition hover:bg-blue-700 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-700 disabled:cursor-not-allowed disabled:bg-blue-400"
              disabled={loginMutation.isPending}
              type="submit"
            >
              <LogIn aria-hidden="true" className="size-4" />
              {loginMutation.isPending ? 'Signing in…' : 'Sign in'}
            </button>
          </form>
        </div>
      </section>
    </main>
  );
}
