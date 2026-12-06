# Providing infrastructure

1. Create or select the owning team and an infra. The infra selects the IaC executable and type.
2. Add team data sources and files as needed. For Git sources, schedule sync and poll its job.
3. Register provider types in the infra. Creation and version changes automatically start schema synchronization.
   Use `providertypes.get` to find `locked_by_job.id` and poll it with `jobs.get`. Read the provider type again to
   get its schema after the job completes. If the lock has already cleared, inspect recent schema-sync jobs using
   `jobs.list`.
4. Optionally set provider-type `default_values` with `providertypes.update` after schema synchronization. Defaults
   are validated against the synced schema. Create providers with only their explicit overrides and block templates.
   Templates may reference data files for IaC and validation.
5. Create a scope within the infra. Set its default provider and optionally grant it to a consumer team.
6. Create owner-managed blocks where appropriate, calculate a diff, and review the resulting job. Execute
   `scopes.applyplanned` only after the user explicitly approves applying that exact plan; it can change or destroy
   real infrastructure.

Use delete-preview operations before destructive deletes. They report relationships that block deletion. Service
authorization still applies to every operation; preparing objects does not bypass team ownership rules.

Set a provider type's `name` and `link` at creation. `providertypes.update` accepts `version`, `secret_overrides`,
and `default_values`; creation does not accept defaults. Changing only overrides or defaults takes effect immediately
without schema synchronization. Extra keys are ignored, and a PATCH with no effective changes returns a validation
error. Use `providertypes.schemasync` for an explicit refresh or retry. If it returns a `409 entity_locked` error,
poll `extra.job_id` with `jobs.get`.

Provider configuration is a shallow merge of type defaults followed by explicit provider `values`; local objects
replace default objects. Omitted secrets are preserved on update, while explicit `null` clears a local secret and
allows fallback to an inherited default. `providers.get` returns redacted `effective_values` and exception-only
`value_meta`: inherited values have `source: "provider_type"`, and defined secrets have `secret: true`. Secret values
are never returned. `providertypes.get` similarly returns redacted `default_values` and `default_value_meta`.

Read [form fields](ibf://docs/form-fields) and [block validation](ibf://docs/block-validation) before defining a
template. See [naming rules](ibf://docs/naming) and [permissions](ibf://docs/permissions) for setup requirements.
