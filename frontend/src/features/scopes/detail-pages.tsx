import type { ReactNode } from 'react';
import { useQuery } from '@tanstack/react-query';
import { Link, Navigate, useParams } from 'react-router-dom';

import type { Infra, Scope } from '../../api/types';
import { ApiErrorBanner } from '../../components/api-error-banner';
import { AuditEntriesPanel } from '../audit';
import { EntityTabs } from '../../components/entity-tabs';
import { formatDate } from '../../components/format';
import { EmptyState, PageContent, Panel } from '../../components/page';
import { PageHeader } from '../../components/page-header';
import { StructuredEditor } from '../../components/structured-editor';
import { useCurrentUser } from '../auth/use-current-user';
import { getInfra, getScope, infraKeys, scopeKeys } from './api';
import { ScopeBlocksPanel } from './blocks';
import { DiffApplyButton } from './diff-apply-dialog';
import { useScopeJob, type ScopeJobController } from './job-controller';
import {
  canOperate,
  positiveInteger,
  roleTone,
  scopeRole,
  type ScopeRole,
} from './model';
import { ScopeSettingsPanel } from './scope-form';

type DetailContext = {
  infra: Infra;
  job: ScopeJobController;
  role: ScopeRole;
  scope: Scope;
};

function DetailLoading() {
  return (
    <>
      <PageHeader title="Scope" />
      <PageContent>
        <Panel>
          <p className="p-5 text-sm text-slate-600" role="status">
            Loading scope…
          </p>
        </Panel>
      </PageContent>
    </>
  );
}

function InvalidScope() {
  return (
    <>
      <PageHeader title="Scope not found" />
      <PageContent>
        <Panel>
          <EmptyState
            description="The scope ID in this URL is invalid."
            title="Invalid scope"
          />
        </Panel>
      </PageContent>
    </>
  );
}

function LoadedScopeDetail({
  children,
  showHeaderJobs = true,
  scopeId,
}: {
  children: (context: DetailContext) => ReactNode;
  showHeaderJobs?: boolean;
  scopeId: number;
}) {
  const user = useCurrentUser();
  const scope = useQuery({
    queryKey: scopeKeys.detail(scopeId),
    queryFn: () => getScope(scopeId),
    retry: false,
  });
  const infraId = scope.data?.infra?.id;
  const infra = useQuery({
    queryKey: infraKeys.detail(infraId ?? 0),
    queryFn: () => getInfra(infraId!),
    enabled: infraId !== undefined,
    retry: false,
  });
  const job = useScopeJob(scopeId, scope.data?.locked_by_job);

  if (scope.isPending || user.isPending || (infraId && infra.isPending)) {
    return <DetailLoading />;
  }
  const error = scope.error ?? infra.error ?? user.error;
  if (error || !scope.data || !infra.data) {
    return (
      <>
        <PageHeader title="Scope" />
        <PageContent>
          <ApiErrorBanner
            error={error ?? new Error('Scope data is incomplete.')}
            onRetry={() => {
              void scope.refetch();
              void infra.refetch();
              void user.refetch();
            }}
          />
        </PageContent>
      </>
    );
  }

  const role = scopeRole(user.data, scope.data, infra.data);
  const permitted = canOperate(role);

  return (
    <>
      <PageHeader
        actions={
          showHeaderJobs ? (
            <DiffApplyButton controller={job} disabled={!permitted} />
          ) : undefined
        }
        badge={{ label: role, tone: roleTone(role) }}
        breadcrumbs={[
          { label: 'Infras', to: '/infras' },
          {
            label: infra.data.name ?? `Infra #${infra.data.id}`,
            to: `/infras/${infra.data.id}/overview`,
          },
          { label: 'Scopes', to: `/infras/${infra.data.id}/scopes` },
          { label: scope.data.name ?? `Scope #${scopeId}` },
        ]}
        description={
          <>
            Granted to:{' '}
            {scope.data.granted_to?.id ? (
              <Link
                className="icn-link"
                to={`/admin/teams/${scope.data.granted_to.id}`}
              >
                {scope.data.granted_to.name ?? `#${scope.data.granted_to.id}`}
              </Link>
            ) : (
              'No team'
            )}
            {' · '}Default provider:{' '}
            {scope.data.default_provider?.id ? (
              <Link
                className="icn-link"
                to={`/providers/${scope.data.default_provider.id}`}
              >
                {scope.data.default_provider.name ??
                  `#${scope.data.default_provider.id}`}
              </Link>
            ) : (
              'None'
            )}
          </>
        }
        metadata={
          <span>
            Created {formatDate(scope.data.created_at)} · Last updated{' '}
            {formatDate(scope.data.updated_at)}
          </span>
        }
        title={scope.data.name ?? `Scope #${scopeId}`}
      />
      <EntityTabs
        label="Scope sections"
        tabs={[
          {
            label: 'Blocks',
            to: `/scopes/${scopeId}/blocks`,
            disabled: !permitted,
            title: permitted
              ? undefined
              : 'Your role cannot read this scope’s Blocks',
          },
          { label: 'State', to: `/scopes/${scopeId}/state` },
          { label: 'Settings', to: `/scopes/${scopeId}/settings` },
          {
            label: 'Changelog',
            to: `/scopes/${scopeId}/changelog`,
            disabled: !permitted,
            title: permitted
              ? undefined
              : 'Your role cannot read this scope’s changelog',
          },
        ]}
      />
      <PageContent>
        {children({ infra: infra.data, job, role, scope: scope.data })}
      </PageContent>
    </>
  );
}

function ScopeDetailRoute({
  children,
  showHeaderJobs = true,
}: {
  children: (context: DetailContext) => ReactNode;
  showHeaderJobs?: boolean;
}) {
  const { scopeId: rawScopeId } = useParams();
  const scopeId = positiveInteger(rawScopeId ?? null);
  if (!scopeId) return <InvalidScope />;
  return (
    <LoadedScopeDetail
      key={scopeId}
      showHeaderJobs={showHeaderJobs}
      scopeId={scopeId}
    >
      {children}
    </LoadedScopeDetail>
  );
}

export function ScopeBlocksPage() {
  return (
    <ScopeDetailRoute showHeaderJobs={false}>
      {({ infra, job, role, scope }) => (
        <ScopeBlocksPanel
          infraId={infra.id!}
          job={job}
          role={role}
          scope={scope}
        />
      )}
    </ScopeDetailRoute>
  );
}

export function ScopeChangelogPage() {
  return (
    <ScopeDetailRoute>
      {({ scope }) => (
        <AuditEntriesPanel
          backLabel={`${scope.name ?? `Scope #${scope.id}`} changelog`}
          source={{ kind: 'scope', id: scope.id! }}
        />
      )}
    </ScopeDetailRoute>
  );
}

export function ScopeDiffRedirect() {
  const scopeId = positiveInteger(useParams().scopeId ?? null);
  return (
    <Navigate replace to={scopeId ? `/scopes/${scopeId}/blocks` : '/scopes'} />
  );
}

export function ScopeStatePage() {
  return (
    <ScopeDetailRoute>
      {({ scope }) => (
        <Panel
          description="Read-only infrastructure state returned by the backend."
          title="Scope state"
        >
          <div className="p-5">
            <StructuredEditor
              disabled
              label="Scope state"
              minHeight="420px"
              onChange={() => undefined}
              value={scope.state ?? {}}
            />
          </div>
        </Panel>
      )}
    </ScopeDetailRoute>
  );
}

export function ScopeSettingsPage() {
  return (
    <ScopeDetailRoute>
      {({ infra, job, role, scope }) => (
        <ScopeSettingsPanel
          infra={infra}
          key={`${scope.id}-${scope.updated_at}`}
          locked={job.isActive}
          role={role}
          scope={scope}
        />
      )}
    </ScopeDetailRoute>
  );
}
