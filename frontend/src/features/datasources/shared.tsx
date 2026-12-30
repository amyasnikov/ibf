import type { DataSource } from '../../api/types';
import { EntityRefLink } from '../../components/entity-link';
import { EntityTabs } from '../../components/entity-tabs';
import { ChangelogTabs, changelogTab } from '../audit';
import { dataSourceTypeLabel, isSynchronizedDataSource } from './model';

export const DATA_SOURCE_CHANGELOG_TOOLTIP =
  'Only the owning team can read the changelog';

export function DataSourceMetadata({ source }: { source: DataSource }) {
  return (
    <span>
      {dataSourceTypeLabel(source.type)} data source
      {source.team ? (
        <>
          {' · Owning team '}
          <EntityRefLink entity="team" item={source.team} />
        </>
      ) : null}
    </span>
  );
}

export function DataSourceTabs({
  canRead,
  dataSourceId,
  type,
}: {
  canRead: boolean;
  dataSourceId: number;
  type?: string;
}) {
  return (
    <EntityTabs
      label="Data source sections"
      tabs={[
        { label: 'Files', to: `/datasources/${dataSourceId}/files`, end: true },
        ...(isSynchronizedDataSource(type)
          ? [{ label: 'Settings', to: `/datasources/${dataSourceId}/settings` }]
          : []),
        changelogTab(
          `/datasources/${dataSourceId}/changelog`,
          canRead,
          DATA_SOURCE_CHANGELOG_TOOLTIP,
        ),
      ]}
    />
  );
}

export function DataFileTabs({
  fileId,
  canRead,
}: {
  fileId: number;
  canRead: boolean;
}) {
  return (
    <ChangelogTabs
      canRead={canRead}
      deniedReason={DATA_SOURCE_CHANGELOG_TOOLTIP}
      entityLabel="File"
      entityTo={`/files/${fileId}`}
      label="Data file sections"
    />
  );
}
