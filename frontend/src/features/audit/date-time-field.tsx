import { useState } from 'react';

import {
  CalendarField,
  formatDateValue,
  parseDateValue,
} from '../../components/calendar';
import { parseDateTimeText } from './filters';

function displayText(value: string): string {
  return value.replace('T', ' ');
}

// A date and time field. The value is a local `YYYY-MM-DDTHH:mm` string, or
// empty when unset.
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

  function commit(next: string) {
    setText(displayText(next));
    onChange(next);
  }

  return (
    <CalendarField
      calendarLabel={`${label} date`}
      clearLabel="Clear"
      help={`Local time, 24-hour. A date alone means ${defaultTime}.`}
      invalidMessage="Enter a valid date as YYYY-MM-DD or YYYY-MM-DD HH:mm."
      label={label}
      labelClassName="mb-1 block text-sm font-medium"
      onPick={(date) =>
        commit(
          date
            ? `${formatDateValue(date)}T${value.slice(11) || defaultTime}`
            : '',
        )
      }
      onTextChange={(next) => {
        setText(next);
        const parsed = parseDateTimeText(next, defaultTime);
        if (!next.trim()) onChange('');
        if (parsed) onChange(parsed);
      }}
      parse={(next) => {
        const parsed = parseDateTimeText(next, defaultTime);
        return parsed ? parseDateValue(parsed.slice(0, 10)) : undefined;
      }}
      placeholder="YYYY-MM-DD HH:mm"
      text={text}
    />
  );
}
