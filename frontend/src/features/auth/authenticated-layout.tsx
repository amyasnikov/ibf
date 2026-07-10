import { Outlet, useLocation } from 'react-router-dom';

import { isAuthenticationError } from '../../api/client';
import { ApiErrorBanner } from '../../components/api-error-banner';
import { LoadingScreen } from '../../components/loading-screen';
import { AppShell } from '../../app/app-shell';
import { useCurrentUser } from './use-current-user';
import { Navigate } from 'react-router-dom';

export function AuthenticatedLayout() {
  const location = useLocation();
  const currentUser = useCurrentUser();

  if (currentUser.isPending) {
    return <LoadingScreen label="Checking your session…" />;
  }

  if (currentUser.error) {
    if (isAuthenticationError(currentUser.error)) {
      return (
        <Navigate
          replace
          state={{ from: `${location.pathname}${location.search}` }}
          to="/login"
        />
      );
    }

    return (
      <main className="mx-auto flex min-h-screen max-w-xl items-center px-6">
        <ApiErrorBanner
          error={currentUser.error}
          onRetry={() => void currentUser.refetch()}
        />
      </main>
    );
  }

  if (!currentUser.data) {
    return null;
  }

  return (
    <AppShell user={currentUser.data}>
      <Outlet />
    </AppShell>
  );
}
