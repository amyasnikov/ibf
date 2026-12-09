import { useQuery } from '@tanstack/react-query';
import type { ReactNode } from 'react';
import { useParams } from 'react-router-dom';

import { formatDate } from '../../components/format';
import { PageContent } from '../../components/page';
import { PageHeader } from '../../components/page-header';
import { getInfra, infraKeys } from './api';
import { useIsInfraOwner } from './hooks';
import {
  EntityChangelogTabs,
  RouteError,
  RouteLoading,
  type EntityChildTab,
} from './shared';

type InfraEntity = {
  id?: number;
  name?: string;
  created_at?: string;
  updated_at?: string;
  provider_count?: number;
  infra?: { id?: number; name?: string };
};

export type InfraEntityConfig = {
  // Singular label for the tab and title fallback, and the plural for the breadcrumb.
  label: string;
  plural: string;
  // Route segment of the entity's own pages and of its infra list tab.
  segment: string;
  listSegment: string;
  param: string;
  queryKey: (id: number) => readonly unknown[];
  get: (id: number) => Promise<InfraEntity>;
  childTabs?: (entity: InfraEntity) => EntityChildTab[];
  actions?: (context: InfraEntityContext) => ReactNode;
};

export type InfraEntityContext = {
  id: number;
  title: string;
  infraId: number;
  teamId: number | undefined;
  owner: boolean;
  infraError: unknown;
};

// Shared header, tabs, actions, and body for a child page of an infra entity.
export function InfraEntitySubPage({
  config,
  children,
}: {
  config: InfraEntityConfig;
  children: (context: InfraEntityContext) => ReactNode;
}) {
  const raw = Number(useParams()[config.param]);
  const id = Number.isInteger(raw) && raw > 0 ? raw : 0;
  const entity = useQuery({
    queryKey: config.queryKey(id),
    queryFn: () => config.get(id),
    enabled: id > 0,
  });
  const infraId = entity.data?.infra?.id ?? 0;
  const infra = useQuery({
    queryKey: infraKeys.detail(infraId),
    queryFn: () => getInfra(infraId),
    enabled: infraId > 0,
  });
  const owner = useIsInfraOwner(infra.data);

  if (!id) {
    return (
      <RouteError
        error={new Error(`Invalid ${config.label.toLowerCase()} ID.`)}
      />
    );
  }
  if (entity.isPending) {
    return <RouteLoading label={`Loading ${config.label.toLowerCase()}…`} />;
  }
  if (entity.error || !entity.data) {
    return (
      <RouteError
        error={entity.error ?? new Error('Entity data is unavailable.')}
        onRetry={() => void entity.refetch()}
      />
    );
  }
  const item = entity.data;
  const title = item.name ?? `${config.label} #${id}`;
  const context = {
    id,
    title,
    infraId,
    teamId: infra.data?.team?.id,
    owner,
    infraError: infra.error,
  };

  return (
    <>
      <PageHeader
        actions={config.actions?.(context)}
        badge={{
          label: owner ? 'Owner' : 'Read-only',
          tone: owner ? 'success' : 'neutral',
        }}
        breadcrumbs={[
          { label: 'Infras', to: '/infras' },
          {
            label: item.infra?.name ?? `Infra #${infraId}`,
            to: `/infras/${infraId}/${config.listSegment}`,
          },
          { label: config.plural },
        ]}
        metadata={`Created ${formatDate(item.created_at)} · Updated ${formatDate(item.updated_at)}`}
        title={title}
      />
      <EntityChangelogTabs
        base={`/${config.segment}/${id}`}
        childTabs={config.childTabs?.(item)}
        entityLabel={config.label}
        owner={owner}
      />
      <PageContent>{children(context)}</PageContent>
    </>
  );
}
