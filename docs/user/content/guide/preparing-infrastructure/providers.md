---
title: "Provider types and providers"
weight: 3
---

# Provider types and providers

A **provider type** identifies a Terraform provider plugin and its configuration schema. A **provider** supplies
configuration values for one instance of that type. Both belong to an infrastructure. For example, one `aws` provider
type can have separate configured providers for different accounts or regions.

## Create and synchronize a provider type

On the infrastructure, create a provider type with these settings:

| Setting | Example | Meaning |
| --- | --- | --- |
| Name | `random` | Terraform local provider name used by modules. |
| Link | `hashicorp/random` | Terraform provider source address. |
| Version | `3.6.3` | Provider version used during initialization. |
| Secret overrides | `/token` | Optional non-root JSON Pointers marking configuration values as secrets. |

Names start with a lowercase letter and contain only lowercase letters, digits, and hyphens, up to 255 characters.
Use a concrete version; the version field accepts letters, digits, `_`, `.`, and `-`, not version constraint syntax
such as `>= 3.0`. The source cannot contain spaces.

Creating a provider type or changing its version starts a **Sync schema** job. Set the name and link when you create
the type. Editing lets you change the version and secret overrides. The worker runs the infrastructure's executable
to obtain the provider schema. It needs access to the provider installation source. Synchronization supplies
the schema used to build and validate provider configuration forms.

Open the linked job on the provider type's detail page to follow synchronization or inspect a failure. Use
**Sync schema** for an explicit refresh or retry after the job finishes. If the first sync failed because of an
incorrect version, edit the version to start another sync.

## Set shared defaults

After the schema has synchronized, edit the provider type to set **Default values**. Use this for configuration shared
by most providers, such as a region, endpoint, or common credential. Provider-type creation does not include defaults.
Saving only defaults does not start another schema-sync job.

Set only the values you want to share. Required fields can be supplied by each provider that uses the type.
The defaults form uses the same schema-driven controls as provider configuration. Secret values are never displayed:
a defined secret appears as **Defined**, and blank input preserves it while editing. Enter a new value to replace it or
use the clear control to remove the default. Non-secret default values are visible on the provider-type detail page.

Defaults are merged with each provider's explicit values one key at a time. A provider value overrides the default at
the same top-level key; if both values are objects, the provider object replaces the whole default object. Explicit
`null`, false, zero, empty strings, `{}`, and `[]` are also overrides. Defaults can satisfy required schema fields.

## Create a configured provider

If neither providers nor provider types exist, the default **Providers** tab shows a **Prerequisites** message. Choose
**Create Provider Type** there to open the provider-type creation form.

In the infrastructure's **Providers → Provider Types** subtab, select the plug-and-plus **Create provider** icon in the
row for the type you want. The form opens with that type selected. Enter a name and fill in the configuration fields
exposed by the schema. Provider names follow the same lowercase naming rule as provider types.

Values supplied by the provider type appear with a **Provider type** badge. Leave them unchanged to inherit the
default; the provider stores only values you explicitly enter. Change an inherited value to create an override, or
clear a non-secret override to return to the default. Required fields with defaults need no provider override.

Secrets show only **Defined** or **Not set**, together with their origin. Blank secret input preserves an existing
value. Use **Use provider type default** to remove a local secret override and inherit the default, including for a
required secret. Use **Clear value** to remove an optional secret with no default. Blank or whitespace-only YAML for a
non-secret object or array removes that local key; enter `null`, `{}`, or `[]` when that exact value is intended.
If you override a YAML value, enter any nested secrets your configuration needs. The override replaces the whole
default, including its hidden secrets.

Provider detail shows the resulting effective configuration, including inherited origins and secret-definition states.
It never reveals secret values.

For example, the [quick start]({{< relref "../getting-started/quick-start.md" >}}) creates `dns-main` from
the `dns` type, with an `update` list that names the DNS server and its TSIG key. A cloud provider will instead
need its own configuration according to its schema and authentication requirements.

## Bind providers to modules

A scope's **Default provider** supplies an unaliased provider binding to a block with no valued provider fields.
A template can instead declare `provider` fields, allowing each block to select configured providers from the same
infrastructure. Such fields produce Terraform provider bindings, not ordinary module variables.

Once a block has a valued provider field, the default provider is not additionally injected. For a module using
multiple providers, declare every required binding explicitly. The local provider names and aliases must match the
module's requirements; see [blocks with multiple providers](../../advanced/multiple-providers/).

Changes to provider configuration or versions affect future plans. Review affected scopes before applying.

InfraBuffet keeps every provider that a scope's Terraform state refers to configured, so resources of deleted blocks can
still be destroyed. To protect that state:

- A provider cannot be renamed; its name is the alias Terraform records in state.
- A provider cannot be deleted if it's used either directly by at least one of the blocks or the provider is referenced
 int the scope's state
- A provider type cannot be deleted if it has a provider that falls under any of the conditions listed in the previous
 point

