import { ChevronLeft, ChevronRight } from 'lucide-react';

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
// eslint-disable-next-line react-refresh/only-export-components
export function calendarPosition(anchor: HTMLElement): {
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
