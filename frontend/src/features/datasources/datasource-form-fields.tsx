import { getApiFieldError } from '../../api/client';
import type { DataSource } from '../../api/types';
import type { EntityPickerProps } from '../../components/entity-picker';
import { EntityPicker } from '../../components/entity-picker';
import { FormFieldError } from '../../components/form-errors';
import { RequiredMark } from '../../components/required-mark';
import { SecretInput } from '../../components/secret-input';
import { RESTDataSourceFields } from './rest-datasource-fields';
import type { RESTDataSourceDraft } from './rest';

function record(value: unknown): Record<string, unknown> {
  return value && typeof value === 'object' && !Array.isArray(value)
    ? (value as Record<string, unknown>)
    : {};
}

function stringValue(values: Record<string, unknown>, key: string): string {
  return typeof values[key] === 'string' ? values[key] : '';
}

function patternsValue(values: Record<string, unknown>): string {
  const patterns = values.include_patterns;
  return Array.isArray(patterns)
    ? patterns
        .filter((item): item is string => typeof item === 'string')
        .join('\n')
    : '';
}

export function DataSourceFormFields({
  disabled = false,
  error,
  onRestDraftChange,
  onTeamChange,
  onTypeChange,
  restDraft,
  source,
  teamPicker,
  type,
}: {
  disabled?: boolean;
  error?: unknown;
  onRestDraftChange: (value: RESTDataSourceDraft) => void;
  onTeamChange?: (teamId: number | undefined) => void;
  onTypeChange?: (type: string) => void;
  restDraft: RESTDataSourceDraft;
  source?: DataSource;
  teamPicker?: EntityPickerProps;
  type: string;
}) {
  const selectedType = source?.type ?? type;
  const values = record(source?.type_values);
  const nameError = getApiFieldError(error, 'name');

  return (
    <div className="space-y-6">
      <div className="grid gap-5 sm:grid-cols-2">
        <label>
          <span className="icn-label">
            Name
            <RequiredMark />
          </span>
          <input
            aria-describedby={
              selectedType === 'rest' && nameError
                ? 'data-source-name-error'
                : undefined
            }
            aria-invalid={selectedType === 'rest' && Boolean(nameError)}
            className="icn-input"
            defaultValue={source?.name}
            disabled={disabled}
            name="name"
            required
          />
          {selectedType === 'rest' ? (
            <FormFieldError id="data-source-name-error" message={nameError} />
          ) : null}
        </label>
        {teamPicker ? (
          <label htmlFor="data-source-team">
            <span className="icn-label">
              Owning team
              <RequiredMark />
            </span>
            <EntityPicker
              {...teamPicker}
              id="data-source-team"
              name="team"
              onValueChange={onTeamChange}
              placeholder="Select a team"
              required
            />
          </label>
        ) : source ? (
          <label>
            <span className="icn-label">Owning team</span>
            <input
              className="icn-input"
              disabled
              readOnly
              value={source.team?.name ?? ''}
            />
          </label>
        ) : null}
        <label>
          <span className="icn-label">
            Type
            <RequiredMark />
          </span>
          <select
            className="icn-input"
            disabled={Boolean(source) || disabled}
            name="type"
            onChange={(event) => onTypeChange?.(event.target.value)}
            required
            value={selectedType}
          >
            <option value="local">Local</option>
            <option value="git">Git</option>
            <option value="rest">REST</option>
          </select>
        </label>
      </div>
      {selectedType === 'git' ? (
        <fieldset className="space-y-4 rounded-md border border-slate-200 p-4">
          <legend className="px-1 text-sm font-semibold">Git connection</legend>
          <label>
            <span className="icn-label">
              Repository URL
              <RequiredMark />
            </span>
            <input
              className="icn-input"
              defaultValue={stringValue(values, 'url')}
              disabled={disabled}
              name="url"
              placeholder="https://example.com/team/repository.git"
              required
              type="url"
            />
          </label>
          <label>
            <span className="icn-label">
              Branch
              <RequiredMark />
            </span>
            <input
              className="icn-input"
              defaultValue={stringValue(values, 'branch')}
              disabled={disabled}
              name="branch"
              required
            />
          </label>
          <div className="grid gap-4 sm:grid-cols-2">
            <label>
              <span className="icn-label">Username</span>
              <input
                autoComplete="username"
                className="icn-input"
                defaultValue={stringValue(values, 'username')}
                disabled={disabled}
                name="username"
              />
            </label>
            <label>
              <span className="icn-label">Password</span>
              <SecretInput
                autoComplete="new-password"
                disabled={disabled}
                name="password"
                placeholder={
                  disabled
                    ? 'Password hidden'
                    : source
                      ? 'Leave blank to keep current password'
                      : undefined
                }
                revealLabel="password"
              />
            </label>
          </div>
          <label>
            <span className="icn-label">
              Include patterns
              <RequiredMark />
            </span>
            <textarea
              className="icn-input min-h-24 font-mono"
              defaultValue={patternsValue(values)}
              disabled={disabled}
              name="include_patterns"
              placeholder={'modules/**\nvalidators/**'}
              required
            />
            <span className="mt-1 block text-xs text-slate-500">
              One glob pattern per line.
            </span>
          </label>
        </fieldset>
      ) : null}
      {selectedType === 'rest' ? (
        <RESTDataSourceFields
          disabled={disabled}
          error={disabled ? undefined : error}
          onChange={onRestDraftChange}
          value={restDraft}
        />
      ) : null}
    </div>
  );
}
