import { ApiErrorBanner } from '../../components/api-error-banner';
import { ChangelogPanel } from '../audit';
import type { ObjectEntityType } from '../audit/api';
import {
  getBlockTemplate,
  getProvider,
  getProviderType,
  infraKeys,
} from './api';
import { InfraEntitySubPage, type InfraEntityConfig } from './entity-subpage';
import { BLOCK_TEMPLATE_CHILD_TABS } from './template-blocks-page';
import { INFRA_CHANGELOG_DENIED } from './shared';

type ChangelogConfig = InfraEntityConfig & { entityType: ObjectEntityType };

function EntityChangelogPage({ config }: { config: ChangelogConfig }) {
  return (
    <InfraEntitySubPage config={config}>
      {({ id, title, teamId, owner, infraError }) =>
        infraError ? (
          <ApiErrorBanner error={infraError} />
        ) : (
          <ChangelogPanel
            backLabel={`${title} changelog`}
            canRead={owner}
            deniedReason={INFRA_CHANGELOG_DENIED}
            source={
              teamId
                ? {
                    kind: 'object',
                    teamId,
                    entityType: config.entityType,
                    id,
                  }
                : undefined
            }
            toolbar={false}
          />
        )
      }
    </InfraEntitySubPage>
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
        childTabs: () => BLOCK_TEMPLATE_CHILD_TABS,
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
        childTabs: (providerType) => [
          {
            label: 'Providers',
            segment: 'providers',
            count: providerType.provider_count ?? 0,
          },
        ],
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
