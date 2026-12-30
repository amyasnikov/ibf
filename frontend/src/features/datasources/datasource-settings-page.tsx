import { useState, type FormEvent } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Pencil } from 'lucide-react';
import { useLocation, useParams } from 'react-router-dom';

import type { DataSource, DataSourceUpdate } from '../../api/types';
import { ApiErrorBanner } from '../../components/api-error-banner';
import { FormErrorBanner } from '../../components/form-errors';
import { PageContent, Panel } from '../../components/page';
import { PageHeader } from '../../components/page-header';
import { dataSourceKeys, getDataSource, updateDataSource } from './api';
import { DataSourceFormFields } from './datasource-form-fields';
import { useDataSourceAccess } from './hooks';
import {
  DATA_SOURCE_OWNER_ONLY_TOOLTIP,
  buildDataSourceTypeValues,
  dataSourceRoleTone,
  dataSourceTypeValuesEqual,
} from './model';
import { restDataSourceDraft, type RESTDataSourceDraft } from './rest';
import { DataSourceMetadata, DataSourceTabs } from './shared';

function routeId(value: string | undefined): number {
  const parsed = Number(value);
  return Number.isInteger(parsed) && parsed > 0 ? parsed : 0;
}

function DataSourceSettingsForm({
  editing,
  error,
  isPending,
  onCancel,
  onSave,
  saved,
  source,
}: {
  editing: boolean;
  error: unknown;
  isPending: boolean;
  onCancel: () => void;
  onSave: (payload: DataSourceUpdate) => void;
  saved: boolean;
  source: DataSource;
}) {
  const [restDraft, setRestDraft] = useState<RESTDataSourceDraft>(() =>
    restDataSourceDraft(source.type_values),
  );

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (isPending) return;
    const data = new FormData(event.currentTarget);
    const name = String(data.get('name') ?? '').trim();
    const payload: DataSourceUpdate = {};
    if (name !== (source.name ?? '')) payload.name = name;
    if (source.type !== 'local') {
      const typeValues = buildDataSourceTypeValues(
        source.type ?? '',
        data,
        restDraft,
        true,
      );
      if (!dataSourceTypeValuesEqual(source, typeValues)) {
        payload.type_values = typeValues;
      }
    }
    if (Object.keys(payload).length === 0) {
      onCancel();
      return;
    }
    onSave(payload);
  }

  return (
    <form noValidate className="space-y-6 p-5" onSubmit={submit}>
      {editing && error ? (
        source.type === 'rest' ? (
          <FormErrorBanner error={error} />
        ) : (
          <ApiErrorBanner error={error} />
        )
      ) : null}
      <DataSourceFormFields
        disabled={!editing}
        error={editing ? error : undefined}
        onRestDraftChange={setRestDraft}
        restDraft={restDraft}
        source={source}
        type={source.type ?? 'local'}
      />
      {saved && !editing ? (
        <p className="text-sm text-emerald-700" role="status">
          Settings saved.
        </p>
      ) : null}
      {editing ? (
        <div className="flex justify-end gap-2 border-t border-slate-200 pt-5">
          <button
            className="icn-button-secondary"
            disabled={isPending}
            onClick={onCancel}
            type="button"
          >
            Cancel
          </button>
          <button
            className="icn-button-primary"
            disabled={isPending}
            type="submit"
          >
            {isPending ? 'Saving…' : 'Save settings'}
          </button>
        </div>
      ) : null}
    </form>
  );
}

export function DataSourceSettingsPage() {
  const dataSourceId = routeId(useParams().dataSourceId);
  const location = useLocation();
  const queryClient = useQueryClient();
  const [editing, setEditing] = useState(() =>
    Boolean((location.state as { editing?: boolean } | null)?.editing),
  );
  const source = useQuery({
    queryKey: dataSourceKeys.detail(dataSourceId),
    queryFn: () => getDataSource(dataSourceId),
    enabled: dataSourceId > 0,
  });
  const { role, canManage } = useDataSourceAccess(source.data);
  const update = useMutation({
    mutationFn: (payload: DataSourceUpdate) =>
      updateDataSource(dataSourceId, payload),
    onSuccess: async () => {
      await queryClient.invalidateQueries({
        queryKey: dataSourceKeys.detail(dataSourceId),
      });
      await queryClient.invalidateQueries({ queryKey: dataSourceKeys.all });
      setEditing(false);
    },
  });

  if (!dataSourceId) {
    return (
      <>
        <PageHeader title="Data source settings" />
        <PageContent>
          <ApiErrorBanner error={new Error('Invalid data source ID.')} />
        </PageContent>
      </>
    );
  }
  if (source.isPending) {
    return (
      <>
        <PageHeader title="Data source settings" />
        <PageContent>
          <p className="text-sm text-slate-600" role="status">
            Loading data source settings…
          </p>
        </PageContent>
      </>
    );
  }
  if (source.error || !source.data) {
    return (
      <>
        <PageHeader title="Data source settings" />
        <PageContent>
          <ApiErrorBanner
            error={source.error ?? new Error('Data source is unavailable.')}
            onRetry={() => void source.refetch()}
          />
        </PageContent>
      </>
    );
  }

  const item = source.data;
  const name = item.name ?? `Data Source #${dataSourceId}`;
  const locked = Boolean(item.locked_by_job?.id);
  const editable = canManage && !locked;

  return (
    <>
      <PageHeader
        badge={{ label: role, tone: dataSourceRoleTone(role) }}
        breadcrumbs={[
          { label: 'Data Sources', to: '/datasources' },
          { label: name },
        ]}
        description={
          item.type === 'local'
            ? 'View and edit the local data source name.'
            : 'View connection settings and edit them in place. Run Sync from the Files tab after changing connection settings.'
        }
        metadata={<DataSourceMetadata source={item} />}
        title={name}
      />
      <DataSourceTabs
        canRead={canManage}
        dataSourceId={dataSourceId}
        type={item.type}
      />
      <PageContent>
        <Panel
          actions={
            !editing ? (
              <button
                className="icn-button-secondary"
                disabled={!editable}
                onClick={() => {
                  update.reset();
                  setEditing(true);
                }}
                title={
                  !canManage
                    ? DATA_SOURCE_OWNER_ONLY_TOOLTIP
                    : locked
                      ? 'A sync job is running.'
                      : 'Edit data source settings'
                }
                type="button"
              >
                <Pencil aria-hidden="true" className="size-4" />
                Edit
              </button>
            ) : undefined
          }
          description={
            editing
              ? 'Update the data source settings below.'
              : editable
                ? 'Current settings. Secret values stay hidden; use Edit to change them.'
                : canManage
                  ? 'Settings are read-only while a sync job is running. Secret values stay hidden.'
                  : 'These settings are read-only for your current role. Secret values stay hidden.'
          }
          title="Data source settings"
        >
          <DataSourceSettingsForm
            key={`${item.id}-${item.updated_at}-${editing}`}
            editing={editing}
            error={update.error}
            isPending={update.isPending}
            onCancel={() => {
              update.reset();
              setEditing(false);
            }}
            onSave={(payload) => update.mutate(payload)}
            saved={update.isSuccess}
            source={item}
          />
        </Panel>
      </PageContent>
    </>
  );
}
