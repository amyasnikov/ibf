import { useEffect, useId, useRef, useState, type ReactNode } from 'react';
import { CalendarDays, ChevronLeft, ChevronRight } from 'lucide-react';

// Calendars are always English, independent of the browser locale.
const dayLabel = new Intl.DateTimeFormat('en-US', {
  year: 'numeric',
  month: 'long',
  day: 'numeric',
});
const monthLabel = new Intl.DateTimeFormat('en-US', {
  year: 'numeric',
  month: 'long',
});
const weekdays = ['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat'];
const POPOVER_HEIGHT = 330;
const POPOVER_WIDTH = 296;

function pad(value: number, length = 2): string {
  return String(value).padStart(length, '0');
}

// Formats a local date as YYYY-MM-DD.
// eslint-disable-next-line react-refresh/only-export-components
export function formatDateValue(date: Date): string {
  return `${pad(date.getFullYear(), 4)}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`;
}

// Parses YYYY-MM-DD as a local date, rejecting impossible days.
// eslint-disable-next-line react-refresh/only-export-components
export function parseDateValue(value: string): Date | undefined {
  if (!/^\d{4}-\d{2}-\d{2}$/.test(value)) return undefined;
  const date = new Date(`${value}T00:00:00`);
  return !Number.isNaN(date.valueOf()) &&
    date.getFullYear() > 0 &&
    formatDateValue(date) === value
    ? date
    : undefined;
}

// Places a fixed popover below the anchor, or above it near the viewport bottom.
function calendarPosition(anchor: HTMLElement): {
  top: number;
  left: number;
} {
  const bounds = anchor.getBoundingClientRect();
  return {
    top:
      bounds.bottom + POPOVER_HEIGHT > window.innerHeight
        ? Math.max(8, bounds.top - POPOVER_HEIGHT)
        : bounds.bottom + 4,
    left: Math.max(8, Math.min(bounds.left, window.innerWidth - POPOVER_WIDTH)),
  };
}

export function MonthCalendar({
  month,
  onMonthChange,
  selected,
  onSelect,
}: {
  month: Date;
  onMonthChange: (month: Date) => void;
  selected?: Date;
  onSelect: (date: Date) => void;
}) {
  const days = new Date(month.getFullYear(), month.getMonth() + 1, 0).getDate();
  return (
    <>
      <div className="mb-3 flex items-center justify-between gap-2">
        <button
          type="button"
          className="icn-button-secondary"
          aria-label="Previous month"
          onClick={() =>
            onMonthChange(
              new Date(month.getFullYear(), month.getMonth() - 1, 1),
            )
          }
        >
          <ChevronLeft aria-hidden="true" className="size-4" />
        </button>
        <span className="text-sm font-semibold" aria-live="polite">
          {monthLabel.format(month)}
        </span>
        <button
          type="button"
          className="icn-button-secondary"
          aria-label="Next month"
          onClick={() =>
            onMonthChange(
              new Date(month.getFullYear(), month.getMonth() + 1, 1),
            )
          }
        >
          <ChevronRight aria-hidden="true" className="size-4" />
        </button>
      </div>
      <div className="grid grid-cols-7 gap-1 text-center text-sm">
        {weekdays.map((day) => (
          <span className="py-1 text-xs text-slate-500" key={day}>
            {day}
          </span>
        ))}
        {Array.from({ length: month.getDay() }, (_, index) => (
          <span key={`blank-${index}`} />
        ))}
        {Array.from({ length: days }, (_, index) => {
          const date = new Date(
            month.getFullYear(),
            month.getMonth(),
            index + 1,
          );
          const active =
            selected && date.toDateString() === selected.toDateString();
          return (
            <button
              key={index}
              type="button"
              aria-label={dayLabel.format(date)}
              aria-pressed={active}
              className={`rounded-md py-1.5 focus-visible:outline-2 focus-visible:outline-blue-600 ${active ? 'bg-blue-600 text-white' : 'hover:bg-slate-100'}`}
              onClick={() => onSelect(date)}
            >
              {index + 1}
            </button>
          );
        })}
      </div>
    </>
  );
}

function firstOfMonth(date = new Date()): Date {
  return new Date(date.getFullYear(), date.getMonth(), 1);
}

// A browser-locale-independent text field with a calendar popover. The caller
// owns the text and turns picked dates into text.
export function CalendarField({
  label,
  labelClassName = 'icn-label',
  calendarLabel,
  text,
  onTextChange,
  parse,
  invalidMessage,
  onPick,
  clearLabel,
  placeholder,
  help,
  describedBy,
  children,
}: {
  label: string;
  labelClassName?: string;
  // Names the chosen date for the calendar button and popover.
  calendarLabel: string;
  text: string;
  onTextChange: (text: string) => void;
  // The date the text denotes, or undefined when it is not valid.
  parse: (text: string) => Date | undefined;
  invalidMessage: string;
  // Receives the picked date, or undefined from the clear button.
  onPick: (date: Date | undefined) => void;
  clearLabel: string;
  placeholder: string;
  help: ReactNode;
  // Extra element IDs describing the input.
  describedBy?: string;
  children?: ReactNode;
}) {
  const [position, setPosition] = useState<{ top: number; left: number }>();
  const [month, setMonth] = useState(() => firstOfMonth(parse(text)));
  const root = useRef<HTMLDivElement>(null);
  const input = useRef<HTMLInputElement>(null);
  const button = useRef<HTMLButtonElement>(null);
  const id = useId();

  useEffect(() => {
    if (!position) return;
    function dismiss(event: PointerEvent) {
      if (!root.current?.contains(event.target as Node)) setPosition(undefined);
    }
    document.addEventListener('pointerdown', dismiss);
    return () => document.removeEventListener('pointerdown', dismiss);
  }, [position]);

  function pick(date?: Date) {
    onPick(date);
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
      <label className={labelClassName} htmlFor={id}>
        {label}
      </label>
      <div className="relative">
        <input
          ref={input}
          id={id}
          type="text"
          className="icn-input pr-11"
          value={text}
          placeholder={placeholder}
          aria-describedby={[`${id}-help`, describedBy]
            .filter(Boolean)
            .join(' ')}
          autoComplete="off"
          onChange={(event) => {
            const next = event.target.value;
            const date = parse(next);
            event.target.setCustomValidity(
              next.trim() && !date ? invalidMessage : '',
            );
            if (date) setMonth(firstOfMonth(date));
            onTextChange(next);
          }}
        />
        <button
          ref={button}
          type="button"
          className="absolute right-1 top-1 rounded-md p-2 text-slate-600 hover:bg-slate-100 focus-visible:outline-2 focus-visible:outline-blue-600"
          aria-label={`Choose ${calendarLabel.toLowerCase()}`}
          aria-expanded={!!position}
          aria-controls={`${id}-calendar`}
          onClick={() =>
            setPosition(position ? undefined : calendarPosition(input.current!))
          }
        >
          <CalendarDays aria-hidden="true" className="size-4" />
        </button>
      </div>
      <p id={`${id}-help`} className="mt-1 text-xs text-slate-500">
        {help}
      </p>
      {children}
      {position ? (
        <div
          id={`${id}-calendar`}
          className="fixed z-20 w-72 rounded-md border border-slate-200 bg-white p-3 shadow-lg"
          style={position}
          role="group"
          aria-label={calendarLabel}
        >
          <MonthCalendar
            month={month}
            onMonthChange={setMonth}
            onSelect={pick}
            selected={parse(text)}
          />
          <button
            type="button"
            className="icn-button-secondary mt-3 w-full"
            onClick={() => pick()}
          >
            {clearLabel}
          </button>
        </div>
      ) : null}
    </div>
  );
}
