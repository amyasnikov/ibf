import { useId } from 'react';
import { Plus, Trash2 } from 'lucide-react';

import { SecretInput } from '../../components/secret-input';
import { FieldError, fieldErrorProps, TextField } from './field';
import type {
  RESTEndpointDraft,
  RESTHeaderDraft,
  RESTPaginationDraft,
  RESTDataSourceDraft,
} from './rest';

export function RESTDataSourceFields({
  disabled = false,
  error,
  onChange,
  value,
}: {
  disabled?: boolean;
  error?: unknown;
  onChange: (value: RESTDataSourceDraft) => void;
  value: RESTDataSourceDraft;
}) {
  const idPrefix = useId();

  function patchHeader(id: number, patch: Partial<RESTHeaderDraft>) {
    onChange({
      ...value,
      headers: value.headers.map((header) =>
        header.id === id ? { ...header, ...patch } : header,
      ),
    });
  }

  function patchEndpoint(id: number, patch: Partial<RESTEndpointDraft>) {
    onChange({
      ...value,
      endpoints: value.endpoints.map((endpoint) =>
        endpoint.id === id ? { ...endpoint, ...patch } : endpoint,
      ),
    });
  }

  function addHeader() {
    onChange({
      ...value,
      headers: [
        ...value.headers,
        {
          id: value.nextRowId,
          name: '',
          value: '',
          secret: false,
          storedSecret: false,
        },
      ],
      nextRowId: value.nextRowId + 1,
    });
  }

  function addEndpoint() {
    onChange({
      ...value,
      endpoints: [
        ...value.endpoints,
        { id: value.nextRowId, path: '', file: '', jq: '' },
      ],
      nextRowId: value.nextRowId + 1,
    });
  }

  return (
    <div className="space-y-6">
      <fieldset className="grid gap-4 rounded-md border border-slate-200 p-4 sm:grid-cols-[minmax(0,1fr)_11rem]">
        <legend className="px-1 text-sm font-semibold">REST connection</legend>
        <TextField
          disabled={disabled}
          error={error}
          field="type_values.base_url"
          id={`${idPrefix}-base-url`}
          label="Base URL"
          onChange={(baseUrl) => onChange({ ...value, baseUrl })}
          placeholder="https://source-of-truth.example.com"
          required
          type="url"
          value={value.baseUrl}
        />
        <TextField
          disabled={disabled}
          error={error}
          field="type_values.max_parallel"
          id={`${idPrefix}-max-parallel`}
          label="Parallel requests"
          min={1}
          onChange={(maxParallel) => onChange({ ...value, maxParallel })}
          required
          step={1}
          type="number"
          value={value.maxParallel}
        />
        <div className="sm:col-span-2">
          <FieldError
            error={error}
            field="type_values"
            id={`${idPrefix}-type-values`}
          />
        </div>
      </fieldset>

      <section aria-labelledby={`${idPrefix}-headers-heading`}>
        <div className="mb-3 flex items-center justify-between gap-3">
          <div>
            <h3
              className="text-sm font-semibold text-slate-900"
              id={`${idPrefix}-headers-heading`}
            >
              Headers
            </h3>
            <p className="mt-1 text-xs text-slate-500">
              Sent with every endpoint request.
            </p>
          </div>
          {disabled ? null : (
            <button
              className="icn-button-secondary shrink-0"
              onClick={addHeader}
              type="button"
            >
              <Plus aria-hidden="true" className="size-4" />
              Add header
            </button>
          )}
        </div>
        <FieldError
          error={error}
          field="type_values.headers"
          id={`${idPrefix}-headers`}
        />
        {value.headers.length === 0 ? (
          <p className="rounded-md border border-dashed border-slate-300 p-3 text-sm text-slate-600">
            No custom headers.
          </p>
        ) : (
          <div className="space-y-3">
            {value.headers.map((header, index) => {
              const rowId = `${idPrefix}-header-${header.id}`;
              const nameField = `type_values.headers[${index}].name`;
              const valueField = `type_values.headers[${index}].value`;
              return (
                <fieldset
                  className="grid gap-3 rounded-md border border-slate-200 p-3 sm:grid-cols-2"
                  key={header.id}
                >
                  <legend className="sr-only">Header {index + 1}</legend>
                  <TextField
                    disabled={disabled}
                    error={error}
                    field={nameField}
                    id={`${rowId}-name`}
                    label="Name"
                    mono
                    onChange={(name) => patchHeader(header.id, { name })}
                    placeholder="Authorization"
                    required
                    value={header.name}
                  />
                  <label htmlFor={`${rowId}-value`}>
                    <span className="icn-label">Value</span>
                    {header.secret ? (
                      <SecretInput
                        {...fieldErrorProps(
                          error,
                          valueField,
                          `${rowId}-value`,
                        )}
                        autoComplete="new-password"
                        disabled={disabled}
                        id={`${rowId}-value`}
                        onChange={(event) =>
                          patchHeader(header.id, { value: event.target.value })
                        }
                        placeholder={
                          disabled
                            ? 'Secret value hidden'
                            : header.storedSecret
                              ? 'Leave blank to keep current value'
                              : 'Enter a secret value'
                        }
                        revealLabel={`header ${index + 1} value`}
                        value={header.value}
                      />
                    ) : (
                      <input
                        {...fieldErrorProps(
                          error,
                          valueField,
                          `${rowId}-value`,
                        )}
                        className="icn-input font-mono"
                        disabled={disabled}
                        id={`${rowId}-value`}
                        onChange={(event) =>
                          patchHeader(header.id, { value: event.target.value })
                        }
                        value={header.value}
                      />
                    )}
                    <FieldError
                      error={error}
                      field={valueField}
                      id={`${rowId}-value`}
                    />
                  </label>
                  <div className="flex flex-wrap items-center justify-between gap-2 sm:col-span-2">
                    <label className="inline-flex items-center gap-2 text-sm text-slate-700">
                      <input
                        checked={header.secret}
                        disabled={disabled}
                        onChange={(event) =>
                          patchHeader(header.id, {
                            secret: event.target.checked,
                          })
                        }
                        type="checkbox"
                      />
                      Secret value
                    </label>
                    {disabled ? null : (
                      <button
                        aria-label={`Remove header ${index + 1}`}
                        className="icn-button-secondary text-red-700"
                        onClick={() =>
                          onChange({
                            ...value,
                            headers: value.headers.filter(
                              (item) => item.id !== header.id,
                            ),
                          })
                        }
                        type="button"
                      >
                        <Trash2 aria-hidden="true" className="size-4" />
                        Remove
                      </button>
                    )}
                  </div>
                </fieldset>
              );
            })}
          </div>
        )}
      </section>

      <section aria-labelledby={`${idPrefix}-endpoints-heading`}>
        <div className="mb-3 flex items-center justify-between gap-3">
          <div>
            <h3
              className="text-sm font-semibold text-slate-900"
              id={`${idPrefix}-endpoints-heading`}
            >
              Endpoints
            </h3>
            <p className="mt-1 text-xs text-slate-500">
              Each response is stored as one JSON file.
            </p>
          </div>
          {disabled ? null : (
            <button
              className="icn-button-secondary shrink-0"
              onClick={addEndpoint}
              type="button"
            >
              <Plus aria-hidden="true" className="size-4" />
              Add endpoint
            </button>
          )}
        </div>
        <FieldError
          error={error}
          field="type_values.endpoints"
          id={`${idPrefix}-endpoints`}
        />
        {value.endpoints.length === 0 ? (
          <p className="rounded-md border border-dashed border-slate-300 p-3 text-sm text-slate-600">
            No endpoints. Add one for each JSON response to synchronize.
          </p>
        ) : (
          <div className="space-y-3">
            {value.endpoints.map((endpoint, index) => {
              const cardId = `${idPrefix}-endpoint-${endpoint.id}`;
              const prefix = `type_values.endpoints[${index}]`;
              const pagination = endpoint.pagination;
              return (
                <fieldset
                  className="space-y-4 rounded-md border border-slate-200 p-4"
                  key={endpoint.id}
                >
                  <legend className="px-1 text-sm font-semibold">
                    Endpoint {index + 1}
                  </legend>
                  {disabled ? null : (
                    <div className="flex justify-end">
                      <button
                        aria-label={`Remove endpoint ${index + 1}`}
                        className="icn-button-secondary text-red-700"
                        onClick={() =>
                          onChange({
                            ...value,
                            endpoints: value.endpoints.filter(
                              (item) => item.id !== endpoint.id,
                            ),
                          })
                        }
                        type="button"
                      >
                        <Trash2 aria-hidden="true" className="size-4" />
                        Remove endpoint
                      </button>
                    </div>
                  )}
                  <div className="grid gap-4 sm:grid-cols-2">
                    <TextField
                      disabled={disabled}
                      error={error}
                      field={`${prefix}.path`}
                      id={`${cardId}-path`}
                      label="Relative path"
                      mono
                      onChange={(path) => patchEndpoint(endpoint.id, { path })}
                      placeholder="/api/devices?limit=100"
                      required
                      value={endpoint.path}
                    />
                    <TextField
                      disabled={disabled}
                      error={error}
                      field={`${prefix}.file`}
                      id={`${cardId}-file`}
                      label="Output file path"
                      mono
                      onChange={(file) => patchEndpoint(endpoint.id, { file })}
                      placeholder="devices.json"
                      required
                      value={endpoint.file}
                    />
                  </div>
                  <TextField
                    disabled={disabled}
                    error={error}
                    field={`${prefix}.jq`}
                    id={`${cardId}-jq`}
                    label={
                      <>
                        JQ filter{' '}
                        <span className="font-normal text-slate-500">
                          (optional)
                        </span>
                      </>
                    }
                    mono
                    onChange={(jq) => patchEndpoint(endpoint.id, { jq })}
                    placeholder=".results"
                    value={endpoint.jq}
                  />
                  <div className="border-t border-slate-200 pt-3">
                    <label className="inline-flex items-center gap-2 text-sm font-medium text-slate-700">
                      <input
                        checked={Boolean(pagination)}
                        disabled={disabled}
                        onChange={(event) =>
                          patchEndpoint(endpoint.id, {
                            pagination: event.target.checked
                              ? {
                                  queryParam: '',
                                  startFrom: '1',
                                  incrementBy: '1',
                                }
                              : undefined,
                          })
                        }
                        type="checkbox"
                      />
                      Paginate responses
                    </label>
                    <p className="mt-1 text-xs text-slate-500">
                      Fetch successive pages until the filtered result is an
                      empty array.
                    </p>
                    {pagination ? (
                      <PaginationFields
                        disabled={disabled}
                        error={error}
                        fieldPrefix={`${prefix}.pagination`}
                        idPrefix={cardId}
                        onChange={(patch) =>
                          patchEndpoint(endpoint.id, {
                            pagination: { ...pagination, ...patch },
                          })
                        }
                        value={pagination}
                      />
                    ) : null}
                  </div>
                </fieldset>
              );
            })}
          </div>
        )}
      </section>
    </div>
  );
}

function PaginationFields({
  disabled,
  error,
  fieldPrefix,
  idPrefix,
  onChange,
  value,
}: {
  disabled: boolean;
  error?: unknown;
  fieldPrefix: string;
  idPrefix: string;
  onChange: (patch: Partial<RESTPaginationDraft>) => void;
  value: RESTPaginationDraft;
}) {
  const startFromId = `${idPrefix}-start-from`;
  const startFromField = `${fieldPrefix}.start_from`;
  return (
    <div className="mt-3 grid gap-3 sm:grid-cols-3">
      <TextField
        disabled={disabled}
        error={error}
        field={`${fieldPrefix}.query_param`}
        id={`${idPrefix}-query-param`}
        label="Query parameter"
        mono
        onChange={(queryParam) => onChange({ queryParam })}
        placeholder="page"
        required
        value={value.queryParam}
      />
      <label htmlFor={startFromId}>
        <span className="icn-label">Start from</span>
        <select
          {...fieldErrorProps(error, startFromField, startFromId)}
          className="icn-input"
          disabled={disabled}
          id={startFromId}
          onChange={(event) => onChange({ startFrom: event.target.value })}
          value={value.startFrom}
        >
          <option value="0">0</option>
          <option value="1">1</option>
        </select>
        <FieldError error={error} field={startFromField} id={startFromId} />
      </label>
      <TextField
        disabled={disabled}
        error={error}
        field={`${fieldPrefix}.increment_by`}
        id={`${idPrefix}-increment-by`}
        label="Increment by"
        min={1}
        onChange={(incrementBy) => onChange({ incrementBy })}
        required
        step={1}
        type="number"
        value={value.incrementBy}
      />
    </div>
  );
}
