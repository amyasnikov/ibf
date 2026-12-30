import { useQuery } from '@tanstack/react-query';
import { useParams } from 'react-router-dom';

import { ApiErrorBanner } from '../../components/api-error-banner';
import { formatDate } from '../../components/format';
import { PageContent } from '../../components/page';
import { PageHeader } from '../../components/page-header';
import { ChangelogPanel } from '../audit';
import { dataSourceKeys, getDataSource, getFile } from './api';
import { useDataSourceAccess } from './hooks';
import { dataSourceRoleTone } from './model';
import {
  DATA_SOURCE_CHANGELOG_TOOLTIP,
  DataFileTabs,
  DataSourceMetadata,
  DataSourceTabs,
} from './shared';

function routeId(value: string | undefined): number {
  const parsed = Number(value);
  return Number.isInteger(parsed) && parsed > 0 ? parsed : 0;
}

function Status({ label }: { label: string }) {
  return (
    <PageContent>
      <p className="text-sm text-slate-600" role="status">
        {label}
      </p>
    </PageContent>
  );
}

export function DataSourceChangelogPage() {
  const dataSourceId = routeId(useParams().dataSourceId);
  const source = useQuery({
    queryKey: dataSourceKeys.detail(dataSourceId),
    queryFn: () => getDataSource(dataSourceId),
    enabled: dataSourceId > 0,
  });
  const { role, canManage } = useDataSourceAccess(source.data);

  if (!dataSourceId) {
    return (
      <PageContent>
        <ApiErrorBanner error={new Error('Invalid data source ID.')} />
      </PageContent>
    );
  }
  if (source.isPending) return <Status label="Loading data source…" />;
  if (source.error || !source.data) {
    return (
      <PageContent>
        <ApiErrorBanner
          error={source.error ?? new Error('Data source is unavailable.')}
          onRetry={() => void source.refetch()}
        />
      </PageContent>
    );
  }
  const name = source.data.name ?? `Data Source #${dataSourceId}`;
  const teamId = source.data.team?.id;

  return (
    <>
      <PageHeader
        badge={{ label: role, tone: dataSourceRoleTone(role) }}
        breadcrumbs={[
          { label: 'Data Sources', to: '/datasources' },
          { label: name },
        ]}
        metadata={<DataSourceMetadata source={source.data} />}
        title={name}
      />
      <DataSourceTabs
        canRead={canManage}
        dataSourceId={dataSourceId}
        type={source.data.type}
      />
      <PageContent>
        <ChangelogPanel
          backLabel={`${name} changelog`}
          canRead={canManage}
          deniedReason={DATA_SOURCE_CHANGELOG_TOOLTIP}
          source={
            teamId
              ? { kind: 'datasource', id: dataSourceId, teamId }
              : undefined
          }
        />
      </PageContent>
    </>
  );
}

export function DataFileChangelogPage() {
  const fileId = routeId(useParams().fileId);
  const file = useQuery({
    queryKey: dataSourceKeys.file(fileId),
    queryFn: () => getFile(fileId),
    enabled: fileId > 0,
  });
  const dataSourceId = file.data?.data_source?.id ?? 0;
  const source = useQuery({
    queryKey: dataSourceKeys.detail(dataSourceId),
    queryFn: () => getDataSource(dataSourceId),
    enabled: dataSourceId > 0,
  });
  const { role, canManage } = useDataSourceAccess(source.data);

  if (!fileId) {
    return (
      <PageContent>
        <ApiErrorBanner error={new Error('Invalid file ID.')} />
      </PageContent>
    );
  }
  if (file.isPending) return <Status label="Loading file…" />;
  if (file.error || !file.data) {
    return (
      <PageContent>
        <ApiErrorBanner
          error={file.error ?? new Error('Data file is unavailable.')}
          onRetry={() => void file.refetch()}
        />
      </PageContent>
    );
  }
  const title = file.data.path ?? `File #${fileId}`;
  const teamId = source.data?.team?.id;
  // Synchronized files change only through syncs, which are recorded on the data source.
  const local = source.data?.type === 'local';

  return (
    <>
      <PageHeader
        badge={
          source.data
            ? { label: role, tone: dataSourceRoleTone(role) }
            : undefined
        }
        breadcrumbs={[
          { label: 'Data Sources', to: '/datasources' },
          {
            label:
              source.data?.name ??
              file.data.data_source?.name ??
              `Source #${dataSourceId}`,
            to: dataSourceId ? `/datasources/${dataSourceId}/files` : undefined,
          },
          { label: title },
        ]}
        metadata={`Created ${formatDate(file.data.created_at)} · Updated ${formatDate(file.data.updated_at)}`}
        title={title}
      />
      {local ? <DataFileTabs canRead={canManage} fileId={fileId} /> : null}
      <PageContent>
        {source.error ? (
          <ApiErrorBanner
            error={source.error}
            onRetry={() => void source.refetch()}
          />
        ) : source.data && !local ? (
          <p role="alert">
            Synchronized files have no changelog. Their changes are recorded as
            syncs in the data source changelog.
          </p>
        ) : (
          <ChangelogPanel
            backLabel={`${title} changelog`}
            canRead={canManage}
            deniedReason={DATA_SOURCE_CHANGELOG_TOOLTIP}
            source={
              teamId
                ? {
                    kind: 'object',
                    teamId,
                    entityType: 'data_file',
                    id: fileId,
                  }
                : undefined
            }
            toolbar={false}
          />
        )}
      </PageContent>
    </>
  );
}
