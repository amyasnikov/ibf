# Providers and provider types

A **provider type** identifies an IaC provider plugin, its source and version, and its synchronized configuration
schema. A **provider** is a named, configured instance of that type. Both belong to an infrastructure. One type can
have multiple providers, such as configurations for different accounts, regions, or appliances.

## Create and synchronize a provider type

Set the type's `name`, `link`, and `version` at creation; `name` and `link` cannot be patched later. Creation and real
version changes automatically start schema synchronization. Use `providertypes.get` to find `locked_by_job.id` and
poll it with `jobs.get`. Read the type again after the job completes to obtain its schema. If the lock has already
cleared, inspect recent schema-sync jobs with `jobs.list`.

`providertypes.update` accepts `version`, `secret_overrides`, and `default_values`. Creation does not accept defaults.
Changing only secret overrides or defaults takes effect immediately without schema synchronization. A PATCH with no
effective changes returns a validation error. Use `providertypes.schemasync` for an explicit refresh or retry. If it
returns `409 entity_locked`, poll `extra.job_id` with `jobs.get`.

## Values and defaults

Provider-type `default_values` contain shared configuration and require a usable synchronized schema. Defaults are
validated as partial configuration. Top-level required fields are checked on each provider's effective configuration.
Create providers with `provider_type`, a name, and a `values` object containing only explicit local configuration.
Provider updates patch `values` and the optional `managed_by_sync` marker. `values` of a provider managed by sync
change only in a request that also sets `managed_by_sync` to false.

Effective provider configuration is a **shallow** merge of type defaults followed by local values. Every supplied local
value wins, including `null`, false, zero, empty strings, and empty containers. A local object or array replaces the
default at that top-level key instead of merging recursively. Defaults can satisfy required schema fields.

`providertypes.get` returns secret-redacted `default_values` and `default_value_meta`. `providers.get` returns the
secret-redacted merged configuration as `effective_values`, together with `value_meta`; it does not return a separate
local values object. Secret values are never returned.

## Secrets and response metadata

The synchronized schema marks sensitive values as secrets. `secret_overrides` can mark additional values using
non-root JSON Pointers; `*` traverses one collection level. An empty override list clears all overrides.

On both provider-type default updates and provider value updates, omitted secrets are preserved, supplied secrets are
replaced, and explicit `null` clears the secret at that level. Clearing a local provider secret exposes an inherited
default again when one exists. Clearing a type default removes it for providers without a local override.

Metadata is exception-only and uses JSON Pointer paths, including escaped path segments and array indices:

- Ordinary local values and undefined secrets have no metadata entry.
- An inherited non-secret value has `{"source":"provider_type"}`. Ordinary children of an inherited top-level object
  share that origin without duplicate entries.
- A defined local secret has `{"secret":true}`; local is the implicit source.
- A defined inherited secret has `{"secret":true,"source":"provider_type"}`. A wholly secret inherited value needs
  only this secret entry, not a duplicate top-level source entry.
- `default_value_meta` contains only defined secret entries and never `source`, because all its values are defaults.

Presence of secret metadata means the secret is defined. Nested objects, arrays, dynamic properties, and
wildcard overrides use the same path conventions.

## Sync providers from a data file

Providers for a particular infra can be synced from a data source. Each provider type selects its own data file
(it must be JSON array of objects) to sync provider instances from.
Use `infras.get_provider_sync` to read the shared source and rules. Use `infras.update_provider_sync` to select
an owner-team data source or to change rules. A supplied `rules` list replaces all rules, so send every rule to keep;
omit `rules` to change only the source. Each rule selects a file containing a JSON array, a `name_path` JSON
Pointer, and field bindings with `field_name` and `path`. Inherited defaults can supply required fields. Set
`enabled: true` to include the rule in sync; enabled rules are validated against the provider schema on save.
Removing a rule stops sync from managing the providers of its type.

Use `infras.sync_providers` to start the job and `jobs.get` to read its results. Supply `provider_type_ids` to
select specific enabled rules. Sync can delete unused managed providers whose names are missing from the
file. It reports name collisions and retains missing providers with block, scope default, or state references.

## Bind providers to blocks

A scope's default provider supplies the unaliased binding for a block with no valued provider fields. Use provider
fields when a module needs explicit or multiple configurations.Declare one field for each configuration:
`provider_type` identifies the required type, and `provider_alias` is the alias declared by the module. Omit
`provider_alias` for an unaliased provider.

**Note:** If a block template declares an explicit provider field, the scope's default provider is not supplied to the
module.

Suppose provider type 10 is `random`, and providers 41 and 42 are `random-east` and `random-west`. Create both
providers after the type's automatic schema sync completes. Add these fields to the template:

```json
[
  {"name":"east_provider","type":"provider","mode":"required","provider_type":10,"provider_alias":"east"},
  {"name":"west_provider","type":"provider","mode":"required","provider_type":10,"provider_alias":"west"}
]
```

The block sends `"values": {"east_provider": 41, "west_provider": 42}`. Its Terraform module declares
`configuration_aliases = [random.east, random.west]` under `required_providers.random`. InfraBuffet injects the
bindings `random.east = random.random-east` and `random.west = random.random-west`.

InfraBuffet checks that each selected provider belongs to the current infrastructure and has the required type. An
unset optional provider field adds no binding. As soon as a block has any explicit provider binding, declare every
binding the module needs, including any unaliased one. The scope's default provider is not additionally injected into
a block with an explicit provider binding.

See [form fields](ibf://docs/form-fields), [naming rules](ibf://docs/naming), and
[permissions](ibf://docs/permissions) for related requirements.
