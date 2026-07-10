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
  }

  return 'Something went wrong';
}

export function ApiErrorBanner({
  error,
  onRetry,
}: {
  error: unknown;
  onRetry?: () => void;
}) {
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
