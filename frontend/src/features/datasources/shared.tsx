import type { DataSource } from '../../api/types';
import { EntityRefLink } from '../../components/entity-link';
import { ChangelogTabs } from '../audit';

export const DATA_SOURCE_CHANGELOG_TOOLTIP =
  'Only the owning team can read the changelog';

export function DataSourceMetadata({ source }: { source: DataSource }) {
  return (
    <span>
      {source.type === 'git' ? 'Git' : 'Local'} data source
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
  dataSourceId,
  canRead,
}: {
  dataSourceId: number;
  canRead: boolean;
}) {
  return (
    <ChangelogTabs
      canRead={canRead}
      changelogTo={`/datasources/${dataSourceId}/changelog`}
      deniedReason={DATA_SOURCE_CHANGELOG_TOOLTIP}
      entityLabel="Files"
      entityTo={`/datasources/${dataSourceId}/files`}
      label="Data source sections"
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
