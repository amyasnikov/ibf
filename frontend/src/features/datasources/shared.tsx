import type { DataSource } from '../../api/types';
import { EntityRefLink } from '../../components/entity-link';
import { EntityTabs } from '../../components/entity-tabs';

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

// Tabs of a data source or data file page; the changelog needs the owning team.
function DataChangelogTabs({
  label,
  entityLabel,
  entityTo,
  changelogTo,
  canRead,
}: {
  label: string;
  entityLabel: string;
  entityTo: string;
  changelogTo: string;
  canRead: boolean;
}) {
  return (
    <EntityTabs
      label={label}
      tabs={[
        { label: entityLabel, to: entityTo, end: true },
        {
          label: 'Changelog',
          to: changelogTo,
          disabled: !canRead,
          title: canRead ? undefined : DATA_SOURCE_CHANGELOG_TOOLTIP,
        },
      ]}
    />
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
    <DataChangelogTabs
      canRead={canRead}
      changelogTo={`/datasources/${dataSourceId}/changelog`}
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
    <DataChangelogTabs
      canRead={canRead}
      changelogTo={`/files/${fileId}/changelog`}
      entityLabel="File"
      entityTo={`/files/${fileId}`}
      label="Data file sections"
    />
  );
}
