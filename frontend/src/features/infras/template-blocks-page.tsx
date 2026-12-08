import { useQuery } from '@tanstack/react-query';
import { Link } from 'react-router-dom';

import { ApiErrorBanner } from '../../components/api-error-banner';
import { EntityRefLink } from '../../components/entity-link';
import { displayName } from '../../components/format';
import { Panel } from '../../components/page';
import {
  Pagination,
  SearchForm,
  ServerTable,
} from '../../components/server-table';
import { StatusBadge } from '../../components/status-badge';
import { getBlockTemplate, infraKeys, listTemplateBlocks } from './api';
import { InfraEntitySubPage } from './entity-subpage';
import { useListParams } from './hooks';

// Tabs between a block template and its changelog.
// eslint-disable-next-line react-refresh/only-export-components
export const BLOCK_TEMPLATE_CHILD_TABS = [
  { label: 'Blocks', segment: 'blocks' },
];

function TemplateBlocksPanel({
  infraId,
  templateId,
}: {
  infraId: number;
  templateId: number;
}) {
  const listState = useListParams('name');
  const blocks = useQuery({
    queryKey: infraKeys.templateBlocks(infraId, templateId, listState.params),
    queryFn: () => listTemplateBlocks(infraId, templateId, listState.params),
    enabled: infraId > 0,
    retry: false,
  });

  return (
    <Panel title="Blocks using this template">
      {blocks.isPending ? (
        <p className="p-5 text-sm text-slate-600" role="status">
          Loading blocks…
        </p>
      ) : null}
      {blocks.error ? (
        <div className="p-5">
          <ApiErrorBanner
            error={blocks.error}
            onRetry={() => void blocks.refetch()}
          />
        </div>
      ) : null}
      {blocks.data ? (
        <>
          <SearchForm
            onSearch={listState.setSearch}
            placeholder="Search blocks"
            value={listState.params.q}
          />
          <ServerTable
            columns={[
              {
                key: 'name',
                label: 'Name',
                sortKey: 'name',
                render: (block) => (
                  <EntityRefLink
                    entity="block"
                    item={block}
                    scopeId={block.scope?.id}
                  />
                ),
              },
              {
                key: 'scope',
                label: 'Scope',
                render: (block) =>
                  block.scope?.id ? (
                    <Link
                      className="icn-link"
                      to={`/scopes/${block.scope.id}/blocks`}
                    >
                      {displayName(block.scope.name)}
                    </Link>
                  ) : (
                    '—'
                  ),
              },
              {
                key: 'status',
                label: 'Status',
                render: (block) => block.status ?? '—',
              },
              {
                key: 'owner_managed',
                label: 'Owner managed',
                render: (block) => (
                  <StatusBadge tone={block.owner_managed ? 'info' : 'neutral'}>
                    {block.owner_managed ? 'Yes' : 'No'}
                  </StatusBadge>
                ),
              },
            ]}
            emptyTitle="No blocks use this template"
            items={blocks.data.items ?? []}
            onSort={listState.setSort}
            rowKey={(block) => block.id ?? block.name ?? ''}
            sort={listState.params.sort}
          />
          <Pagination
            lastPage={Boolean(blocks.data.last_page)}
            onPage={listState.setPage}
            page={listState.params.page}
            total={blocks.data.total}
          />
        </>
      ) : null}
    </Panel>
  );
}

export function BlockTemplateBlocksPage() {
  return (
    <InfraEntitySubPage
      config={{
        label: 'Block Template',
        plural: 'Block Templates',
        segment: 'block-templates',
        listSegment: 'block-templates',
        param: 'blockTemplateId',
        queryKey: infraKeys.template,
        get: getBlockTemplate,
        childTabs: () => BLOCK_TEMPLATE_CHILD_TABS,
      }}
    >
      {({ id, infraId }) => (
        <TemplateBlocksPanel infraId={infraId} templateId={id} />
      )}
    </InfraEntitySubPage>
  );
}
