import { useQuery } from '@tanstack/react-query';
import { X } from 'lucide-react';

import { getTeam, getUser } from '../admin/api';
import { getInfra, getScope } from '../scopes/api';
import { actionLabel, objectTypeLabel, workflowLabel } from './model';
import { toLocalInput, type AuditFilterChip } from './filters';

function NamedValue({
  id,
  queryKey,
  get,
  name,
}: {
  id: string;
  queryKey: string;
  get: (id: number) => Promise<unknown>;
  name: (item: never) => string | undefined;
}) {
  const item = useQuery({
    queryKey: ['audit-filter-chip', queryKey, id],
    queryFn: () => get(Number(id)),
    staleTime: 60_000,
  });
  return <>{(item.data && name(item.data as never)) || `#${id}`}</>;
}

function ChipValue({ chipKey, value }: { chipKey: string; value: string }) {
  switch (chipKey) {
    case 'action':
      return <>{actionLabel(value)}</>;
    case 'object_type':
      return <>{objectTypeLabel(value)}</>;
    case 'workflow':
      return <>{workflowLabel(value)}</>;
    case 'job':
      return <>#{value}</>;
    case 'created_after':
    case 'created_before':
      return <>{toLocalInput(value).replace('T', ' ') || value}</>;
    case 'actor':
      return (
        <NamedValue
          get={getUser}
          id={value}
          name={(user: { username?: string }) => user.username}
          queryKey="user"
        />
      );
    case 'context_team':
      return (
        <NamedValue
          get={getTeam}
          id={value}
          name={(team: { short_name?: string }) => team.short_name}
          queryKey="team"
        />
      );
    case 'context_infra':
      return (
        <NamedValue
          get={getInfra}
          id={value}
          name={(infra: { name?: string }) => infra.name}
          queryKey="infra"
        />
      );
    case 'context_scope':
      return (
        <NamedValue
          get={getScope}
          id={value}
          name={(scope: { name?: string }) => scope.name}
          queryKey="scope"
        />
      );
    default:
      return <>{value}</>;
  }
}

// Applied filters as removable chips, so they can be cleared without the dialog.
export function ActiveFilterChips({
  chips,
  onRemove,
}: {
  chips: AuditFilterChip[];
  onRemove: (keys: string[]) => void;
}) {
  if (chips.length === 0) return null;
  return (
    <ul
      aria-label="Applied filters"
      className="flex flex-wrap items-center gap-2 border-b border-slate-200 px-4 py-2"
    >
      {chips.map((chip) => (
        <li
          className="flex h-7 items-center gap-1 rounded-full bg-blue-50 pl-3 pr-1 text-sm text-blue-900"
          key={chip.keys.join()}
        >
          <span>
            <span className="text-blue-700">{chip.label}:</span>{' '}
            {chip.values.map((value, index) => (
              <span key={value}>
                {index > 0 ? ', ' : null}
                <ChipValue chipKey={chip.keys[0]} value={value} />
              </span>
            ))}
          </span>
          <button
            aria-label={`Remove ${chip.label} filter`}
            className="rounded-full p-1 text-blue-700 hover:bg-blue-100 focus-visible:outline-2 focus-visible:outline-blue-600"
            onClick={() => onRemove(chip.keys)}
            type="button"
          >
            <X aria-hidden="true" className="size-3.5" />
          </button>
        </li>
      ))}
      {chips.length > 1 ? (
        <li>
          <button
            className="flex h-7 items-center gap-1 rounded-full bg-slate-100 px-3 text-sm text-slate-700 hover:bg-slate-200 focus-visible:outline-2 focus-visible:outline-blue-600"
            onClick={() => onRemove(chips.flatMap((chip) => chip.keys))}
            type="button"
          >
            <X aria-hidden="true" className="size-3.5" /> Clear all
          </button>
        </li>
      ) : null}
    </ul>
  );
}
