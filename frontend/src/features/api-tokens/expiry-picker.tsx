import { useState } from 'react';

import {
  CalendarField,
  formatDateValue,
  parseDateValue,
} from '../../components/calendar';

export function ExpiryPicker() {
  const [value, setValue] = useState('');
  const expiry = parseDateValue(value);
  expiry?.setDate(expiry.getDate() + 1);

  return (
    <CalendarField
      calendarLabel="Expiration date"
      clearLabel="Never expires"
      describedBy="token-expiry-error"
      help="YYYY-MM-DD. Leave blank for no expiration."
      invalidMessage="Enter a valid date as YYYY-MM-DD."
      label="Expires at"
      onPick={(date) => setValue(date ? formatDateValue(date) : '')}
      onTextChange={setValue}
      parse={parseDateValue}
      placeholder="Never expires"
      text={value}
    >
      <input
        type="hidden"
        name="expires_at"
        value={expiry?.toISOString() ?? ''}
      />
    </CalendarField>
  );
}
