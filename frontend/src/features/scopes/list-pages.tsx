import { useMemo, useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { Plus } from 'lucide-react';
import { Link, useSearchParams } from 'react-router-dom';

import type { InfraBrief, Scope, User } from '../../api/types';
import { ApiErrorBanner } from '../../components/api-error-banner';
import { EntityRefLink } from '../../components/entity-link';
import { formatDate } from '../../components/format';
import { PageContent, Panel } from '../../components/page';
import { PageHeader } from '../../components/page-header';
import {
  Pagination,
  SearchForm,
  ServerTable,
  type TableColumn,
} from '../../components/server-table';
import { StatusBadge } from '../../components/status-badge';
import { useCurrentUser } from '../auth/use-current-user';
import {
  infraKeys,
  listAllInfras,
  listAllScopes,
  listScopes,
  scopeKeys,
} from './api';
import { DiffApplyButton } from './diff-apply-dialog';
import { useScopeJob } from './job-controller';
import { canOperate, positiveInteger, roleTone, scopeRole } from './model';
import { ScopeCreateDialog } from './scope-form';

function infraMap(infras: InfraBrief[]): Map<number, InfraBrief> {
  return new Map(
    infras.flatMap((infra) =>
      infra.id === undefined ? [] : [[infra.id, infra] as const],
    ),
  );
}

function ownedInfras(
  user: User | undefined,
  infras: InfraBrief[],
): InfraBrief[] {
  if (user?.is_superuser) return infras;
  const teams = new Set((user?.teams ?? []).map((team) => team.id));
  return infras.filter((infra) => infra.team?.id && teams.has(infra.team.id));
}

function ScopeName({ scope }: { scope: Scope }) {
  return scope.id ? (
    <Link className="icn-link" to={`/scopes/${scope.id}/blocks`}>
      {scope.name ?? `Scope #${scope.id}`}
    </Link>
  ) : (
    <span>{scope.name ?? 'Unnamed scope'}</span>
  );
}

function HomeActions({ scope }: { scope: Scope }) {
  const job = useScopeJob(scope.id!, scope.locked_by_job);

  return (
    <div>
      <div className="flex flex-wrap justify-end gap-2">
        <Link
          className="icn-button-secondary"
          to={`/scopes/${scope.id}/blocks`}
        >
          Open
        </Link>
        <DiffApplyButton controller={job} />
      </div>
    </div>
  );
}

function LoadingScopes({ label }: { label: string }) {
  return (
    <Panel>
      <p className="p-5 text-sm text-slate-600" role="status">
        {label}
      </p>
    </Panel>
  );
}

export function AvailableScopesPage() {
  const user = useCurrentUser();
  const scopes = useQuery({
    queryKey: [...scopeKeys.all, 'available'],
    queryFn: listAllScopes,
  });
  const infras = useQuery({ queryKey: infraKeys.all, queryFn: listAllInfras });
  const byInfra = useMemo(() => infraMap(infras.data ?? []), [infras.data]);
  const available = (scopes.data ?? []).filter((scope) =>
    canOperate(
      scopeRole(
        user.data,
        scope,
        scope.infra?.id ? byInfra.get(scope.infra.id) : undefined,
      ),
    ),
  );
  const columns: TableColumn<Scope>[] = [
    {
      key: 'name',
      label: 'Name',
      render: (scope) => <ScopeName scope={scope} />,
    },
    {
      key: 'infra',
      label: 'Infra',
      render: (scope) => <EntityRefLink entity="infra" item={scope.infra} />,
    },
    {
      key: 'role',
      label: 'Role',
      render: (scope) => {
        const role = scopeRole(
          user.data,
          scope,
          scope.infra?.id ? byInfra.get(scope.infra.id) : undefined,
        );
        return <StatusBadge tone={roleTone(role)}>{role}</StatusBadge>;
      },
    },
    {
      key: 'updated',
      label: 'Updated',
      render: (scope) => formatDate(scope.updated_at),
    },
    {
      key: 'actions',
      label: 'Actions',
      className: 'text-right',
      render: (scope) => (scope.id ? <HomeActions scope={scope} /> : null),
    },
  ];

  return (
    <>
      <PageHeader
        description="Scopes where you can edit resource blocks and run infrastructure changes."
        title="Available scopes"
      />
      <PageContent>
        {scopes.isPending || infras.isPending || user.isPending ? (
          <LoadingScopes label="Loading available scopes…" />
        ) : null}
        {scopes.error || infras.error || user.error ? (
          <ApiErrorBanner
            error={scopes.error ?? infras.error ?? user.error}
            onRetry={() => {
              void scopes.refetch();
              void infras.refetch();
              void user.refetch();
            }}
          />
        ) : null}
        {!scopes.isPending &&
        !infras.isPending &&
        !scopes.error &&
        !infras.error ? (
          <Panel
            description="Open a scope to manage its Resource Blocks, calculate a diff, or apply changes."
            title="Customer work queue"
          >
            <ServerTable
              columns={columns}
              emptyDescription="You do not currently own or have a grant to any scope."
              emptyTitle="No actionable scopes"
              items={available}
              rowKey={(scope) => scope.id ?? `${scope.infra?.id}-${scope.name}`}
            />
          </Panel>
        ) : null}
      </PageContent>
    </>
  );
}

export function ScopeListPage() {
  const [searchParams, setSearchParams] = useSearchParams();
  const [createOpen, setCreateOpen] = useState(false);
  const user = useCurrentUser();
  const page = positiveInteger(searchParams.get('page')) ?? 1;
  const size = positiveInteger(searchParams.get('size')) ?? 50;
  const q = searchParams.get('q') ?? '';
  const sort = searchParams.get('sort') ?? 'name';
  const infraId = positiveInteger(searchParams.get('infra_id'));
  const params = { page, size, q, sort, infraId };
  const scopes = useQuery({
    queryKey: scopeKeys.list(params),
    queryFn: () => listScopes(params),
  });
  const infras = useQuery({ queryKey: infraKeys.all, queryFn: listAllInfras });
  const byInfra = useMemo(() => infraMap(infras.data ?? []), [infras.data]);
  const creatable = ownedInfras(user.data, infras.data ?? []);

  function updateParams(changes: Record<string, number | string | undefined>) {
    setSearchParams((current) => {
      const next = new URLSearchParams(current);
      for (const [key, value] of Object.entries(changes)) {
        if (value === undefined || value === '') next.delete(key);
        else next.set(key, String(value));
      }
      return next;
    });
  }

  const columns: TableColumn<Scope>[] = [
    {
      key: 'name',
      label: 'Name',
      sortKey: 'name',
      render: (scope) => <ScopeName scope={scope} />,
    },
    {
      key: 'infra',
      label: 'Infra',
      sortKey: 'infra_id',
      render: (scope) => <EntityRefLink entity="infra" item={scope.infra} />,
    },
    {
      key: 'role',
      label: 'Role',
      render: (scope) => {
        const role = scopeRole(
          user.data,
          scope,
          scope.infra?.id ? byInfra.get(scope.infra.id) : undefined,
        );
        return <StatusBadge tone={roleTone(role)}>{role}</StatusBadge>;
      },
    },
    {
      key: 'grant',
      label: 'Granted to',
      render: (scope) => (
        <EntityRefLink entity="team" item={scope.granted_to} />
      ),
    },
    {
      key: 'provider',
      label: 'Default provider',
      render: (scope) => (
        <EntityRefLink entity="provider" item={scope.default_provider} />
      ),
    },
    {
      key: 'updated',
      label: 'Updated',
      render: (scope) => formatDate(scope.updated_at),
    },
  ];

  return (
    <>
      <PageHeader
        actions={
          <button
            className="icn-button-primary"
            disabled={creatable.length === 0}
            onClick={() => setCreateOpen(true)}
            title={
              creatable.length > 0
                ? 'Create scope'
                : 'You must own an infra before creating a scope'
            }
            type="button"
          >
            <Plus aria-hidden="true" className="size-4" />
            Create scope
          </button>
        }
        description="All infrastructure scopes visible to your account, including read-only scopes."
        title="Scopes"
      />
      <PageContent>
        {scopes.isPending || infras.isPending ? (
          <LoadingScopes label="Loading scopes…" />
        ) : null}
        {scopes.error || infras.error ? (
          <ApiErrorBanner
            error={scopes.error ?? infras.error}
            onRetry={() => {
              void scopes.refetch();
              void infras.refetch();
            }}
          />
        ) : null}
        {scopes.data && !infras.error ? (
          <Panel>
            <SearchForm
              onSearch={(value) => updateParams({ q: value, page: 1 })}
              placeholder="Search scopes"
              value={q}
            >
              <label>
                <span className="icn-label">Infra</span>
                <select
                  className="icn-input min-w-52"
                  onChange={(event) =>
                    updateParams({ infra_id: event.target.value, page: 1 })
                  }
                  value={infraId ?? ''}
                >
                  <option value="">All infras</option>
                  {(infras.data ?? []).map((infra) => (
                    <option key={infra.id} value={infra.id}>
                      {infra.name}
                    </option>
                  ))}
                </select>
              </label>
              <label>
                <span className="icn-label">Page size</span>
                <select
                  className="icn-input"
                  onChange={(event) =>
                    updateParams({ size: event.target.value, page: 1 })
                  }
                  value={size}
                >
                  {[25, 50, 100, 200].map((option) => (
                    <option key={option} value={option}>
                      {option}
                    </option>
                  ))}
                </select>
              </label>
            </SearchForm>
            <ServerTable
              columns={columns}
              emptyDescription="Try changing the search or infra filter."
              emptyTitle="No scopes found"
              items={scopes.data.items ?? []}
              onSort={(value) => updateParams({ sort: value, page: 1 })}
              rowKey={(scope) => scope.id ?? `${scope.infra?.id}-${scope.name}`}
              sort={sort}
            />
            <Pagination
              lastPage={scopes.data.last_page ?? true}
              onPage={(value) => updateParams({ page: value })}
              page={page}
              total={scopes.data.total}
            />
          </Panel>
        ) : null}
      </PageContent>
      {createOpen ? (
        <ScopeCreateDialog
          infras={creatable}
          onClose={() => setCreateOpen(false)}
        />
      ) : null}
    </>
  );
}
