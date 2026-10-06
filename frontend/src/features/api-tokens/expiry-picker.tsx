import { useEffect, useId, useRef, useState } from 'react';
import { CalendarDays, ChevronLeft, ChevronRight } from 'lucide-react';

const dateLabel = new Intl.DateTimeFormat('en-US', {
  year: 'numeric',
  month: 'long',
  day: 'numeric',
});
const monthLabel = new Intl.DateTimeFormat('en-US', {
  year: 'numeric',
  month: 'long',
});

function parseDate(value: string): Date | undefined {
  if (!/^\d{4}-\d{2}-\d{2}$/.test(value)) return undefined;
  const date = new Date(`${value}T00:00:00`);
  return !Number.isNaN(date.valueOf()) &&
    date.getFullYear() > 0 &&
    `${String(date.getFullYear()).padStart(4, '0')}-${String(date.getMonth() + 1).padStart(2, '0')}-${String(date.getDate()).padStart(2, '0')}` ===
      value
    ? date
    : undefined;
}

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
  const selected = parseDate(value);
  const expiry = selected && new Date(selected);
  expiry?.setDate(expiry.getDate() + 1);
  const days = new Date(month.getFullYear(), month.getMonth() + 1, 0).getDate();

  useEffect(() => {
    if (!position) return;
    function dismiss(event: PointerEvent) {
      if (!root.current?.contains(event.target as Node)) setPosition(undefined);
    }
    document.addEventListener('pointerdown', dismiss);
    return () => document.removeEventListener('pointerdown', dismiss);
  }, [position]);

  function choose(date?: Date) {
    setValue(
      date
        ? `${String(date.getFullYear()).padStart(4, '0')}-${String(date.getMonth() + 1).padStart(2, '0')}-${String(date.getDate()).padStart(2, '0')}`
        : '',
    );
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
            const date = parseDate(text);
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
            const bounds = input.current!.getBoundingClientRect();
            setPosition({
              top:
                bounds.bottom + 330 > window.innerHeight
                  ? Math.max(8, bounds.top - 330)
                  : bounds.bottom + 4,
              left: Math.max(8, Math.min(bounds.left, window.innerWidth - 296)),
            });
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
          <div className="mb-3 flex items-center justify-between gap-2">
            <button
              type="button"
              className="icn-button-secondary"
              aria-label="Previous month"
              onClick={() =>
                setMonth(new Date(month.getFullYear(), month.getMonth() - 1, 1))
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
                setMonth(new Date(month.getFullYear(), month.getMonth() + 1, 1))
              }
            >
              <ChevronRight aria-hidden="true" className="size-4" />
            </button>
          </div>
          <div className="grid grid-cols-7 gap-1 text-center text-sm">
            {['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat'].map((day) => (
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
                  aria-label={dateLabel.format(date)}
                  aria-pressed={active}
                  className={`rounded-md py-1.5 focus-visible:outline-2 focus-visible:outline-blue-600 ${active ? 'bg-blue-600 text-white' : 'hover:bg-slate-100'}`}
                  onClick={() => choose(date)}
                >
                  {index + 1}
                </button>
              );
            })}
          </div>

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
