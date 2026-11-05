import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Save } from 'lucide-react';
import type { FormEvent } from 'react';

import { getApiFieldError } from '../../api/client';
import { ApiErrorBanner } from '../../components/api-error-banner';
import { EntityTabs } from '../../components/entity-tabs';
import { FormErrorBanner, FormFieldError } from '../../components/form-errors';
import { PageContent, Panel } from '../../components/page';
import { PageHeader } from '../../components/page-header';
import { getSettings, settingsPayload, updateSettings } from './api';
import { SecretInput } from '../../components/secret-input';

const settingsQueryKey = ['settings'] as const;

export function LDAPSettingsPage() {
  const queryClient = useQueryClient();
  const settings = useQuery({
    queryKey: settingsQueryKey,
    queryFn: ({ signal }) => getSettings(signal),
  });
  const update = useMutation({
    mutationFn: updateSettings,
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: settingsQueryKey });
    },
  });

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    update.mutate(settingsPayload(new FormData(event.currentTarget)));
  }

  const ldap = settings.data?.ldap;
  const errors = {
    url: getApiFieldError(update.error, 'ldap.url'),
    caCertificate: getApiFieldError(update.error, 'ldap.ca_certificate'),
    bindDN: getApiFieldError(update.error, 'ldap.bind_dn'),
    bindPassword: getApiFieldError(update.error, 'ldap.bind_password'),
    userBaseDN: getApiFieldError(update.error, 'ldap.user.base_dn'),
    userFilter: getApiFieldError(update.error, 'ldap.user.filter'),
    usernameAttribute: getApiFieldError(
      update.error,
      'ldap.user.username_attribute',
    ),
    emailAttribute: getApiFieldError(update.error, 'ldap.user.email_attribute'),
    teamBaseDN: getApiFieldError(update.error, 'ldap.teams.base_dn'),
    teamFilter: getApiFieldError(update.error, 'ldap.teams.filter'),
    nameAttribute: getApiFieldError(update.error, 'ldap.teams.name_attribute'),
    matchRegex: getApiFieldError(update.error, 'ldap.teams.match_regex'),
    regexAppliesTo: getApiFieldError(
      update.error,
      'ldap.teams.regex_applies_to',
    ),
  };

  return (
    <>
      <PageHeader
        description="Manage global application configuration."
        title="Settings"
      />
      <EntityTabs
        label="Global settings"
        tabs={[{ label: 'LDAP', to: '/settings/ldap' }]}
      />
      <PageContent>
        {settings.isPending ? (
          <p className="text-sm text-slate-600" role="status">
            Loading LDAP settings…
          </p>
        ) : settings.error || !ldap ? (
          <ApiErrorBanner
            error={
              settings.error ?? new Error('LDAP settings are unavailable.')
            }
            onRetry={() => void settings.refetch()}
          />
        ) : (
          <form onSubmit={submit}>
            <fieldset className="space-y-6" disabled={update.isPending}>
              {update.error ? <FormErrorBanner error={update.error} /> : null}
              {update.isSuccess ? (
                <p
                  className="rounded-md border border-emerald-200 bg-emerald-50 p-3 text-sm text-emerald-800"
                  role="status"
                >
                  LDAP settings saved.
                </p>
              ) : null}

              <Panel
                description="Authenticate users through LDAP and synchronize their selected groups as teams when they sign in."
                title="LDAP authentication"
              >
                <div className="space-y-4 p-5">
                  <label className="flex items-start gap-3">
                    <input
                      className="mt-1 size-4 rounded border-slate-300 text-blue-600 focus:ring-blue-600"
                      defaultChecked={ldap.enabled}
                      name="enabled"
                      type="checkbox"
                    />
                    <span>
                      <span className="block text-sm font-medium text-slate-800">
                        Enable LDAP authentication
                      </span>
                      <span className="mt-0.5 block text-xs text-slate-500">
                        Disabled LDAP settings are stored but are not validated
                        or used for sign-in.
                      </span>
                    </span>
                  </label>
                  <div className="grid gap-4 sm:grid-cols-2">
                    <label className="block">
                      <span className="icn-label">Server URL</span>
                      <input
                        aria-describedby={
                          errors.url ? 'ldap-url-error' : undefined
                        }
                        aria-invalid={Boolean(errors.url)}
                        className="icn-input"
                        defaultValue={ldap.url}
                        maxLength={2048}
                        name="url"
                        placeholder="ldaps://ldap.example.com:636"
                        type="url"
                      />
                      <FormFieldError
                        id="ldap-url-error"
                        message={errors.url}
                      />
                    </label>
                    <label className="block">
                      <span className="icn-label">Bind DN</span>
                      <input
                        aria-describedby={
                          errors.bindDN ? 'ldap-bind-dn-error' : undefined
                        }
                        aria-invalid={Boolean(errors.bindDN)}
                        className="icn-input"
                        defaultValue={ldap.bind_dn}
                        maxLength={2048}
                        name="bind_dn"
                        placeholder="cn=service,ou=users,dc=example,dc=com"
                      />
                      <FormFieldError
                        id="ldap-bind-dn-error"
                        message={errors.bindDN}
                      />
                    </label>
                  </div>
                  <label className="block">
                    <span className="icn-label">Bind password</span>
                    <SecretInput
                      aria-describedby={
                        errors.bindPassword
                          ? 'ldap-bind-password-error'
                          : undefined
                      }
                      aria-invalid={Boolean(errors.bindPassword)}
                      autoComplete="new-password"
                      className="icn-input"
                      maxLength={4096}
                      name="bind_password"
                      placeholder="Leave blank to keep the current value"
                      revealLabel="bind password"
                    />
                    <FormFieldError
                      id="ldap-bind-password-error"
                      message={errors.bindPassword}
                    />
                  </label>
                  <label className="block">
                    <span className="icn-label">CA certificate</span>
                    <textarea
                      aria-describedby={
                        errors.caCertificate
                          ? 'ldap-ca-certificate-error'
                          : undefined
                      }
                      aria-invalid={Boolean(errors.caCertificate)}
                      className="icn-input min-h-32 font-mono"
                      defaultValue={ldap.ca_certificate}
                      maxLength={65536}
                      name="ca_certificate"
                      placeholder="Optional PEM certificate for an ldaps:// server"
                    />
                    <FormFieldError
                      id="ldap-ca-certificate-error"
                      message={errors.caCertificate}
                    />
                  </label>
                </div>
              </Panel>

              <Panel
                description="Find the LDAP entry used to authenticate each username. Filters are Go templates and must include {{username}}."
                title="Users"
              >
                <div className="grid gap-4 p-5 sm:grid-cols-2">
                  <label className="block sm:col-span-2">
                    <span className="icn-label">Base DN</span>
                    <input
                      aria-describedby={
                        errors.userBaseDN
                          ? 'ldap-user-base-dn-error'
                          : undefined
                      }
                      aria-invalid={Boolean(errors.userBaseDN)}
                      className="icn-input"
                      defaultValue={ldap.user?.base_dn}
                      maxLength={2048}
                      name="user_base_dn"
                      placeholder="ou=people,dc=example,dc=com"
                    />
                    <FormFieldError
                      id="ldap-user-base-dn-error"
                      message={errors.userBaseDN}
                    />
                  </label>
                  <label className="block sm:col-span-2">
                    <span className="icn-label">Filter</span>
                    <textarea
                      aria-describedby={
                        errors.userFilter ? 'ldap-user-filter-error' : undefined
                      }
                      aria-invalid={Boolean(errors.userFilter)}
                      className="icn-input min-h-24 font-mono"
                      defaultValue={ldap.user?.filter}
                      maxLength={4096}
                      name="user_filter"
                      placeholder="(&(objectClass=person)(uid={{username}}))"
                    />
                    <FormFieldError
                      id="ldap-user-filter-error"
                      message={errors.userFilter}
                    />
                  </label>
                  <label className="block">
                    <span className="icn-label">Username attribute</span>
                    <input
                      aria-describedby={
                        errors.usernameAttribute
                          ? 'ldap-username-attribute-error'
                          : undefined
                      }
                      aria-invalid={Boolean(errors.usernameAttribute)}
                      className="icn-input"
                      defaultValue={ldap.user?.username_attribute}
                      maxLength={255}
                      name="username_attribute"
                      placeholder="uid"
                    />
                    <FormFieldError
                      id="ldap-username-attribute-error"
                      message={errors.usernameAttribute}
                    />
                  </label>
                  <label className="block">
                    <span className="icn-label">Email attribute</span>
                    <input
                      aria-describedby={
                        errors.emailAttribute
                          ? 'ldap-email-attribute-error'
                          : undefined
                      }
                      aria-invalid={Boolean(errors.emailAttribute)}
                      className="icn-input"
                      defaultValue={ldap.user?.email_attribute}
                      maxLength={255}
                      name="email_attribute"
                      placeholder="mail"
                    />
                    <FormFieldError
                      id="ldap-email-attribute-error"
                      message={errors.emailAttribute}
                    />
                  </label>
                </div>
              </Panel>

              <Panel
                description="Find group entries after authentication and map selected groups to application teams."
                title="Teams"
              >
                <div className="grid gap-4 p-5 sm:grid-cols-2">
                  <label className="block sm:col-span-2">
                    <span className="icn-label">Base DN</span>
                    <input
                      aria-describedby={
                        errors.teamBaseDN
                          ? 'ldap-team-base-dn-error'
                          : undefined
                      }
                      aria-invalid={Boolean(errors.teamBaseDN)}
                      className="icn-input"
                      defaultValue={ldap.teams?.base_dn}
                      maxLength={2048}
                      name="team_base_dn"
                      placeholder="ou=groups,dc=example,dc=com"
                    />
                    <FormFieldError
                      id="ldap-team-base-dn-error"
                      message={errors.teamBaseDN}
                    />
                  </label>
                  <label className="block sm:col-span-2">
                    <span className="icn-label">Filter</span>
                    <textarea
                      aria-describedby={
                        errors.teamFilter ? 'ldap-team-filter-error' : undefined
                      }
                      aria-invalid={Boolean(errors.teamFilter)}
                      className="icn-input min-h-24 font-mono"
                      defaultValue={ldap.teams?.filter}
                      maxLength={4096}
                      name="team_filter"
                      placeholder="(&(objectClass=groupOfNames)(member={{member_dn}}))"
                    />
                    <FormFieldError
                      id="ldap-team-filter-error"
                      message={errors.teamFilter}
                    />
                    <span className="mt-1.5 block text-xs text-slate-500">
                      Include {'{{username}}'} or {'{{member_dn}}'}; recursive
                      lookup requires {'{{member_dn}}'}.
                    </span>
                  </label>
                  <label className="block">
                    <span className="icn-label">Group name attribute</span>
                    <input
                      aria-describedby={
                        errors.nameAttribute
                          ? 'ldap-team-name-attribute-error'
                          : undefined
                      }
                      aria-invalid={Boolean(errors.nameAttribute)}
                      className="icn-input"
                      defaultValue={ldap.teams?.name_attribute}
                      maxLength={255}
                      name="name_attribute"
                      placeholder="cn"
                    />
                    <FormFieldError
                      id="ldap-team-name-attribute-error"
                      message={errors.nameAttribute}
                    />
                  </label>
                  <label className="flex items-center gap-3 self-end py-2">
                    <input
                      className="size-4 rounded border-slate-300 text-blue-600 focus:ring-blue-600"
                      defaultChecked={ldap.teams?.recursive}
                      name="recursive"
                      type="checkbox"
                    />
                    <span className="text-sm font-medium text-slate-800">
                      Follow parent groups recursively
                    </span>
                  </label>
                  <label className="block">
                    <span className="icn-label">Match regular expression</span>
                    <input
                      aria-describedby={
                        errors.matchRegex ? 'ldap-match-regex-error' : undefined
                      }
                      aria-invalid={Boolean(errors.matchRegex)}
                      className="icn-input font-mono"
                      defaultValue={ldap.teams?.match_regex}
                      maxLength={4096}
                      name="match_regex"
                      placeholder="Leave blank to include all groups"
                    />
                    <FormFieldError
                      id="ldap-match-regex-error"
                      message={errors.matchRegex}
                    />
                  </label>
                  <label className="block">
                    <span className="icn-label">
                      Apply regular expression to
                    </span>
                    <select
                      aria-describedby={
                        errors.regexAppliesTo
                          ? 'ldap-regex-applies-to-error'
                          : undefined
                      }
                      aria-invalid={Boolean(errors.regexAppliesTo)}
                      className="icn-input"
                      defaultValue={
                        ldap.teams?.regex_applies_to || 'external_id'
                      }
                      name="regex_applies_to"
                    >
                      <option value="external_id">
                        Group DN (external ID)
                      </option>
                      <option value="full_name">Group name</option>
                    </select>
                    <FormFieldError
                      id="ldap-regex-applies-to-error"
                      message={errors.regexAppliesTo}
                    />
                  </label>
                </div>
              </Panel>

              <div className="flex justify-end">
                <button className="icn-button-primary" type="submit">
                  <Save aria-hidden="true" className="size-4" />
                  {update.isPending ? 'Saving…' : 'Save settings'}
                </button>
              </div>
            </fieldset>
          </form>
        )}
      </PageContent>
    </>
  );
}
