import { expect, it } from 'vitest';

import { settingsPayload } from './api';

it('keeps an existing bind password when the password field is blank', () => {
  const form = new FormData();
  form.set('enabled', 'on');
  form.set('url', 'ldaps://ldap.example.com:636');
  form.set('bind_password', '');
  form.set('regex_applies_to', 'external_id');

  const payload = settingsPayload(form);

  expect(payload.ldap?.enabled).toBe(true);
  expect(payload.ldap).not.toHaveProperty('bind_password');
  expect(payload.ldap?.teams?.regex_applies_to).toBe('external_id');
});
