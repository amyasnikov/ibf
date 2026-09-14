import { getApiGeneralErrors, hasApiFieldErrors } from '../api/client';
import { ApiErrorBanner } from './api-error-banner';

export function FormErrorBanner({ error }: { error: unknown }) {
  const hasFieldErrors = hasApiFieldErrors(error);
  if (hasFieldErrors && getApiGeneralErrors(error).length === 0) return null;
  return <ApiErrorBanner error={error} includeFieldErrors={!hasFieldErrors} />;
}

export function FormFieldError({
  id,
  message,
}: {
  id: string;
  message?: string;
}) {
  return message ? (
    <span className="mt-1.5 block text-sm text-red-700" id={id} role="alert">
      {message}
    </span>
  ) : null;
}
