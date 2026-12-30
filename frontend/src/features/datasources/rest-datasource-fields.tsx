import { useId } from 'react';
import { Plus, Trash2 } from 'lucide-react';

import { getApiFieldError } from '../../api/client';
import { FormFieldError } from '../../components/form-errors';
import { RequiredMark } from '../../components/required-mark';
import { SecretInput } from '../../components/secret-input';
import type {
  RESTEndpointDraft,
  RESTHeaderDraft,
  RESTDataSourceDraft,
} from './rest';

function message(error: unknown, field: string) {
  return getApiFieldError(error, field);
}

function FieldError({
  error,
  field,
  id,
}: {
  error: unknown;
  field: string;
  id: string;
}) {
  return <FormFieldError id={`${id}-error`} message={message(error, field)} />;
}

function describedBy(error: unknown, field: string, id: string) {
  return message(error, field) ? `${id}-error` : undefined;
}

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
  const baseUrlId = `${idPrefix}-base-url`;
  const maxParallelId = `${idPrefix}-max-parallel`;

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

  return (
    <div className="space-y-6">
      <fieldset className="grid gap-4 rounded-md border border-slate-200 p-4 sm:grid-cols-[minmax(0,1fr)_11rem]">
        <legend className="px-1 text-sm font-semibold">REST connection</legend>
        <label className="sm:col-span-1" htmlFor={baseUrlId}>
          <span className="icn-label">
            Base URL
            <RequiredMark />
          </span>
          <input
            aria-describedby={describedBy(
              error,
              'type_values.base_url',
              baseUrlId,
            )}
            aria-invalid={Boolean(message(error, 'type_values.base_url'))}
            className="icn-input"
            disabled={disabled}
            id={baseUrlId}
            onChange={(event) =>
              onChange({ ...value, baseUrl: event.target.value })
            }
            placeholder="https://source-of-truth.example.com"
            required
            type="url"
            value={value.baseUrl}
          />
          <FieldError
            error={error}
            field="type_values.base_url"
            id={baseUrlId}
          />
        </label>
        <label htmlFor={maxParallelId}>
          <span className="icn-label">
            Parallel requests
            <RequiredMark />
          </span>
          <input
            aria-describedby={describedBy(
              error,
              'type_values.max_parallel',
              maxParallelId,
            )}
            aria-invalid={Boolean(message(error, 'type_values.max_parallel'))}
            className="icn-input"
            disabled={disabled}
            id={maxParallelId}
            min={1}
            onChange={(event) =>
              onChange({ ...value, maxParallel: event.target.value })
            }
            required
            step={1}
            type="number"
            value={value.maxParallel}
          />
          <FieldError
            error={error}
            field="type_values.max_parallel"
            id={maxParallelId}
          />
        </label>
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
              onClick={() =>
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
                })
              }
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
                  <label htmlFor={`${rowId}-name`}>
                    <span className="icn-label">
                      Name
                      <RequiredMark />
                    </span>
                    <input
                      aria-describedby={describedBy(
                        error,
                        nameField,
                        `${rowId}-name`,
                      )}
                      aria-invalid={Boolean(message(error, nameField))}
                      className="icn-input font-mono"
                      disabled={disabled}
                      id={`${rowId}-name`}
                      onChange={(event) =>
                        patchHeader(header.id, { name: event.target.value })
                      }
                      placeholder="Authorization"
                      required
                      value={header.name}
                    />
                    <FieldError
                      error={error}
                      field={nameField}
                      id={`${rowId}-name`}
                    />
                  </label>
                  <label htmlFor={`${rowId}-value`}>
                    <span className="icn-label">Value</span>
                    {header.secret ? (
                      <SecretInput
                        aria-describedby={describedBy(
                          error,
                          valueField,
                          `${rowId}-value`,
                        )}
                        aria-invalid={Boolean(message(error, valueField))}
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
                        aria-describedby={describedBy(
                          error,
                          valueField,
                          `${rowId}-value`,
                        )}
                        aria-invalid={Boolean(message(error, valueField))}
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
              onClick={() =>
                onChange({
                  ...value,
                  endpoints: [
                    ...value.endpoints,
                    {
                      id: value.nextRowId,
                      path: '',
                      file: '',
                      jq: '',
                    },
                  ],
                  nextRowId: value.nextRowId + 1,
                })
              }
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
                    <label htmlFor={`${cardId}-path`}>
                      <span className="icn-label">
                        Relative path
                        <RequiredMark />
                      </span>
                      <input
                        aria-describedby={describedBy(
                          error,
                          `${prefix}.path`,
                          `${cardId}-path`,
                        )}
                        aria-invalid={Boolean(message(error, `${prefix}.path`))}
                        className="icn-input font-mono"
                        disabled={disabled}
                        id={`${cardId}-path`}
                        onChange={(event) =>
                          patchEndpoint(endpoint.id, {
                            path: event.target.value,
                          })
                        }
                        placeholder="/api/devices?limit=100"
                        required
                        value={endpoint.path}
                      />
                      <FieldError
                        error={error}
                        field={`${prefix}.path`}
                        id={`${cardId}-path`}
                      />
                    </label>
                    <label htmlFor={`${cardId}-file`}>
                      <span className="icn-label">
                        Output file path
                        <RequiredMark />
                      </span>
                      <input
                        aria-describedby={describedBy(
                          error,
                          `${prefix}.file`,
                          `${cardId}-file`,
                        )}
                        aria-invalid={Boolean(message(error, `${prefix}.file`))}
                        className="icn-input font-mono"
                        disabled={disabled}
                        id={`${cardId}-file`}
                        onChange={(event) =>
                          patchEndpoint(endpoint.id, {
                            file: event.target.value,
                          })
                        }
                        placeholder="devices.json"
                        required
                        value={endpoint.file}
                      />
                      <FieldError
                        error={error}
                        field={`${prefix}.file`}
                        id={`${cardId}-file`}
                      />
                    </label>
                  </div>
                  <label htmlFor={`${cardId}-jq`}>
                    <span className="icn-label">
                      JQ filter{' '}
                      <span className="font-normal text-slate-500">
                        (optional)
                      </span>
                    </span>
                    <input
                      aria-describedby={describedBy(
                        error,
                        `${prefix}.jq`,
                        `${cardId}-jq`,
                      )}
                      aria-invalid={Boolean(message(error, `${prefix}.jq`))}
                      className="icn-input font-mono"
                      disabled={disabled}
                      id={`${cardId}-jq`}
                      onChange={(event) =>
                        patchEndpoint(endpoint.id, { jq: event.target.value })
                      }
                      placeholder=".results"
                      value={endpoint.jq}
                    />
                    <FieldError
                      error={error}
                      field={`${prefix}.jq`}
                      id={`${cardId}-jq`}
                    />
                  </label>
                  <div className="border-t border-slate-200 pt-3">
                    <label className="inline-flex items-center gap-2 text-sm font-medium text-slate-700">
                      <input
                        checked={Boolean(endpoint.pagination)}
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
                    {endpoint.pagination ? (
                      <div className="mt-3 grid gap-3 sm:grid-cols-3">
                        <label htmlFor={`${cardId}-query-param`}>
                          <span className="icn-label">
                            Query parameter
                            <RequiredMark />
                          </span>
                          <input
                            aria-describedby={describedBy(
                              error,
                              `${prefix}.pagination.query_param`,
                              `${cardId}-query-param`,
                            )}
                            aria-invalid={Boolean(
                              message(
                                error,
                                `${prefix}.pagination.query_param`,
                              ),
                            )}
                            className="icn-input font-mono"
                            disabled={disabled}
                            id={`${cardId}-query-param`}
                            onChange={(event) =>
                              patchEndpoint(endpoint.id, {
                                pagination: {
                                  ...endpoint.pagination!,
                                  queryParam: event.target.value,
                                },
                              })
                            }
                            placeholder="page"
                            required
                            value={endpoint.pagination.queryParam}
                          />
                          <FieldError
                            error={error}
                            field={`${prefix}.pagination.query_param`}
                            id={`${cardId}-query-param`}
                          />
                        </label>
                        <label htmlFor={`${cardId}-start-from`}>
                          <span className="icn-label">Start from</span>
                          <select
                            aria-describedby={describedBy(
                              error,
                              `${prefix}.pagination.start_from`,
                              `${cardId}-start-from`,
                            )}
                            aria-invalid={Boolean(
                              message(error, `${prefix}.pagination.start_from`),
                            )}
                            className="icn-input"
                            disabled={disabled}
                            id={`${cardId}-start-from`}
                            onChange={(event) =>
                              patchEndpoint(endpoint.id, {
                                pagination: {
                                  ...endpoint.pagination!,
                                  startFrom: event.target.value,
                                },
                              })
                            }
                            value={endpoint.pagination.startFrom}
                          >
                            <option value="0">0</option>
                            <option value="1">1</option>
                          </select>
                          <FieldError
                            error={error}
                            field={`${prefix}.pagination.start_from`}
                            id={`${cardId}-start-from`}
                          />
                        </label>
                        <label htmlFor={`${cardId}-increment-by`}>
                          <span className="icn-label">
                            Increment by
                            <RequiredMark />
                          </span>
                          <input
                            aria-describedby={describedBy(
                              error,
                              `${prefix}.pagination.increment_by`,
                              `${cardId}-increment-by`,
                            )}
                            aria-invalid={Boolean(
                              message(
                                error,
                                `${prefix}.pagination.increment_by`,
                              ),
                            )}
                            className="icn-input"
                            disabled={disabled}
                            id={`${cardId}-increment-by`}
                            min={1}
                            onChange={(event) =>
                              patchEndpoint(endpoint.id, {
                                pagination: {
                                  ...endpoint.pagination!,
                                  incrementBy: event.target.value,
                                },
                              })
                            }
                            required
                            step={1}
                            type="number"
                            value={endpoint.pagination.incrementBy}
                          />
                          <FieldError
                            error={error}
                            field={`${prefix}.pagination.increment_by`}
                            id={`${cardId}-increment-by`}
                          />
                        </label>
                      </div>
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
