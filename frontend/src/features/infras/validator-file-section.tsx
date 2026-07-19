import { useRef } from 'react';
import { useQuery } from '@tanstack/react-query';
import { Link } from 'react-router-dom';

import { ApiErrorBanner } from '../../components/api-error-banner';
import {
  ENTITY_PICKER_PAGE_SIZE,
  EntityPicker,
  toEntityPage,
  type EntityOption,
} from '../../components/entity-picker';
import { CodeEditor } from '../../components/structured-editor';
import { getFile } from '../datasources/api';
import { listDataFiles, listTeamDataSourceOptions } from './api';

export const VALIDATOR_FILE_STUB =
  'function validate(block, context) {\n  return null;\n}\n';

export const VALIDATOR_EDITOR_HEIGHT = '240px';

export type ValidatorFileMode = 'existing' | 'create';

type ValidatorFileSectionProps = {
  teamId: number;
  validatorSourceId: number;
  onSourceChange: (sourceId: number) => void;
  initialSourceOption?: EntityOption;
  mode: ValidatorFileMode;
  onModeChange: (mode: ValidatorFileMode) => void;
  selectedFileId?: number;
  path: string;
  onFileSelect: (fileId: number | undefined, path: string) => void;
  draftPath: string;
  draftContent: string;
  onDraftPathChange: (path: string) => void;
  onDraftContentChange: (content: string) => void;
  sourceType?: 'local' | 'git';
};

function ModeToggle({
  mode,
  onModeChange,
  showCreate,
}: {
  mode: ValidatorFileMode;
  onModeChange: (mode: ValidatorFileMode) => void;
  showCreate: boolean;
}) {
  const options: { value: ValidatorFileMode; label: string }[] = [
    { value: 'existing', label: 'Existing file' },
  ];
  if (showCreate) {
    options.push({ value: 'create', label: 'Create new file' });
  }

  return (
    <div
      aria-label="Validator file source"
      className="inline-flex rounded-md border border-slate-300 p-0.5"
      role="group"
    >
      {options.map((option) => (
        <button
          aria-pressed={mode === option.value}
          className={`rounded px-3 py-1.5 text-sm font-medium ${
            mode === option.value
              ? 'bg-slate-900 text-white'
              : 'text-slate-600 hover:bg-slate-100'
          }`}
          key={option.value}
          onClick={() => onModeChange(option.value)}
          type="button"
        >
          {option.label}
        </button>
      ))}
    </div>
  );
}

export function ValidatorFileSection({
  teamId,
  validatorSourceId,
  onSourceChange,
  initialSourceOption,
  mode,
  onModeChange,
  selectedFileId,
  path,
  onFileSelect,
  draftPath,
  draftContent,
  onDraftPathChange,
  onDraftContentChange,
  sourceType,
}: ValidatorFileSectionProps) {
  const validatorFilePaths = useRef(new Map<number, string>());
  const canCreate = sourceType === 'local';
  const filePreview = useQuery({
    queryKey: ['files', selectedFileId, 'validator-preview'],
    queryFn: () => getFile(selectedFileId!),
    enabled: mode === 'existing' && selectedFileId !== undefined,
  });

  function handleModeChange(next: ValidatorFileMode) {
    if (next === mode) return;
    if (next === 'create') {
      onFileSelect(undefined, '');
    } else {
      onDraftPathChange('');
      onDraftContentChange(VALIDATOR_FILE_STUB);
    }
    onModeChange(next);
  }

  return (
    <div className="space-y-4">
      <label htmlFor="template-validator-data-source">
        <span className="icn-label">Validator data source</span>
        <EntityPicker
          id="template-validator-data-source"
          loadOptions={async (query, page, signal) =>
            toEntityPage(
              await listTeamDataSourceOptions(
                teamId,
                {
                  page,
                  size: ENTITY_PICKER_PAGE_SIZE,
                  q: query,
                  sort: 'name',
                },
                signal,
              ),
              (source) => ({
                value: source.id!,
                label: `${source.name} (${source.type})`,
              }),
            )
          }
          name="validator_data_source"
          onValueChange={(value) => onSourceChange(value ?? 0)}
          placeholder="Select a data source"
          queryKey={['teams', teamId, 'data-sources', 'template-validator']}
          required
          selectedOption={initialSourceOption}
          value={validatorSourceId || undefined}
        />
      </label>

      <div className="space-y-4 rounded-md border border-slate-200 p-4">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <h3 className="text-sm font-semibold text-slate-900">
            Validator file
          </h3>
          {validatorSourceId > 0 ? (
            <ModeToggle
              mode={mode}
              onModeChange={handleModeChange}
              showCreate={canCreate}
            />
          ) : null}
        </div>

        {validatorSourceId <= 0 ? (
          <p className="text-sm text-slate-500">
            Select a data source to choose or create a validator file.
          </p>
        ) : null}

        {validatorSourceId > 0 && mode === 'existing' ? (
          <div className="space-y-4">
            <label htmlFor="validator-file-path">
              <span className="icn-label">Validator file path</span>
              <EntityPicker
                className="font-mono"
                id="validator-file-path"
                loadOptions={async (query, page, signal) => {
                  const result = await listDataFiles(
                    validatorSourceId,
                    {
                      page,
                      size: ENTITY_PICKER_PAGE_SIZE,
                      q: query,
                      sort: 'path',
                    },
                    signal,
                  );
                  for (const file of result.items ?? []) {
                    if (file.id && file.path) {
                      validatorFilePaths.current.set(file.id, file.path);
                    }
                  }
                  return toEntityPage(result, (file) => ({
                    value: file.id!,
                    label: file.path ?? `File #${file.id}`,
                  }));
                }}
                onValueChange={(value) => {
                  onFileSelect(
                    value,
                    value ? (validatorFilePaths.current.get(value) ?? '') : '',
                  );
                }}
                placeholder="Select a validator file"
                queryKey={[
                  'datasources',
                  validatorSourceId,
                  'files',
                  'validator',
                ]}
                required
                selectedOption={
                  selectedFileId && path
                    ? { value: selectedFileId, label: path }
                    : undefined
                }
                value={selectedFileId}
              />
            </label>
            {sourceType === 'git' ? (
              <p className="text-xs text-slate-500">
                Git validator files come from sync.
              </p>
            ) : null}
            {selectedFileId ? (
              filePreview.isPending ? (
                <p className="text-sm text-slate-500">Loading file preview…</p>
              ) : filePreview.error ? (
                <ApiErrorBanner error={filePreview.error} />
              ) : (
                <CodeEditor
                  disabled
                  editorClassName="bg-slate-50"
                  hint={
                    <>
                      Read-only preview — edit in the{' '}
                      <Link
                        className="icn-link"
                        rel="noreferrer"
                        target="_blank"
                        to={`/files/${selectedFileId}?language=javascript`}
                      >
                        file editor
                      </Link>
                    </>
                  }
                  javascriptMode
                  label="Validator code"
                  minHeight={VALIDATOR_EDITOR_HEIGHT}
                  onChange={() => {}}
                  value={filePreview.data?.data ?? ''}
                />
              )
            ) : null}
          </div>
        ) : null}

        {validatorSourceId > 0 && mode === 'create' && canCreate ? (
          <div className="space-y-4">
            <label>
              <span className="icn-label">New validator file path</span>
              <input
                aria-label="New validator file path"
                className="icn-input font-mono"
                onChange={(event) => onDraftPathChange(event.target.value)}
                placeholder="validators/new-validator.js"
                required
                value={draftPath}
              />
            </label>
            <CodeEditor
              javascriptMode
              label="Validator code"
              minHeight={VALIDATOR_EDITOR_HEIGHT}
              onChange={onDraftContentChange}
              value={draftContent}
            />
            <p className="text-xs text-slate-500">
              The file is created when you save this template.
            </p>
          </div>
        ) : null}
      </div>
    </div>
  );
}
