import { useMemo, useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { Play, Plus, RefreshCw } from 'lucide-react';
import { Link, useNavigate, useSearchParams } from 'react-router-dom';

import type { InfraBrief, Tenant, User } from '../../api/types';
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
  listAllTenants,
  listTenants,
  tenantKeys,
} from './api';
import { ApplyConfirmDialog } from './apply-confirm-dialog';
import { TenantJobNotice } from './job';
import { useTenantJob } from './job-controller';
import { canOperate, positiveInteger, roleTone, tenantRole } from './model';
import { TenantCreateDialog } from './tenant-form';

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

function TenantName({ tenant }: { tenant: Tenant }) {
  return tenant.id ? (
    <Link className="icn-link" to={`/tenants/${tenant.id}/blocks`}>
      {tenant.name ?? `Tenant #${tenant.id}`}
    </Link>
  ) : (
    <span>{tenant.name ?? 'Unnamed tenant'}</span>
  );
}

function HomeActions({ tenant }: { tenant: Tenant }) {
  const navigate = useNavigate();
  const job = useTenantJob(tenant.id!);
  const [confirmApply, setConfirmApply] = useState(false);

  async function run(kind: 'apply' | 'calcdiff') {
    try {
      await job.start(kind);
      setConfirmApply(false);
      navigate(`/tenants/${tenant.id}/diff`);
    } catch {
      // The mutation error is rendered beside the actions.
    }
  }

  return (
    <div>
      <div className="flex flex-wrap justify-end gap-2">
        <Link
          className="icn-button-secondary"
          to={`/tenants/${tenant.id}/blocks`}
        >
          Open
        </Link>
        <button
          className="icn-button-secondary"
          disabled={job.isActive}
          onClick={() => void run('calcdiff')}
          type="button"
        >
          <RefreshCw aria-hidden="true" className="size-4" />
          Diff
        </button>
        <button
          className="icn-button-primary"
          disabled={job.isActive}
          onClick={() => setConfirmApply(true)}
          type="button"
        >
          <Play aria-hidden="true" className="size-4" />
          Apply
        </button>
      </div>
      <TenantJobNotice compact controller={job} />
      {confirmApply ? (
        <ApplyConfirmDialog
          onClose={() => setConfirmApply(false)}
          onConfirm={() => void run('apply')}
          open
          pending={job.isActive}
          tenantId={tenant.id!}
        />
      ) : null}
    </div>
  );
}

function LoadingTenants({ label }: { label: string }) {
  return (
    <Panel>
      <p className="p-5 text-sm text-slate-600" role="status">
        {label}
      </p>
    </Panel>
  );
}

export function AvailableTenantsPage() {
  const user = useCurrentUser();
  const tenants = useQuery({
    queryKey: [...tenantKeys.all, 'available'],
    queryFn: listAllTenants,
  });
  const infras = useQuery({ queryKey: infraKeys.all, queryFn: listAllInfras });
  const byInfra = useMemo(() => infraMap(infras.data ?? []), [infras.data]);
  const available = (tenants.data ?? []).filter((tenant) =>
    canOperate(
      tenantRole(
        user.data,
        tenant,
        tenant.infra?.id ? byInfra.get(tenant.infra.id) : undefined,
      ),
    ),
  );
  const columns: TableColumn<Tenant>[] = [
    {
      key: 'name',
      label: 'Name',
      render: (tenant) => <TenantName tenant={tenant} />,
    },
    {
      key: 'infra',
      label: 'Infra',
      render: (tenant) => <EntityRefLink entity="infra" item={tenant.infra} />,
    },
    {
      key: 'role',
      label: 'Role',
      render: (tenant) => {
        const role = tenantRole(
          user.data,
          tenant,
          tenant.infra?.id ? byInfra.get(tenant.infra.id) : undefined,
        );
        return <StatusBadge tone={roleTone(role)}>{role}</StatusBadge>;
      },
    },
    {
      key: 'last-diff',
      label: 'Last diff',
      render: (tenant) => formatDate(tenant.last_diff_at),
    },
    {
      key: 'actions',
      label: 'Actions',
      className: 'text-right',
      render: (tenant) => (tenant.id ? <HomeActions tenant={tenant} /> : null),
    },
  ];

  return (
    <>
      <PageHeader
        description="Tenants where you can edit resource blocks and run infrastructure changes."
        title="Available tenants"
      />
      <PageContent>
        {tenants.isPending || infras.isPending || user.isPending ? (
          <LoadingTenants label="Loading available tenants…" />
        ) : null}
        {tenants.error || infras.error || user.error ? (
          <ApiErrorBanner
            error={tenants.error ?? infras.error ?? user.error}
            onRetry={() => {
              void tenants.refetch();
              void infras.refetch();
              void user.refetch();
            }}
          />
        ) : null}
        {!tenants.isPending &&
        !infras.isPending &&
        !tenants.error &&
        !infras.error ? (
          <Panel
            description="Open a tenant to manage its Resource Blocks, calculate a diff, or apply changes."
            title="Customer work queue"
          >
            <ServerTable
              columns={columns}
              emptyDescription="You do not currently own or have a grant to any tenant."
              emptyTitle="No actionable tenants"
              items={available}
              rowKey={(tenant) =>
                tenant.id ?? `${tenant.infra?.id}-${tenant.name}`
              }
            />
          </Panel>
        ) : null}
      </PageContent>
    </>
  );
}

export function TenantListPage() {
  const [searchParams, setSearchParams] = useSearchParams();
  const [createOpen, setCreateOpen] = useState(false);
  const user = useCurrentUser();
  const page = positiveInteger(searchParams.get('page')) ?? 1;
  const size = positiveInteger(searchParams.get('size')) ?? 50;
  const q = searchParams.get('q') ?? '';
  const sort = searchParams.get('sort') ?? 'name';
  const infraId = positiveInteger(searchParams.get('infra_id'));
  const params = { page, size, q, sort, infraId };
  const tenants = useQuery({
    queryKey: tenantKeys.list(params),
    queryFn: () => listTenants(params),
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

  const columns: TableColumn<Tenant>[] = [
    {
      key: 'name',
      label: 'Name',
      sortKey: 'name',
      render: (tenant) => <TenantName tenant={tenant} />,
    },
    {
      key: 'infra',
      label: 'Infra',
      sortKey: 'infra_id',
      render: (tenant) => <EntityRefLink entity="infra" item={tenant.infra} />,
    },
    {
      key: 'role',
      label: 'Role',
      render: (tenant) => {
        const role = tenantRole(
          user.data,
          tenant,
          tenant.infra?.id ? byInfra.get(tenant.infra.id) : undefined,
        );
        return <StatusBadge tone={roleTone(role)}>{role}</StatusBadge>;
      },
    },
    {
      key: 'grant',
      label: 'Granted to',
      render: (tenant) => (
        <EntityRefLink entity="team" item={tenant.granted_to} />
      ),
    },
    {
      key: 'provider',
      label: 'Default provider',
      render: (tenant) => (
        <EntityRefLink entity="provider" item={tenant.default_provider} />
      ),
    },
    {
      key: 'last-diff',
      label: 'Last diff',
      render: (tenant) => formatDate(tenant.last_diff_at),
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
                ? 'Create tenant'
                : 'You must own an infra before creating a tenant'
            }
            type="button"
          >
            <Plus aria-hidden="true" className="size-4" />
            Create tenant
          </button>
        }
        description="All infrastructure tenants visible to your account, including read-only tenants."
        title="Tenants"
      />
      <PageContent>
        {tenants.isPending || infras.isPending ? (
          <LoadingTenants label="Loading tenants…" />
        ) : null}
        {tenants.error || infras.error ? (
          <ApiErrorBanner
            error={tenants.error ?? infras.error}
            onRetry={() => {
              void tenants.refetch();
              void infras.refetch();
            }}
          />
        ) : null}
        {tenants.data && !infras.error ? (
          <Panel>
            <SearchForm
              onSearch={(value) => updateParams({ q: value, page: 1 })}
              placeholder="Search tenants"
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
              emptyTitle="No tenants found"
              items={tenants.data.items ?? []}
              onSort={(value) => updateParams({ sort: value, page: 1 })}
              rowKey={(tenant) =>
                tenant.id ?? `${tenant.infra?.id}-${tenant.name}`
              }
              sort={sort}
            />
            <Pagination
              lastPage={tenants.data.last_page ?? true}
              onPage={(value) => updateParams({ page: value })}
              page={page}
              total={tenants.data.total}
            />
          </Panel>
        ) : null}
      </PageContent>
      {createOpen ? (
        <TenantCreateDialog
          infras={creatable}
          onClose={() => setCreateOpen(false)}
        />
      ) : null}
    </>
  );
}
