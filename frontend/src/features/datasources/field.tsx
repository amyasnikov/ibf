import type { InputHTMLAttributes, ReactNode } from 'react';

import { getApiFieldError } from '../../api/client';
import { FormFieldError } from '../../components/form-errors';
import { RequiredMark } from '../../components/required-mark';

// eslint-disable-next-line react-refresh/only-export-components
export function fieldErrorProps(error: unknown, field: string, id: string) {
  const message = getApiFieldError(error, field);
  return {
    'aria-describedby': message ? `${id}-error` : undefined,
    'aria-invalid': message ? true : undefined,
  };
}

export function FieldError({
  error,
  field,
  id,
}: {
  error?: unknown;
  field: string;
  id: string;
}) {
  return (
    <FormFieldError
      id={`${id}-error`}
      message={getApiFieldError(error, field)}
    />
  );
}

type TextFieldProps = Omit<
  InputHTMLAttributes<HTMLInputElement>,
  'aria-describedby' | 'aria-invalid' | 'className' | 'id' | 'onChange'
> & {
  id: string;
  label: ReactNode;
  error?: unknown;
  field: string;
  onChange?: (value: string) => void;
  mono?: boolean;
};

export function TextField({
  id,
  label,
  error,
  field,
  onChange,
  mono = false,
  required,
  ...props
}: TextFieldProps) {
  return (
    <label htmlFor={id}>
      <span className="icn-label">
        {label}
        {required ? <RequiredMark /> : null}
      </span>
      <input
        {...props}
        {...fieldErrorProps(error, field, id)}
        className={mono ? 'icn-input font-mono' : 'icn-input'}
        id={id}
        onChange={
          onChange ? (event) => onChange(event.target.value) : undefined
        }
        required={required}
      />
      <FieldError error={error} field={field} id={id} />
    </label>
  );
}
