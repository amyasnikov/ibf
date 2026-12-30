import { useEffect, useMemo, useState, type FormEvent } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Save, Trash2 } from 'lucide-react';
import { useNavigate, useParams, useSearchParams } from 'react-router-dom';

import { ApiErrorBanner } from '../../components/api-error-banner';
import { DeletePreviewDialog } from '../../components/delete-preview-dialog';
import { formatDate } from '../../components/format';
import { PageContent, Panel } from '../../components/page';
import { PageHeader } from '../../components/page-header';
import { CodeEditor } from '../../components/structured-editor';
import { dataSourceKeys, getDataSource, getFile, updateFile } from './api';
import { useDataSourceAccess } from './hooks';
import {
  DATA_SOURCE_OWNER_ONLY_TOOLTIP,
  dataSourceRoleTone,
  dataSourceTypeLabel,
} from './model';
import { DataFileTabs } from './shared';
import { parseJsonViewData } from './json-file-view';
import { JsonFileViewer } from './json-file-viewer';

function fileIdFrom(value: string | undefined): number {
  const parsed = Number(value);
  return Number.isInteger(parsed) && parsed > 0 ? parsed : 0;
}

export function DataFilePage() {
  const fileId = fileIdFrom(useParams().fileId);
  const [search] = useSearchParams();
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const [path, setPath] = useState('');
  const [data, setData] = useState('');
  const [dirty, setDirty] = useState(false);
  const [deleteOpen, setDeleteOpen] = useState(false);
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
  const { role, canManage, canEditFiles } = useDataSourceAccess(source.data);
  const consumerReadOnly = source.data?.type === 'local' && !canEditFiles;
  const mutationDisabledReason = canEditFiles
    ? undefined
    : consumerReadOnly
      ? DATA_SOURCE_OWNER_ONLY_TOOLTIP
      : 'Synchronized files change through source sync.';
  const mutation = useMutation({
    mutationFn: () => updateFile(fileId, { path, data }),
    onSuccess: async () => {
      await Promise.all([
        queryClient.invalidateQueries({
          queryKey: dataSourceKeys.file(fileId),
        }),
        queryClient.invalidateQueries({
          queryKey: ['data-sources', dataSourceId, 'files'],
        }),
      ]);
      setDirty(false);
    },
  });

  useEffect(() => {
    if (file.data && !dirty) {
      setPath(file.data.path ?? '');
      setData(file.data.data ?? '');
    }
  }, [dirty, file.data]);

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    mutation.mutate();
  }

  const local = source.data?.type === 'local';
  const javascriptMode =
    search.get('language') === 'javascript' || path.endsWith('.js');
  const fileData = file.data?.data ?? '';
  const sourceType = source.data?.type;
  const jsonViewData = useMemo(
    () =>
      sourceType !== undefined && !canEditFiles && !javascriptMode
        ? parseJsonViewData(fileData)
        : undefined,
    [canEditFiles, fileData, javascriptMode, sourceType],
  );

  if (!fileId) {
    return (
      <PageContent>
        <ApiErrorBanner error={new Error('Invalid file ID.')} />
      </PageContent>
    );
  }

  return (
    <>
      <form noValidate onSubmit={submit}>
        <PageHeader
          actions={
            <>
              <button
                className="icn-button-secondary text-red-700"
                disabled={!canEditFiles || mutation.isPending}
                onClick={() => setDeleteOpen(true)}
                title={
                  mutation.isPending
                    ? 'Wait for the save to finish.'
                    : (mutationDisabledReason ?? 'Preview deletion')
                }
                type="button"
              >
                <Trash2 aria-hidden="true" className="size-4" />
                Delete
              </button>
              <button
                className="icn-button-primary"
                disabled={!canEditFiles || mutation.isPending}
                title={mutationDisabledReason}
                type="submit"
              >
                <Save aria-hidden="true" className="size-4" />
                {mutation.isPending ? 'Saving…' : 'Save'}
              </button>
            </>
          }
          breadcrumbs={[
            { label: 'Data Sources', to: '/datasources' },
            {
              label: source.data?.name ?? `Source #${dataSourceId}`,
              to: dataSourceId
                ? `/datasources/${dataSourceId}/files`
                : undefined,
            },
            { label: file.data?.path ?? `File #${fileId}` },
          ]}
          badge={{ label: role, tone: dataSourceRoleTone(role) }}
          description={
            consumerReadOnly
              ? 'View the path and contents of this local file. Only the owning team can edit it.'
              : local
                ? 'Edit the path and text contents stored in this local source.'
                : `This ${dataSourceTypeLabel(source.data?.type)}-backed file is read-only and changes through source sync.`
          }
          metadata={
            file.data ? (
              <span>
                Created {formatDate(file.data.created_at)} · Updated{' '}
                {formatDate(file.data.updated_at)} · Checksum{' '}
                {file.data.checksum ?? '—'}
              </span>
            ) : undefined
          }
          title={file.data?.path ?? 'Data file'}
        />
        {local ? <DataFileTabs canRead={canManage} fileId={fileId} /> : null}
        <PageContent>
          {file.error ? (
            <ApiErrorBanner
              error={file.error}
              onRetry={() => void file.refetch()}
            />
          ) : null}
          {source.error ? <ApiErrorBanner error={source.error} /> : null}
          {mutation.error ? <ApiErrorBanner error={mutation.error} /> : null}
          {mutation.isSuccess ? (
            <p
              className="rounded-md border border-emerald-200 bg-emerald-50 p-3 text-sm text-emerald-800"
              role="status"
            >
              File saved.
            </p>
          ) : null}
          {file.isPending ? (
            <p className="text-sm text-slate-600" role="status">
              Loading file…
            </p>
          ) : file.data ? (
            <Panel>
              <div className="space-y-5 p-5">
                <label>
                  <span className="icn-label">Path</span>
                  <input
                    className="icn-input font-mono"
                    disabled={!canEditFiles || mutation.isPending}
                    onChange={(event) => {
                      setPath(event.target.value);
                      setDirty(true);
                    }}
                    required
                    value={path}
                  />
                </label>
                {jsonViewData !== undefined ? (
                  <JsonFileViewer
                    key={fileId}
                    label="File contents"
                    value={jsonViewData}
                  />
                ) : (
                  <CodeEditor
                    disabled={!canEditFiles || mutation.isPending}
                    javascriptMode={javascriptMode}
                    label="File contents"
                    onChange={(value) => {
                      setData(value);
                      setDirty(true);
                    }}
                    value={data}
                  />
                )}
              </div>
            </Panel>
          ) : null}
        </PageContent>
      </form>
      <DeletePreviewDialog
        invalidate={[dataSourceKeys.all]}
        onClose={() => setDeleteOpen(false)}
        onDeleted={() =>
          navigate(
            dataSourceId
              ? `/datasources/${dataSourceId}/files`
              : '/datasources',
          )
        }
        open={deleteOpen}
        path={`/files/${fileId}`}
        preview={false}
        target={{ entity: 'data_file', id: fileId, name: file.data?.path }}
      />
    </>
  );
}
