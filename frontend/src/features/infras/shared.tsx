import type { ReactNode } from 'react';

import type { Infra } from '../../api/types';
import { ApiErrorBanner } from '../../components/api-error-banner';
import { EntityTabs } from '../../components/entity-tabs';
import { formatDate } from '../../components/format';
import { PageContent } from '../../components/page';
import { PageHeader } from '../../components/page-header';
import { ChangelogTabs, changelogTab } from '../audit';
import { useIsInfraOwner } from './hooks';

export const INFRA_CHANGELOG_DENIED =
  'Only the infra owner team can read the changelog';

export const PROVIDER_SYNC_DENIED =
  'Only the infra owner team can configure provider sync';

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
  const providerSection = [
    'Providers',
    'Provider Types',
    'Provider sync',
  ].includes(section);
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
          {
            label: 'Providers',
            to: `${base}/providers`,
            active: providerSection,
          },
          { label: 'Settings', to: `${base}/settings` },
          changelogTab(`${base}/changelog`, owner, INFRA_CHANGELOG_DENIED),
        ]}
      />
      {providerSection ? (
        <EntityTabs
          label="Provider sections"
          tabs={[
            { label: 'Providers', to: `${base}/providers`, end: true },
            { label: 'Provider Types', to: `${base}/provider-types` },
            {
              label: 'Sync',
              to: `${base}/provider-sync`,
              disabled: !owner,
              title: owner ? undefined : PROVIDER_SYNC_DENIED,
            },
          ]}
        />
      ) : null}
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
// Child tabs sit between the entity and its changelog.
export type EntityChildTab = {
  label: string;
  segment: string;
  count?: number;
};

export function EntityChangelogTabs({
  base,
  entityLabel,
  owner,
  childTabs = [],
}: {
  base: string;
  entityLabel: string;
  owner: boolean;
  childTabs?: EntityChildTab[];
}) {
  if (childTabs.length === 0) {
    return (
      <ChangelogTabs
        canRead={owner}
        deniedReason={INFRA_CHANGELOG_DENIED}
        entityLabel={entityLabel}
        entityTo={base}
      />
    );
  }
  return (
    <EntityTabs
      label={`${entityLabel} sections`}
      tabs={[
        { label: entityLabel, to: base, end: true },
        ...childTabs.map((tab) => ({
          label: tab.label,
          to: `${base}/${tab.segment}`,
          count: tab.count,
        })),
        changelogTab(`${base}/changelog`, owner, INFRA_CHANGELOG_DENIED),
      ]}
    />
  );
}
