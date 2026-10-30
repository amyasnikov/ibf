---
title: "Provider types and providers"
weight: 3
---

# Provider types and providers

A **provider type** identifies a Terraform provider plugin and its configuration schema. A **provider** supplies
configuration values for one instance of that type. Both belong to an infrastructure. For example, one `aws` type
can have separate configured providers for different accounts or regions.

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

Run **Sync schema** and wait for completion. The worker runs the infrastructure's executable to obtain the provider
schema. It needs access to the provider installation source. Synchronization supplies the schema used to build and
validate provider configuration forms; it does not create resources.

The provider type can be locked while synchronization runs. Use its linked job to inspect a failure, rather than
repeatedly scheduling more jobs.

## Create a configured provider

Create a provider, select its type, and fill in the configuration fields exposed by the schema. Provider names follow
the same lowercase naming rule as provider types and cannot be changed after creation. A provider requiring no
configuration can use an empty object:

```json
{}
```

For example, the quick start creates `dns-main` from the `dns` type, with an `update` list that names the DNS server
and its TSIG key. A cloud provider will instead need its own configuration according to its schema and authentication
requirements.

Secret fields are omitted from ordinary API values and tracked through `defined_secrets`. During editing, retaining
an existing secret keeps its stored value; explicitly clearing it removes that value. This is response masking,
not a claim that Terraform state, job output, or database backups contain no secrets.

## Bind providers to modules

A scope's **Default provider** supplies an unaliased provider binding to a block with no valued provider fields.
A template can instead declare `provider` fields, allowing each block to select configured providers from the same
infrastructure. Such fields produce Terraform provider bindings, not ordinary module variables.

Once a block has a valued provider field, the default provider is not additionally injected. For a module using
multiple providers, declare every required binding explicitly. The local provider names and aliases must match the
module's requirements; see [modules with multiple providers](../../advanced/multiple-providers/).

Changes to provider configuration or versions affect future plans. Review affected scopes before applying. Do not
remove provider configurations that Terraform still needs to manage or destroy resources recorded in state.

A provider cannot be deleted while any scope's Terraform state still references it. The deletion preview lists
blocking scopes, including scopes whose blocks have already been deleted. Run a whole-scope diff and apply to destroy
the remaining resources in each scope; once those references are removed from state, the provider can be deleted.
A provider type cannot be deleted until all its configured providers have been deleted. Its deletion preview lists
those providers as blockers.
