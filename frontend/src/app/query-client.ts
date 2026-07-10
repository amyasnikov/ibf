import { MutationCache, QueryCache, QueryClient } from '@tanstack/react-query';

import { ApiRequestError, isAuthenticationError } from '../api/client';

function redirectOnExpiredSession(error: unknown) {
  if (isAuthenticationError(error) && window.location.pathname !== '/login') {
    const from = `${window.location.pathname}${window.location.search}`;
    window.location.assign(`/login?from=${encodeURIComponent(from)}`);
  }
}

export const queryClient = new QueryClient({
  queryCache: new QueryCache({ onError: redirectOnExpiredSession }),
  mutationCache: new MutationCache({ onError: redirectOnExpiredSession }),
  defaultOptions: {
    queries: {
      retry: (failureCount, error) =>
        !(
          error instanceof ApiRequestError &&
          error.status >= 400 &&
          error.status < 500
        ) && failureCount < 2,
    },
  },
});
