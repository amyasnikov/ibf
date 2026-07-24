import { useState, type ReactNode } from 'react';
import { useQuery } from '@tanstack/react-query';
import { Play, RefreshCw } from 'lucide-react';
import { Link, useNavigate, useParams } from 'react-router-dom';

import type { Infra, Tenant } from '../../api/types';
import { ApiErrorBanner } from '../../components/api-error-banner';
import { EntityTabs } from '../../components/entity-tabs';
import { formatDate } from '../../components/format';
import { EmptyState, PageContent, Panel } from '../../components/page';
import { PageHeader } from '../../components/page-header';
import { StructuredEditor } from '../../components/structured-editor';
import { useCurrentUser } from '../auth/use-current-user';
import { getInfra, getTenant, infraKeys, tenantKeys } from './api';
import { ApplyConfirmDialog } from './apply-confirm-dialog';
import { TenantBlocksPanel } from './blocks';
import { TenantJobNotice } from './job';
import {
  useTenantJob,
  type TenantJobController,
  type TenantJobKind,
} from './job-controller';
import {
  canOperate,
  positiveInteger,
  roleTone,
  tenantRole,
  type TenantRole,
} from './model';
import { TenantSettingsPanel } from './tenant-form';

type DetailContext = {
  infra: Infra;
  job: TenantJobController;
  role: TenantRole;
  tenant: Tenant;
};

function DetailLoading() {
  return (
    <>
      <PageHeader title="Tenant" />
      <PageContent>
        <Panel>
          <p className="p-5 text-sm text-slate-600" role="status">
            Loading tenant…
          </p>
        </Panel>
      </PageContent>
    </>
  );
}

function InvalidTenant() {
  return (
    <>
      <PageHeader title="Tenant not found" />
      <PageContent>
        <Panel>
          <EmptyState
            description="The tenant ID in this URL is invalid."
            title="Invalid tenant"
          />
        </Panel>
      </PageContent>
    </>
  );
}

function LoadedTenantDetail({
  children,
  showHeaderJobs = true,
  tenantId,
}: {
  children: (context: DetailContext) => ReactNode;
  showHeaderJobs?: boolean;
  tenantId: number;
}) {
  const navigate = useNavigate();
  const user = useCurrentUser();
  const [confirmApply, setConfirmApply] = useState(false);
  const tenant = useQuery({
    queryKey: tenantKeys.detail(tenantId),
    queryFn: () => getTenant(tenantId),
    retry: false,
  });
  const infraId = tenant.data?.infra?.id;
  const infra = useQuery({
    queryKey: infraKeys.detail(infraId ?? 0),
    queryFn: () => getInfra(infraId!),
    enabled: infraId !== undefined,
    retry: false,
  });
  const job = useTenantJob(tenantId);

  if (tenant.isPending || user.isPending || (infraId && infra.isPending)) {
    return <DetailLoading />;
  }
  const error = tenant.error ?? infra.error ?? user.error;
  if (error || !tenant.data || !infra.data) {
    return (
      <>
        <PageHeader title="Tenant" />
        <PageContent>
          <ApiErrorBanner
            error={error ?? new Error('Tenant data is incomplete.')}
            onRetry={() => {
              void tenant.refetch();
              void infra.refetch();
              void user.refetch();
            }}
          />
        </PageContent>
      </>
    );
  }

  const role = tenantRole(user.data, tenant.data, infra.data);
  const permitted = canOperate(role);

  async function run(kind: TenantJobKind) {
    try {
      await job.start(kind);
      setConfirmApply(false);
      if (kind === 'calcdiff' || kind === 'apply') {
        navigate(`/tenants/${tenantId}/diff`);
      }
    } catch {
      // TenantJobNotice renders the mutation error.
    }
  }

  return (
    <>
      <PageHeader
        actions={
          showHeaderJobs ? (
            <>
              <button
                className="icn-button-secondary"
                disabled={!permitted || job.isActive}
                onClick={() => void run('calcdiff')}
                title={
                  permitted
                    ? 'Calculate diff for all Resource Blocks'
                    : 'Your role cannot calculate diffs'
                }
                type="button"
              >
                <RefreshCw aria-hidden="true" className="size-4" />
                {job.isActive && job.job?.workflow === 'calc_diff'
                  ? 'Calculating…'
                  : 'Calculate diff'}
              </button>
              <button
                className="icn-button-primary"
                disabled={!permitted || job.isActive}
                onClick={() => setConfirmApply(true)}
                title={
                  permitted
                    ? 'Apply all Resource Blocks'
                    : 'Your role cannot apply changes'
                }
                type="button"
              >
                <Play aria-hidden="true" className="size-4" />
                {job.isActive && job.job?.workflow === 'apply'
                  ? 'Applying…'
                  : 'Apply'}
              </button>
            </>
          ) : undefined
        }
        badge={{ label: role, tone: roleTone(role) }}
        breadcrumbs={[
          { label: 'Infras', to: '/infras' },
          {
            label: infra.data.name ?? `Infra #${infra.data.id}`,
            to: `/infras/${infra.data.id}/overview`,
          },
          { label: 'Tenants', to: `/infras/${infra.data.id}/tenants` },
          { label: tenant.data.name ?? `Tenant #${tenantId}` },
        ]}
        description={
          <>
            Granted to:{' '}
            {tenant.data.granted_to?.id ? (
              <Link
                className="icn-link"
                to={`/admin/teams/${tenant.data.granted_to.id}`}
              >
                {tenant.data.granted_to.name ?? `#${tenant.data.granted_to.id}`}
              </Link>
            ) : (
              'No team'
            )}
            {' · '}Default provider:{' '}
            {tenant.data.default_provider?.id ? (
              <Link
                className="icn-link"
                to={`/providers/${tenant.data.default_provider.id}`}
              >
                {tenant.data.default_provider.name ??
                  `#${tenant.data.default_provider.id}`}
              </Link>
            ) : (
              'None'
            )}
          </>
        }
        metadata={
          <span>
            Created {formatDate(tenant.data.created_at)} · Last updated{' '}
            {formatDate(tenant.data.updated_at)} · Last diff{' '}
            {formatDate(tenant.data.last_diff_at)}
          </span>
        }
        title={tenant.data.name ?? `Tenant #${tenantId}`}
      />
      <EntityTabs
        label="Tenant sections"
        tabs={[
          {
            label: 'Resource Blocks',
            to: `/tenants/${tenantId}/blocks`,
            disabled: !permitted,
            title: permitted
              ? undefined
              : 'Your role cannot read this tenant’s Resource Blocks',
          },
          { label: 'Diff and Apply', to: `/tenants/${tenantId}/diff` },
          { label: 'State', to: `/tenants/${tenantId}/state` },
          { label: 'Settings', to: `/tenants/${tenantId}/settings` },
        ]}
      />
      <PageContent>
        <TenantJobNotice controller={job} />
        {children({ infra: infra.data, job, role, tenant: tenant.data })}
      </PageContent>
      {confirmApply ? (
        <ApplyConfirmDialog
          onClose={() => setConfirmApply(false)}
          onConfirm={() => void run('apply')}
          open
          pending={job.isActive}
          tenantId={tenantId}
        />
      ) : null}
    </>
  );
}

function TenantDetailRoute({
  children,
  showHeaderJobs = true,
}: {
  children: (context: DetailContext) => ReactNode;
  showHeaderJobs?: boolean;
}) {
  const { tenantId: rawTenantId } = useParams();
  const tenantId = positiveInteger(rawTenantId ?? null);
  if (!tenantId) return <InvalidTenant />;
  return (
    <LoadedTenantDetail
      key={tenantId}
      showHeaderJobs={showHeaderJobs}
      tenantId={tenantId}
    >
      {children}
    </LoadedTenantDetail>
  );
}

export function TenantBlocksPage() {
  return (
    <TenantDetailRoute showHeaderJobs={false}>
      {({ infra, job, role, tenant }) => (
        <TenantBlocksPanel
          infraId={infra.id!}
          job={job}
          role={role}
          tenant={tenant}
        />
      )}
    </TenantDetailRoute>
  );
}

export function TenantDiffPage() {
  return (
    <TenantDetailRoute>
      {({ tenant }) => (
        <Panel
          description="The latest raw Terraform/OpenTofu plan output."
          title="Current diff"
        >
          {tenant.last_diff ? (
            <div className="m-5 overflow-hidden rounded-lg border border-slate-700 bg-slate-950 shadow-inner">
              <div className="flex gap-1.5 border-b border-slate-700 px-4 py-3">
                <span className="size-3 rounded-full bg-red-500" />
                <span className="size-3 rounded-full bg-amber-400" />
                <span className="size-3 rounded-full bg-emerald-500" />
              </div>
              <pre className="max-h-[60vh] overflow-auto whitespace-pre-wrap p-5 font-mono text-xs leading-5 text-slate-100">
                {tenant.last_diff}
              </pre>
            </div>
          ) : (
            <EmptyState
              description="Use Calculate diff to create the first plan for this tenant."
              title="No diff has been calculated"
            />
          )}
        </Panel>
      )}
    </TenantDetailRoute>
  );
}

export function TenantStatePage() {
  return (
    <TenantDetailRoute>
      {({ tenant }) => (
        <Panel
          description="Read-only infrastructure state returned by the backend."
          title="Tenant state"
        >
          <div className="p-5">
            <StructuredEditor
              disabled
              label="Tenant state"
              minHeight="420px"
              onChange={() => undefined}
              value={tenant.state ?? {}}
            />
          </div>
        </Panel>
      )}
    </TenantDetailRoute>
  );
}

export function TenantSettingsPage() {
  return (
    <TenantDetailRoute>
      {({ infra, job, role, tenant }) => (
        <TenantSettingsPanel
          infra={infra}
          key={`${tenant.id}-${tenant.updated_at}`}
          locked={job.isActive}
          role={role}
          tenant={tenant}
        />
      )}
    </TenantDetailRoute>
  );
}
