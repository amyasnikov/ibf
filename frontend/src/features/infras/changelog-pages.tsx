import { useQuery } from '@tanstack/react-query';
import { useParams } from 'react-router-dom';

import { ApiErrorBanner } from '../../components/api-error-banner';
import { formatDate } from '../../components/format';
import { PageContent } from '../../components/page';
import { PageHeader } from '../../components/page-header';
import { AuditEntriesPanel } from '../audit';
import type { ObjectEntityType } from '../audit/api';
import {
  getBlockTemplate,
  getInfra,
  getProvider,
  getProviderType,
  infraKeys,
} from './api';
import { useIsInfraOwner } from './hooks';
import { EntityChangelogTabs, RouteError, RouteLoading } from './shared';

type InfraEntity = {
  id?: number;
  name?: string;
  created_at?: string;
  updated_at?: string;
  infra?: { id?: number; name?: string };
};

type ChangelogConfig = {
  entityType: ObjectEntityType;
  // Singular label for the tab and title fallback, and the plural for the breadcrumb.
  label: string;
  plural: string;
  // Route segment of the entity's own pages and of its infra list tab.
  segment: string;
  listSegment: string;
  param: string;
  queryKey: (id: number) => readonly unknown[];
  get: (id: number) => Promise<InfraEntity>;
};

function EntityChangelogPage({ config }: { config: ChangelogConfig }) {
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
  const base = `/${config.segment}/${id}`;
  const teamId = infra.data?.team?.id;

  return (
    <>
      <PageHeader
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
        base={base}
        entityLabel={config.label}
        owner={owner}
      />
      <PageContent>
        {infra.error ? <ApiErrorBanner error={infra.error} /> : null}
        {owner && teamId ? (
          <AuditEntriesPanel
            backLabel={`${title} changelog`}
            toolbar={false}
            source={{
              kind: 'object',
              teamId,
              entityType: config.entityType,
              id,
            }}
          />
        ) : !owner && infra.data ? (
          <p role="alert">Only the infra owner team can read the changelog.</p>
        ) : null}
      </PageContent>
    </>
  );
}

export function BlockTemplateChangelogPage() {
  return (
    <EntityChangelogPage
      config={{
        entityType: 'block_template',
        label: 'Block Template',
        plural: 'Block Templates',
        segment: 'block-templates',
        listSegment: 'block-templates',
        param: 'blockTemplateId',
        queryKey: infraKeys.template,
        get: getBlockTemplate,
      }}
    />
  );
}

export function ProviderTypeChangelogPage() {
  return (
    <EntityChangelogPage
      config={{
        entityType: 'provider_type',
        label: 'Provider Type',
        plural: 'Provider Types',
        segment: 'provider-types',
        listSegment: 'provider-types',
        param: 'providerTypeId',
        queryKey: infraKeys.providerType,
        get: getProviderType,
      }}
    />
  );
}

export function ProviderChangelogPage() {
  return (
    <EntityChangelogPage
      config={{
        entityType: 'provider',
        label: 'Provider',
        plural: 'Providers',
        segment: 'providers',
        listSegment: 'providers',
        param: 'providerId',
        queryKey: infraKeys.provider,
        get: getProvider,
      }}
    />
  );
}
