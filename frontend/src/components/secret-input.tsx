import { Eye, EyeOff } from 'lucide-react';
import { useState, type InputHTMLAttributes, type KeyboardEvent } from 'react';

type SecretInputProps = Omit<InputHTMLAttributes<HTMLInputElement>, 'type'> & {
  /** Accessible name of the value, used in the reveal button label. */
  revealLabel?: string;
};

function hasText(value: unknown) {
  return value !== undefined && value !== null && String(value) !== '';
}

/**
 * Password-style input with a hold-to-reveal button. The button appears only
 * while the input contains a value and shows the value only while it is held.
 */
export function SecretInput({
  className = 'icn-input',
  defaultValue,
  disabled,
  onChange,
  revealLabel = 'value',
  value,
  ...props
}: SecretInputProps) {
  const [uncontrolledFilled, setUncontrolledFilled] = useState(() =>
    hasText(defaultValue),
  );
  const [revealed, setRevealed] = useState(false);
  const filled = value !== undefined ? hasText(value) : uncontrolledFilled;
  const visible = revealed && filled && !disabled;

  const hide = () => setRevealed(false);
  const onKeyDown = (event: KeyboardEvent<HTMLButtonElement>) => {
    if (event.key === ' ' || event.key === 'Enter') {
      event.preventDefault();
      setRevealed(true);
    }
  };
  const onKeyUp = (event: KeyboardEvent<HTMLButtonElement>) => {
    if (event.key === ' ' || event.key === 'Enter') hide();
  };

  return (
    <span className="relative block">
      <input
        {...props}
        className={`${className} pr-11`}
        defaultValue={defaultValue}
        disabled={disabled}
        onChange={(event) => {
          setUncontrolledFilled(event.target.value !== '');
          if (!event.target.value) hide();
          onChange?.(event);
        }}
        type={visible ? 'text' : 'password'}
        value={value}
      />
      {filled ? (
        <button
          aria-label={`Hold to reveal ${revealLabel}`}
          aria-pressed={visible}
          className="absolute inset-y-0 right-0 flex w-11 touch-none select-none items-center justify-center text-slate-500 hover:text-slate-800 focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-blue-600 disabled:cursor-not-allowed disabled:opacity-50"
          disabled={disabled}
          onBlur={hide}
          onContextMenu={(event) => event.preventDefault()}
          onKeyDown={onKeyDown}
          onKeyUp={onKeyUp}
          onLostPointerCapture={hide}
          onMouseDown={(event) => event.preventDefault()}
          onPointerCancel={hide}
          onPointerDown={(event) => {
            if (event.button !== 0) return;
            event.currentTarget.setPointerCapture?.(event.pointerId);
            setRevealed(true);
          }}
          onPointerUp={hide}
          title="Hold to reveal"
          type="button"
        >
          {visible ? (
            <EyeOff aria-hidden="true" className="size-4" />
          ) : (
            <Eye aria-hidden="true" className="size-4" />
          )}
        </button>
      ) : null}
    </span>
  );
}
