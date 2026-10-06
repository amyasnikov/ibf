import { apiRequest, patchJson } from '../../api/client';
import type { components } from '../../api/schema';

export type SettingsResponse =
  components['schemas']['api_rest.SettingsResponse'];
export type SettingsUpdate =
  components['schemas']['github_com_amyasnikov_infrabuf_internal_service_settings.SettingsUpdateRequest'];

export function settingsPayload(form: FormData): SettingsUpdate {
  const value = (name: string) => String(form.get(name) ?? '');
  const bindPassword = value('bind_password');

  return {
    ldap: {
      enabled: form.has('enabled'),
      url: value('url'),
      ca_certificate: value('ca_certificate'),
      bind_dn: value('bind_dn'),
      ...(bindPassword ? { bind_password: bindPassword } : {}),
      user: {
        base_dn: value('user_base_dn'),
        filter: value('user_filter'),
        username_attribute: value('username_attribute'),
        email_attribute: value('email_attribute'),
      },
      teams: {
        base_dn: value('team_base_dn'),
        filter: value('team_filter'),
        name_attribute: value('name_attribute'),
        match_regex: value('match_regex'),
        regex_applies_to: value('regex_applies_to'),
        recursive: form.has('recursive'),
      },
    },
  };
}

export function getSettings(signal?: AbortSignal): Promise<SettingsResponse> {
  return apiRequest('/settings', { signal });
}

export function updateSettings(
  body: SettingsUpdate,
): Promise<components['schemas']['api_rest.MessageResponse']> {
  return patchJson('/settings', body);
}
