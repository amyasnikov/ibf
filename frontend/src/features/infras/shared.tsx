import type { ReactNode } from 'react';

import type { Infra } from '../../api/types';
import { ApiErrorBanner } from '../../components/api-error-banner';
import { EntityTabs } from '../../components/entity-tabs';
import { formatDate } from '../../components/format';
import { PageContent } from '../../components/page';
import { PageHeader } from '../../components/page-header';
import { useIsInfraOwner } from './hooks';

export function InfraChrome({
  infra,
  section,
  actions,
  children,
}: {
  infra: Infra;
  section: string;
  actions?: ReactNode;
  children: ReactNode;
}) {
  const owner = useIsInfraOwner(infra);
  const base = `/infras/${infra.id}`;
  return (
    <>
      <PageHeader
        actions={actions}
        badge={{
          label: owner ? 'Owner' : 'Read-only',
          tone: owner ? 'success' : 'neutral',
        }}
        breadcrumbs={[
          { label: 'Infras', to: '/infras' },
          { label: infra.name ?? `Infra #${infra.id}` },
        ]}
        description={section}
        metadata={
          <span>
            Created {formatDate(infra.created_at)} · Updated{' '}
            {formatDate(infra.updated_at)}
          </span>
        }
        title={infra.name ?? `Infra #${infra.id}`}
      />
      <EntityTabs
        label="Infra sections"
        tabs={[
          { label: 'Overview', to: `${base}/overview` },
          { label: 'Scopes', to: `${base}/scopes` },
          { label: 'Block Templates', to: `${base}/block-templates` },
          { label: 'Provider Types', to: `${base}/provider-types` },
          { label: 'Providers', to: `${base}/providers` },
          { label: 'Settings', to: `${base}/settings` },
          {
            label: 'Changelog',
            to: `${base}/changelog`,
            disabled: !owner,
            title: owner
              ? undefined
              : 'Only the infra owner team can read the changelog',
          },
        ]}
      />
      <PageContent>{children}</PageContent>
    </>
  );
}

export function RouteLoading({ label }: { label: string }) {
  return (
    <PageContent>
      <p className="text-sm text-slate-600" role="status">
        {label}
      </p>
    </PageContent>
  );
}

export function RouteError({
  error,
  onRetry,
}: {
  error: unknown;
  onRetry?: () => void;
}) {
  return (
    <PageContent>
      <ApiErrorBanner error={error} onRetry={onRetry} />
    </PageContent>
  );
}

export function RequiredMark() {
  return <span className="text-red-600"> *</span>;
}

// Tabs of an infra entity's detail page; the changelog needs the infra owner team.
export function EntityChangelogTabs({
  base,
  entityLabel,
  owner,
}: {
  base: string;
  entityLabel: string;
  owner: boolean;
}) {
  return (
    <EntityTabs
      label={`${entityLabel} sections`}
      tabs={[
        { label: entityLabel, to: base, end: true },
        {
          label: 'Changelog',
          to: `${base}/changelog`,
          disabled: !owner,
          title: owner
            ? undefined
            : 'Only the infra owner team can read the changelog',
        },
      ]}
    />
  );
}
