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
import { listInfras } from '../infras/api';
import { infraKeys, listAllInfras, listScopes, scopeKeys } from './api';
import { positiveInteger, roleTone, scopeRole } from './model';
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

function LoadingScopes({ label }: { label: string }) {
  return (
    <Panel>
      <p className="p-5 text-sm text-slate-600" role="status">
        {label}
      </p>
    </Panel>
  );
}

export function HomePage() {
  const [searchParams, setSearchParams] = useSearchParams();
  const tab = searchParams.get('tab') === 'provide' ? 'provide' : 'consume';
  const page = positiveInteger(searchParams.get('page')) ?? 1;
  const q = searchParams.get('q') ?? '';
  const params = { page, size: 20, q, sort: 'name', mine: true };
  const scopes = useQuery({
    queryKey: scopeKeys.list(params),
    queryFn: () => listScopes(params),
    enabled: tab === 'consume',
  });
  const infras = useQuery({
    queryKey: infraKeys.list(params),
    queryFn: () => listInfras(params),
    enabled: tab === 'provide',
  });

  function search(value: string) {
    const next = new URLSearchParams();
    if (tab === 'provide') next.set('tab', 'provide');
    if (value) next.set('q', value);
    setSearchParams(next);
  }

  function setPage(nextPage: number) {
    const next = new URLSearchParams(searchParams);
    if (nextPage === 1) next.delete('page');
    else next.set('page', String(nextPage));
    setSearchParams(next);
  }

  const columns: TableColumn<Scope>[] = [
    {
      key: 'scope',
      label: 'Infra / Scope',
      render: (scope) => (
        <span className="flex flex-wrap items-center gap-1.5">
          <EntityRefLink
            className="icn-link font-normal text-slate-500 hover:text-blue-700"
            entity="infra"
            item={scope.infra}
          />
          <span className="text-slate-400">/</span>
          {scope.id ? (
            <Link
              className="icn-link font-semibold"
              to={`/scopes/${scope.id}/blocks`}
            >
              {scope.name ?? `Scope #${scope.id}`}
            </Link>
          ) : (
            <span>{scope.name ?? 'Unnamed scope'}</span>
          )}
        </span>
      ),
    },
    {
      key: 'consumer',
      label: 'Granted to',
      render: (scope) => (
        <EntityRefLink entity="team" item={scope.granted_to} />
      ),
    },
  ];
  const infraColumns: TableColumn<InfraBrief>[] = [
    {
      key: 'infra',
      label: 'Infra',
      render: (infra) => (
        <EntityRefLink entity="infra" item={infra} empty="Unnamed infra" />
      ),
    },
    {
      key: 'owner',
      label: 'Owner team',
      render: (infra) => <EntityRefLink entity="team" item={infra.team} />,
    },
    {
      key: 'type',
      label: 'Type',
      render: (infra) => infra.type ?? '—',
    },
    {
      key: 'scopes',
      label: 'Scopes',
      render: (infra) =>
        infra.id ? (
          <Link className="icn-link" to={`/infras/${infra.id}/scopes`}>
            {infra.scope_count ?? 0}
          </Link>
        ) : (
          (infra.scope_count ?? 0)
        ),
    },
  ];
  const active = tab === 'consume' ? scopes : infras;

  return (
    <>
      <PageHeader
        description="Consume shared infrastructure or provide infrastructure to other teams."
        title="Home"
      />
      <nav
        aria-label="Home views"
        className="flex items-center gap-1 border-b border-slate-200 bg-white px-6 sm:px-8"
      >
        {[
          { label: 'Consume', to: '/', active: tab === 'consume' },
          {
            label: 'Provide',
            to: '/?tab=provide',
            active: tab === 'provide',
          },
        ].map((item) => (
          <Link
            aria-current={item.active ? 'page' : undefined}
            className={`border-b-2 px-3 py-3 text-sm font-medium transition ${
              item.active
                ? 'border-blue-600 text-blue-700'
                : 'border-transparent text-slate-600 hover:border-slate-300 hover:text-slate-950'
            }`}
            key={item.label}
            to={item.to}
          >
            {item.label}
          </Link>
        ))}
        {tab === 'provide' ? (
          <Link className="icn-button-primary ml-auto" to="/infras/new">
            <Plus aria-hidden="true" className="size-4" />
            Create Infra
          </Link>
        ) : null}
      </nav>
      <PageContent>
        {active.isPending ? (
          <LoadingScopes
            label={`Loading ${tab === 'consume' ? 'scopes' : 'infras'}…`}
          />
        ) : null}
        {active.error ? (
          <ApiErrorBanner
            error={active.error}
            onRetry={() => void active.refetch()}
          />
        ) : null}
        {tab === 'consume' && scopes.data ? (
          <Panel>
            <SearchForm
              onSearch={search}
              placeholder="Search scopes"
              value={q}
            />
            <ServerTable
              columns={columns}
              emptyDescription={
                q
                  ? 'Try a different search.'
                  : 'No scopes are owned by or granted to your teams.'
              }
              emptyTitle={q ? 'No matching scopes' : 'No available scopes'}
              items={scopes.data.items ?? []}
              rowKey={(scope) => scope.id ?? `${scope.infra?.id}-${scope.name}`}
            />
            <Pagination
              lastPage={scopes.data.last_page ?? true}
              onPage={setPage}
              page={page}
              total={scopes.data.total}
            />
          </Panel>
        ) : null}
        {tab === 'provide' && infras.data ? (
          <Panel>
            <SearchForm
              onSearch={search}
              placeholder="Search infras"
              value={q}
            />
            <ServerTable
              columns={infraColumns}
              emptyDescription={
                q
                  ? 'Try a different search.'
                  : 'Create an infra to get started.'
              }
              emptyTitle={q ? 'No matching infras' : 'No owned infras'}
              items={infras.data.items ?? []}
              rowKey={(infra) => infra.id ?? infra.name ?? ''}
            />
            <Pagination
              lastPage={infras.data.last_page ?? true}
              onPage={setPage}
              page={page}
              total={infras.data.total}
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
  const mine = searchParams.get('mine') !== 'false';
  const infraId = positiveInteger(searchParams.get('infra_id'));
  const params = { page, size, q, sort, infraId, mine };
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
              <label className="flex items-center gap-2 pb-2 text-sm text-slate-700">
                <input
                  checked={mine}
                  className="size-4 rounded border-slate-300"
                  onChange={(event) =>
                    updateParams({
                      mine: event.currentTarget.checked ? 'true' : 'false',
                      page: 1,
                    })
                  }
                  type="checkbox"
                />
                Only my scopes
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
