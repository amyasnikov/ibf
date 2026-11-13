# Infrabuf overview

Infrabuf manages infrastructure changes through reusable block templates and reviewed Terraform/OpenTofu plans.
Teams own infrastructure and data sources. Owner teams prepare provider types, providers, templates, and scopes.
A scope may be granted to a consumer team, whose members create and manage blocks in that scope.

The usual model is: team → infra and data sources → providers and block templates → scope → blocks.
Owners can keep blocks owner-managed when consumers should not modify them.

## Entities

- **User**: An account that authenticates to Infrabuf and receives permissions through superuser status or team
  membership.
- **Team**: A group of users that can own infrastructure and data sources or receive access to consume infrastructure.
- **Settings**: Instance-wide configuration, including the LDAP connection and mapping of LDAP users and groups.
- **Infrastructure (infra)**: Infrastructure managed by a team, grouping its providers, block templates, and scopes.
- **Scope**: A workspace within an infrastructure with its own blocks and IaC state, optionally granted to a consumer
  team.
- **Provider type**: An IaC provider plugin and version whose synchronized schema defines the settings it accepts.
- **Provider**: A configured provider type that connects to an external service, cloud, or appliance.
- **Block template**: A self-service menu item that pairs an IaC module with a validated input form.
- **Block**: An instance of a block template whose saved values describe intended resources within a scope.
- **Data source**: A local or Git-backed source of files for IaC modules and complex validation.
- **Data file**: A file stored in or synchronized into a data source, identified by its path and checksum.
- **Job**: Background work such as source or schema synchronization, diff calculation, apply, and resource import;
  it records status, logs, and results.
- **Saved filter**: A reusable block-list filter that can be kept for later use or shared with a team.
- **Audit entry**: A changelog record of who changed an entity, when, what changed, and which workflow ran.

Use `infrabuf_search` to locate operations, `infrabuf_describe` to inspect exact inputs, and `infrabuf_execute` to
invoke them. Start with small list pages and fetch detail objects only when needed.
