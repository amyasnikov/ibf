import { LogOut } from 'lucide-react';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useNavigate } from 'react-router-dom';

import { logout } from '../../api/auth';
import { getApiErrorMessage } from '../../api/client';

export function LogoutButton() {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const logoutMutation = useMutation({
    mutationFn: logout,
    onSuccess: () => {
      queryClient.clear();
      navigate('/login', { replace: true });
    },
  });

  return (
    <div>
      <button
        className="flex w-full items-center gap-2 rounded-md px-3 py-2 text-left text-sm text-slate-700 transition hover:bg-slate-100 hover:text-slate-950 disabled:cursor-not-allowed disabled:opacity-60"
        disabled={logoutMutation.isPending}
        onClick={() => logoutMutation.mutate()}
        type="button"
      >
        <LogOut aria-hidden="true" className="size-4" />
        {logoutMutation.isPending ? 'Signing out…' : 'Logout'}
      </button>
      {logoutMutation.error ? (
        <p className="px-3 pt-1 text-xs text-red-700" role="alert">
          {getApiErrorMessage(logoutMutation.error)}
        </p>
      ) : null}
    </div>
  );
}
