import { useEffect, useRef, useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Lock, Pencil, Plus } from 'lucide-react';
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
import {
  createValidatorDataFile,
  listDataFiles,
  listTeamDataSourceOptions,
  updateValidatorDataFile,
} from './api';

export const VALIDATOR_FILE_STUB =
  'function validate(block, context) {\n  return null;\n}\n';

export const VALIDATOR_EDITOR_HEIGHT = '240px';

export const VALIDATOR_FILE_DISCLAIMER =
  'Validator file changes are saved to the data source immediately. Saving this block template is a separate step.';

type InlineMode = 'view' | 'edit' | 'create';

function normalizeValidatorPath(path: string): string {
  return path.replace(/^\/+|\/+$/g, '');
}

type ValidatorFileSectionProps = {
  teamId: number;
  validatorSourceId: number;
  onSourceChange: (sourceId: number) => void;
  initialSourceOption?: EntityOption;
  selectedFileId?: number;
  path: string;
  onFileSelect: (fileId: number | undefined, path: string) => void;
  sourceType?: 'local' | 'git';
};

function EditorActions({
  saving,
  onCancel,
  onSave,
  saveLabel = 'Save file',
}: {
  saving: boolean;
  onCancel: () => void;
  onSave: () => void;
  saveLabel?: string;
}) {
  return (
    <div className="flex flex-wrap items-center gap-2">
      <button
        className="icn-button-primary"
        disabled={saving}
        onClick={onSave}
        type="button"
      >
        {saving ? 'Saving…' : saveLabel}
      </button>
      <button
        className="icn-button-secondary"
        disabled={saving}
        onClick={onCancel}
        type="button"
      >
        Cancel
      </button>
    </div>
  );
}

export function ValidatorFileSection({
  teamId,
  validatorSourceId,
  onSourceChange,
  initialSourceOption,
  selectedFileId,
  path,
  onFileSelect,
  sourceType,
}: ValidatorFileSectionProps) {
  const queryClient = useQueryClient();
  const validatorFilePaths = useRef(new Map<number, string>());
  const [inlineMode, setInlineMode] = useState<InlineMode>('view');
  const [draftPath, setDraftPath] = useState('');
  const [draftContent, setDraftContent] = useState(VALIDATOR_FILE_STUB);
  const [baselineContent, setBaselineContent] = useState('');
  const canManageFiles = sourceType === 'local';
  const filePreview = useQuery({
    queryKey: ['files', selectedFileId, 'validator-preview'],
    queryFn: () => getFile(selectedFileId!),
    enabled: selectedFileId !== undefined,
  });

  const saveFile = useMutation({
    mutationFn: async () => {
      if (inlineMode === 'create') {
        const normalized = normalizeValidatorPath(draftPath);
        if (!normalized) throw new Error('Enter a path.');
        if (!draftContent.trim()) throw new Error('Enter validator code.');
        const created = await createValidatorDataFile(
          validatorSourceId,
          normalized,
          draftContent,
        );
        if (!created.id) throw new Error('File was not created.');
        return {
          fileId: created.id,
          path: created.path ?? normalized,
        };
      }
      if (!selectedFileId) throw new Error('Select a validator file to edit.');
      if (!draftContent.trim()) throw new Error('Enter validator code.');
      await updateValidatorDataFile(selectedFileId, draftContent);
      return { fileId: selectedFileId, path };
    },
    onSuccess: async ({ fileId, path: savedPath }) => {
      validatorFilePaths.current.set(fileId, savedPath);
      onFileSelect(fileId, savedPath);
      setInlineMode('view');
      setBaselineContent(draftContent);
      await queryClient.invalidateQueries({
        queryKey: [
          'entity-picker',
          'datasources',
          validatorSourceId,
          'files',
          'validator',
        ],
      });
      await queryClient.invalidateQueries({
        queryKey: ['files', fileId, 'validator-preview'],
      });
    },
  });

  useEffect(() => {
    setInlineMode('view');
    saveFile.reset();
    // eslint-disable-next-line react-hooks/exhaustive-deps -- reset when selection changes
  }, [selectedFileId, validatorSourceId]);

  useEffect(() => {
    if (filePreview.data?.data !== undefined) {
      setBaselineContent(filePreview.data.data);
      if (inlineMode === 'view') {
        setDraftContent(filePreview.data.data);
      }
    }
  }, [filePreview.data?.data, inlineMode]);

  function startCreate() {
    saveFile.reset();
    setDraftPath('');
    setDraftContent(VALIDATOR_FILE_STUB);
    setInlineMode('create');
    onFileSelect(undefined, '');
  }

  function startEdit() {
    if (!filePreview.data?.data) return;
    saveFile.reset();
    setDraftContent(filePreview.data.data);
    setBaselineContent(filePreview.data.data);
    setInlineMode('edit');
  }

  function cancelInlineEdit() {
    saveFile.reset();
    if (inlineMode === 'create') {
      setInlineMode('view');
      setDraftPath('');
      setDraftContent(VALIDATOR_FILE_STUB);
      return;
    }
    setDraftContent(baselineContent);
    setInlineMode('view');
  }

  const showCreateButton =
    canManageFiles && !selectedFileId && inlineMode !== 'create';
  const showEditButton =
    canManageFiles && selectedFileId !== undefined && inlineMode === 'view';
  const previewContent = filePreview.data?.data ?? '';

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
          onValueChange={(value) => {
            setInlineMode('view');
            saveFile.reset();
            onSourceChange(value ?? 0);
          }}
          placeholder="Select a data source"
          queryKey={['teams', teamId, 'data-sources', 'template-validator']}
          required
          selectedOption={initialSourceOption}
          value={validatorSourceId || undefined}
        />
      </label>

      <div className="space-y-4 rounded-md border border-slate-200 p-4">
        <h3 className="text-sm font-semibold text-slate-900">Validator file</h3>

        {validatorSourceId <= 0 ? (
          <p className="text-sm text-slate-500">
            Select a data source to choose or create a validator file.
          </p>
        ) : (
          <div className="space-y-4">
            {inlineMode !== 'create' ? (
              <label htmlFor="validator-file-path">
                <span className="icn-label">Validator file path</span>
                <div className="mt-1">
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
                      setInlineMode('view');
                      saveFile.reset();
                      onFileSelect(
                        value,
                        value
                          ? (validatorFilePaths.current.get(value) ?? '')
                          : '',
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
                </div>
              </label>
            ) : null}

            {canManageFiles ? (
              <p className="text-xs text-slate-500">
                {VALIDATOR_FILE_DISCLAIMER}
              </p>
            ) : null}

            {showCreateButton ? (
              <button
                aria-label="Create validator file"
                className="icn-button-secondary bg-slate-100"
                onClick={startCreate}
                type="button"
              >
                <Plus aria-hidden="true" className="size-4" />
                Create file
              </button>
            ) : null}

            {showEditButton ? (
              <button
                aria-label="Edit validator file"
                className="icn-button-secondary bg-slate-100"
                onClick={startEdit}
                type="button"
              >
                <Pencil aria-hidden="true" className="size-4" />
                Edit
              </button>
            ) : null}

            {sourceType === 'git' ? (
              <p className="text-xs text-slate-500">
                Git validator files come from sync.
              </p>
            ) : null}

            {inlineMode === 'create' ? (
              <div className="space-y-4 rounded-md border border-blue-200 bg-blue-50/40 p-4">
                <p className="text-sm font-medium text-slate-900">
                  Creating a new validator file
                </p>
                <EditorActions
                  onCancel={cancelInlineEdit}
                  onSave={() => saveFile.mutate()}
                  saving={saveFile.isPending}
                />
                {saveFile.error ? (
                  <ApiErrorBanner error={saveFile.error} />
                ) : null}
                <label>
                  <span className="icn-label">New file path</span>
                  <input
                    className="icn-input font-mono"
                    onChange={(event) => setDraftPath(event.target.value)}
                    placeholder="validators/new-validator.js"
                    value={draftPath}
                  />
                </label>
                <CodeEditor
                  javascriptMode
                  label="Validator code"
                  minHeight={VALIDATOR_EDITOR_HEIGHT}
                  onChange={setDraftContent}
                  value={draftContent}
                />
              </div>
            ) : null}

            {selectedFileId && inlineMode !== 'create' ? (
              filePreview.isPending ? (
                <p className="text-sm text-slate-500">Loading file preview…</p>
              ) : filePreview.error ? (
                <ApiErrorBanner error={filePreview.error} />
              ) : inlineMode === 'edit' ? (
                <div className="space-y-4 rounded-md border border-amber-200 bg-amber-50/40 p-4">
                  <p className="text-sm font-medium text-slate-900">
                    Editing {path}
                  </p>
                  <EditorActions
                    onCancel={cancelInlineEdit}
                    onSave={() => saveFile.mutate()}
                    saving={saveFile.isPending}
                  />
                  {saveFile.error ? (
                    <ApiErrorBanner error={saveFile.error} />
                  ) : null}
                  <CodeEditor
                    javascriptMode
                    label="Validator code"
                    minHeight={VALIDATOR_EDITOR_HEIGHT}
                    onChange={setDraftContent}
                    value={draftContent}
                  />
                </div>
              ) : (
                <div className="space-y-3">
                  <div className="flex items-center gap-2 text-sm text-slate-600">
                    <Lock aria-hidden="true" className="size-4 shrink-0" />
                    <span>Locked preview — click Edit to change this file</span>
                  </div>
                  <CodeEditor
                    disabled
                    editorClassName="bg-slate-100"
                    hint={
                      <>
                        Or open the{' '}
                        <Link
                          className="icn-link"
                          rel="noreferrer"
                          target="_blank"
                          to={`/files/${selectedFileId}?language=javascript`}
                        >
                          full file editor
                        </Link>
                      </>
                    }
                    javascriptMode
                    label="Validator code"
                    minHeight={VALIDATOR_EDITOR_HEIGHT}
                    onChange={() => {}}
                    value={previewContent}
                  />
                </div>
              )
            ) : null}
          </div>
        )}
      </div>
    </div>
  );
}
