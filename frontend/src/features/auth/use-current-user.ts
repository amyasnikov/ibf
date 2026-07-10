import { useQuery } from '@tanstack/react-query';

import { currentUserQueryKey, getCurrentUser } from '../../api/auth';

export function useCurrentUser() {
  return useQuery({
    queryKey: currentUserQueryKey,
    queryFn: getCurrentUser,
    retry: false,
    staleTime: 5 * 60 * 1000,
  });
}
