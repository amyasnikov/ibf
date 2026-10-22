import { useEffect, useId, useRef, useState } from 'react';
import { CalendarDays } from 'lucide-react';

import {
  calendarPosition,
  formatDateValue,
  MonthCalendar,
  parseDateValue,
} from '../../components/calendar';
import { parseDateTimeText } from './filters';

function displayText(value: string): string {
  return value.replace('T', ' ');
}

function firstOfMonth(value: string): Date {
  const date = parseDateValue(value.slice(0, 10)) ?? new Date();
  return new Date(date.getFullYear(), date.getMonth(), 1);
}

// A browser-locale-independent date and time field. The value is a local
// `YYYY-MM-DDTHH:mm` string, or empty when unset.
export function DateTimeField({
  label,
  value,
  onChange,
  defaultTime,
}: {
  label: string;
  value: string;
  onChange: (value: string) => void;
  // Time used when only a date is entered or picked, as HH:mm.
  defaultTime: string;
}) {
  const [text, setText] = useState(displayText(value));
  const [position, setPosition] = useState<{ top: number; left: number }>();
  const [month, setMonth] = useState(() => firstOfMonth(value));
  const root = useRef<HTMLDivElement>(null);
  const input = useRef<HTMLInputElement>(null);
  const button = useRef<HTMLButtonElement>(null);
  const id = useId();
  const selected = value ? parseDateValue(value.slice(0, 10)) : undefined;

  useEffect(() => {
    if (!position) return;
    function dismiss(event: PointerEvent) {
      if (!root.current?.contains(event.target as Node)) setPosition(undefined);
    }
    document.addEventListener('pointerdown', dismiss);
    return () => document.removeEventListener('pointerdown', dismiss);
  }, [position]);

  function commit(next: string) {
    setText(displayText(next));
    onChange(next);
    input.current?.setCustomValidity('');
    setPosition(undefined);
    input.current?.focus();
  }

  function choose(date: Date) {
    const time = value.slice(11) || defaultTime;
    commit(`${formatDateValue(date)}T${time}`);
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
      <label className="block text-sm font-medium" htmlFor={id}>
        {label}
      </label>
      <div className="relative mt-1">
        <input
          ref={input}
          id={id}
          type="text"
          className="icn-input w-full pr-11"
          value={text}
          placeholder="YYYY-MM-DD HH:mm"
          aria-describedby={`${id}-help`}
          autoComplete="off"
          onChange={(event) => {
            const next = event.target.value;
            const parsed = parseDateTimeText(next, defaultTime);
            setText(next);
            event.target.setCustomValidity(
              next.trim() && !parsed
                ? 'Enter a valid date as YYYY-MM-DD or YYYY-MM-DD HH:mm.'
                : '',
            );
            if (!next.trim()) onChange('');
            if (parsed) {
              onChange(parsed);
              setMonth(firstOfMonth(parsed));
            }
          }}
        />
        <button
          ref={button}
          type="button"
          className="absolute right-1 top-1 rounded-md p-2 text-slate-600 hover:bg-slate-100 focus-visible:outline-2 focus-visible:outline-blue-600"
          aria-label={`Choose ${label.toLowerCase()} date`}
          aria-expanded={!!position}
          aria-controls={`${id}-calendar`}
          onClick={() =>
            setPosition(position ? undefined : calendarPosition(input.current!))
          }
        >
          <CalendarDays aria-hidden="true" className="size-4" />
        </button>
      </div>
      <p className="mt-1 text-xs text-slate-500" id={`${id}-help`}>
        Local time, 24-hour. A date alone means {defaultTime}.
      </p>
      {position ? (
        <div
          id={`${id}-calendar`}
          className="fixed z-20 w-72 rounded-md border border-slate-200 bg-white p-3 shadow-lg"
          style={position}
          role="group"
          aria-label={label}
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
            onClick={() => commit('')}
          >
            Clear
          </button>
        </div>
      ) : null}
    </div>
  );
}
