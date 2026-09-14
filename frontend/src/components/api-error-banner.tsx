import { AlertCircle, RotateCcw } from 'lucide-react';

import { ApiRequestError, getApiErrorMessage } from '../api/client';

function errorTitle(error: unknown): string {
  if (error instanceof ApiRequestError) {
    if (error.status === 0) {
      return 'API unavailable';
    }
    if (error.category === 'authorization') {
      return 'Action not permitted';
    }
    if (error.category === 'validation') {
      return 'Please correct the highlighted details';
    }
    if (error.category === 'entity_locked') {
      return 'Resource is temporarily locked';
    }
    if (error.category === 'deletion_blocked') {
      return 'Deletion is blocked';
    }
  }

  return 'Something went wrong';
}

type ValidationExtra = {
  field_errors?: {
    field_name?: string;
    error_message?: string;
    schema_errors?: { path?: string; message?: string }[];
  }[];
  general_errors?: string[];
  reason?: string;
  expires_at?: string;
};

function errorDetails(error: unknown, includeFieldErrors: boolean) {
  if (!(error instanceof ApiRequestError) || !error.extra) return [];
  const extra = error.extra as ValidationExtra;
  const details = [...(extra.general_errors ?? [])];
  if (includeFieldErrors) {
    for (const field of extra.field_errors ?? []) {
      const label = field.field_name || 'Field';
      details.push(`${label}: ${field.error_message || 'invalid value'}`);
      for (const schemaError of field.schema_errors ?? []) {
        details.push(
          `${label}${schemaError.path ? ` ${schemaError.path}` : ''}: ${schemaError.message || 'invalid value'}`,
        );
      }
    }
  }
  if (error.category === 'entity_locked' && extra.reason) {
    details.push(
      `Locked for ${extra.reason.replaceAll('_', ' ')}${
        extra.expires_at
          ? ` until ${new Date(extra.expires_at).toLocaleString()}`
          : ''
      }`,
    );
  }
  return details;
}

export function ApiErrorBanner({
  error,
  onRetry,
  includeFieldErrors = true,
}: {
  error: unknown;
  onRetry?: () => void;
  includeFieldErrors?: boolean;
}) {
  const details = errorDetails(error, includeFieldErrors);

  return (
    <div
      className="flex items-start gap-3 rounded-md border border-red-200 bg-red-50 p-4 text-red-950"
      role="alert"
    >
      <AlertCircle
        aria-hidden="true"
        className="mt-0.5 size-5 shrink-0 text-red-600"
      />
      <div className="min-w-0 flex-1">
        <p className="text-sm font-semibold">{errorTitle(error)}</p>
        <p className="mt-1 text-sm text-red-800">{getApiErrorMessage(error)}</p>
        {details.length > 0 ? (
          <ul className="mt-2 list-disc space-y-1 pl-5 text-sm text-red-800">
            {details.map((detail, index) => (
              <li key={`${detail}-${index}`}>{detail}</li>
            ))}
          </ul>
        ) : null}
      </div>
      {onRetry ? (
        <button
          className="inline-flex shrink-0 items-center gap-1.5 rounded-md border border-red-300 bg-white px-2.5 py-1.5 text-sm font-medium text-red-800 shadow-sm transition hover:bg-red-100 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-red-700"
          onClick={onRetry}
          type="button"
        >
          <RotateCcw aria-hidden="true" className="size-4" />
          Retry
        </button>
      ) : null}
    </div>
  );
}
