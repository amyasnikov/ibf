import { useEffect, useId, useRef, useState } from 'react';
import { CalendarDays } from 'lucide-react';

import {
  calendarPosition,
  formatDateValue,
  MonthCalendar,
  parseDateValue,
} from '../../components/calendar';

export function ExpiryPicker() {
  const [value, setValue] = useState('');
  const [position, setPosition] = useState<{ top: number; left: number }>();
  const [month, setMonth] = useState(() => {
    const date = new Date();
    date.setDate(1);
    return date;
  });
  const root = useRef<HTMLDivElement>(null);
  const input = useRef<HTMLInputElement>(null);
  const button = useRef<HTMLButtonElement>(null);
  const id = useId();
  const selected = parseDateValue(value);
  const expiry = selected && new Date(selected);
  expiry?.setDate(expiry.getDate() + 1);

  useEffect(() => {
    if (!position) return;
    function dismiss(event: PointerEvent) {
      if (!root.current?.contains(event.target as Node)) setPosition(undefined);
    }
    document.addEventListener('pointerdown', dismiss);
    return () => document.removeEventListener('pointerdown', dismiss);
  }, [position]);

  function choose(date?: Date) {
    setValue(date ? formatDateValue(date) : '');
    input.current?.setCustomValidity('');
    setPosition(undefined);
    input.current?.focus();
  }

  return (
    <div
      ref={root}
      lang="en"
      onBlur={(event) => {
        if (!event.currentTarget.contains(event.relatedTarget))
          setPosition(undefined);
      }}
      onKeyDown={(event) => {
        if (event.key === 'Escape' && position) {
          event.preventDefault();
          event.stopPropagation();
          setPosition(undefined);
          button.current?.focus();
        }
      }}
    >
      <label className="icn-label" htmlFor={id}>
        Expires at
      </label>
      <div className="relative">
        <input
          ref={input}
          id={id}
          type="text"
          className="icn-input pr-11"
          value={value}
          placeholder="Never expires"
          aria-describedby={`${id}-help token-expiry-error`}
          autoComplete="off"
          onChange={(event) => {
            const text = event.target.value;
            const date = parseDateValue(text);
            setValue(text);
            event.target.setCustomValidity(
              text && !date ? 'Enter a valid date as YYYY-MM-DD.' : '',
            );
            if (date) {
              date.setDate(1);
              setMonth(date);
            }
          }}
        />
        <button
          ref={button}
          type="button"
          className="absolute right-1 top-1 rounded-md p-2 text-slate-600 hover:bg-slate-100 focus-visible:outline-2 focus-visible:outline-blue-600"
          aria-label="Choose expiration date"
          aria-expanded={!!position}
          aria-controls={`${id}-calendar`}
          onClick={() => {
            if (position) {
              setPosition(undefined);
              return;
            }
            setPosition(calendarPosition(input.current!));
          }}
        >
          <CalendarDays aria-hidden="true" className="size-4" />
        </button>
      </div>
      <p id={`${id}-help`} className="mt-1 text-xs text-slate-500">
        YYYY-MM-DD. Leave blank for no expiration.
      </p>
      <input
        type="hidden"
        name="expires_at"
        value={expiry?.toISOString() ?? ''}
      />
      {position ? (
        <div
          id={`${id}-calendar`}
          className="fixed z-20 w-72 rounded-md border border-slate-200 bg-white p-3 shadow-lg"
          style={position}
          role="group"
          aria-label="Expiration date"
        >
          <MonthCalendar
            month={month}
            onMonthChange={setMonth}
            onSelect={choose}
            selected={selected}
          />

          <button
            type="button"
            className="icn-button-secondary mt-3 w-full"
            onClick={() => choose()}
          >
            Never expires
          </button>
        </div>
      ) : null}
    </div>
  );
}
