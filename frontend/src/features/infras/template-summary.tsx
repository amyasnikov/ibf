import type { ReactNode } from 'react';
import { useQuery } from '@tanstack/react-query';
import { Link } from 'react-router-dom';

import type { BlockTemplate } from '../../api/types';
import type { BlockTemplateField } from '../../api/template-fields';
import { ApiErrorBanner } from '../../components/api-error-banner';
import { DetailGrid, Panel } from '../../components/page';
import { CodeEditor } from '../../components/structured-editor';
import { getFile } from '../datasources/api';
import { listDataFiles } from './api';
import { TemplateFieldsView } from './template-field-editor';
import { dataSourceFilesLink, dataSourcePathLink } from './template-source';
import { TemplateIaCSourceLink } from './template-iac-source-link';
import { VALIDATOR_EDITOR_HEIGHT } from './validator-file-section';

function SummaryValue({
  to,
  children,
  mono,
}: {
  to?: string;
  children?: ReactNode;
  mono?: boolean;
}) {
  if (children === undefined || children === null || children === '') {
    return <>—</>;
  }
  const content = mono ? (
    <span className="font-mono">{children}</span>
  ) : (
    children
  );
  if (!to) {
    return <>{content}</>;
  }
  return (
    <Link className={`icn-link${mono ? ' font-mono' : ''}`} to={to}>
      {children}
    </Link>
  );
}

function IaCModulePanel({ template }: { template: BlockTemplate }) {
  const infraId = template.infra?.id;

  return (
    <Panel title="IaC module">
      <DetailGrid
        items={[
          {
            label: 'Infra',
            value: (
              <SummaryValue
                to={infraId ? `/infras/${infraId}/overview` : undefined}
              >
                {template.infra?.name}
              </SummaryValue>
            ),
          },
          {
            label: 'Source',
            value: (
              <TemplateIaCSourceLink
                className="icn-link font-mono"
                iac={template.iac}
              />
            ),
          },
        ]}
      />
    </Panel>
  );
}

function ValidatorPanel({ template }: { template: BlockTemplate }) {
  const validator = template.validator;
  const dataSourceId = validator?.data_source?.id;
  const validatorPath = validator?.path;

  const fileLookup = useQuery({
    queryKey: ['datasources', dataSourceId, 'files', 'summary', validatorPath],
    queryFn: ({ signal }) =>
      listDataFiles(
        dataSourceId!,
        {
          page: 1,
          size: 1,
          q: '',
          sort: 'path',
          path: validatorPath!,
        },
        signal,
      ),
    enabled: dataSourceId !== undefined && Boolean(validatorPath),
  });
  const fileId = fileLookup.data?.items?.[0]?.id;
  const fileContent = useQuery({
    queryKey: ['files', fileId, 'validator-summary'],
    queryFn: () => getFile(fileId!),
    enabled: fileId !== undefined,
  });

  if (!validator) {
    return (
      <Panel title="Validator">
        <p className="p-5 text-sm text-slate-600">No validator configured.</p>
      </Panel>
    );
  }

  const validatorFileLink = fileId
    ? `/files/${fileId}?language=javascript`
    : dataSourcePathLink(dataSourceId, validatorPath);

  return (
    <Panel title="Validator">
      {validator.error ? (
        <div className="px-5 pt-5">
          <ApiErrorBanner error={new Error(validator.error)} />
        </div>
      ) : null}
      <DetailGrid
        className="sm:grid-cols-1"
        items={[
          { label: 'Type', value: validator.type ?? '—' },
          {
            label: 'Data source',
            value: (
              <SummaryValue to={dataSourceFilesLink(dataSourceId)}>
                {validator.data_source?.name}
              </SummaryValue>
            ),
          },
          {
            label: 'File path',
            value: (
              <SummaryValue mono to={validatorFileLink}>
                {validatorPath}
              </SummaryValue>
            ),
          },
        ]}
      />
      {validatorPath ? (
        <div className="px-5 pb-5">
          {fileLookup.isPending || fileContent.isPending ? (
            <p className="text-sm text-slate-500">Loading validator code…</p>
          ) : fileLookup.error || fileContent.error ? (
            <ApiErrorBanner error={fileLookup.error ?? fileContent.error!} />
          ) : (
            <CodeEditor
              disabled
              javascriptMode
              label="Validator code"
              minHeight={VALIDATOR_EDITOR_HEIGHT}
              onChange={() => {}}
              value={fileContent.data?.data ?? ''}
            />
          )}
        </div>
      ) : null}
    </Panel>
  );
}

function FormFieldsPanel({
  displayFields,
  infraId,
}: {
  displayFields: BlockTemplateField[] | null;
  infraId: number;
}) {
  return (
    <Panel title="Form fields">
      {displayFields ? (
        <TemplateFieldsView fields={displayFields} infraId={infraId} />
      ) : (
        <p className="p-5 text-sm text-red-700" role="alert">
          This template contains an unsupported form field.
        </p>
      )}
    </Panel>
  );
}

export function BlockTemplateReadOnlyContent({
  template,
  displayFields,
}: {
  template: BlockTemplate;
  displayFields: BlockTemplateField[] | null;
}) {
  return (
    <div className="grid gap-6 xl:grid-cols-2">
      <div className="space-y-6">
        <IaCModulePanel template={template} />
        <FormFieldsPanel
          displayFields={displayFields}
          infraId={template.infra?.id ?? 0}
        />
      </div>
      <ValidatorPanel template={template} />
    </div>
  );
}
